// Package config is a bubbletea model for setting up the configuration file and initializing the jellyfin client
package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

// writeConfig persists the current viper state to the config file. The config
// file may not exist yet, in which case it is created. The file is chmod'd to
// 0600 afterwards since it contains the password and API token in plaintext.
func writeConfig() error {
	if err := viper.WriteConfig(); err != nil {
		if err := viper.SafeWriteConfig(); err != nil {
			return err
		}
	}
	if path := viper.ConfigFileUsed(); path != "" {
		if err := os.Chmod(path, 0o600); err != nil {
			return fmt.Errorf("failed to restrict config file permissions: %w", err)
		}
	}
	return nil
}

func Run(clientVersion, path string) (*jellyfin.Client, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	// auto-create config dir
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	configModified := false

	// read config file
	if err := viper.ReadInConfig(); err != nil {
		configModified = true
	}

	// whether to skip playback reporting for movies/episodes that are already
	// marked as watched, so replaying them doesn't create new playback records
	viper.SetDefault("skip_watched_reporting", true)
	if !viper.IsSet("skip_watched_reporting") {
		viper.Set("skip_watched_reporting", true)
		configModified = true
	}

	// get/set client variables
	host := viper.GetString("host")
	username := viper.GetString("username")
	password := viper.GetString("password")
	device := viper.GetString("device")
	if device == "" {
		var err error
		device, err = os.Hostname()
		if err != nil {
			slog.Warn("failed to get hostname, using uuid as fallback", "err", err)
			device = uuid.NewString()
		}
		viper.Set("device", device)
		configModified = true
	}
	deviceID := viper.GetString("device_id")
	if deviceID == "" {
		deviceID = uuid.NewString()
		viper.Set("device_id", deviceID)
		configModified = true
	}
	if viper.GetString("client_version") != clientVersion {
		viper.Set("client_version", clientVersion)
		configModified = true
	}
	token := viper.GetString("token")
	userID := viper.GetString("user_id")

	if configModified {
		if err := writeConfig(); err != nil {
			return nil, fmt.Errorf("failed to write config file: %w", err)
		}
	}

	// short circuit if we can already make a client
	if host != "" && username != "" {
		client, err := jellyfin.NewClient(
			host,
			username,
			password,
			device,
			deviceID,
			clientVersion,
			token,
			userID,
		)
		if err == nil {
			if client.Token != token || client.UserID != userID {
				viper.Set("token", client.Token)
				viper.Set("user_id", client.UserID)
				slog.Info("updating token and user id", "token", client.Token, "user_id", client.UserID)
				if err := writeConfig(); err != nil {
					slog.Error("failed to update token in config file", "err", err)
				}
			}
			return client, nil
		}
		slog.Error("failed to create client", "err", err)
	}

	// run the bubbletea form model otherwise
	m, err := tea.NewProgram(initialModel(), tea.WithAltScreen()).Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run config form: %w", err)
	}
	// the model should've created a valid client
	client := m.(model).client
	return client, nil
}
