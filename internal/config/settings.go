package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

// Settings holds the editable jfsh configuration values shown in the TUI
// settings screen.
type Settings struct {
	Host         string
	Username     string
	Password     string
	Device       string
	SkipSegments []string
}

// Current returns the configuration values currently loaded by viper.
func Current() Settings {
	return Settings{
		Host:         viper.GetString("host"),
		Username:     viper.GetString("username"),
		Password:     viper.GetString("password"),
		Device:       viper.GetString("device"),
		SkipSegments: viper.GetStringSlice("skip_segments"),
	}
}

// Apply persists the given settings, re-authenticating when the host,
// username, or password changed, and returns a new jellyfin client for the
// updated configuration. On error, nothing is persisted.
func Apply(s Settings, clientVersion string) (*jellyfin.Client, error) {
	old := Current()

	// reuse the saved token when the server and account are unchanged
	token := viper.GetString("token")
	userID := viper.GetString("user_id")
	if s.Host != old.Host || s.Username != old.Username || s.Password != old.Password {
		token = ""
		userID = ""
	}

	if s.Device == "" {
		s.Device = old.Device
	}

	client, err := jellyfin.NewClient(
		s.Host,
		s.Username,
		s.Password,
		s.Device,
		viper.GetString("device_id"),
		clientVersion,
		token,
		userID,
	)
	if err != nil {
		return nil, err
	}

	viper.Set("host", s.Host)
	viper.Set("username", s.Username)
	viper.Set("password", s.Password)
	viper.Set("device", s.Device)
	viper.Set("skip_segments", s.SkipSegments)
	viper.Set("token", client.Token)
	viper.Set("user_id", client.UserID)
	if err := writeConfig(); err != nil {
		return nil, fmt.Errorf("failed to write config file: %w", err)
	}
	return client, nil
}

// knownSegmentTypes are the media segment types accepted by Jellyfin.
var knownSegmentTypes = []string{"Unknown", "Commercial", "Preview", "Recap", "Outro", "Intro"}

func isKnownSegmentType(s string) bool {
	for _, t := range knownSegmentTypes {
		if s == t {
			return true
		}
	}
	return false
}

// ParseSkipSegments parses a comma-separated list of media segment types,
// trimming whitespace and dropping empty entries. Unknown segment types are an
// error.
func ParseSkipSegments(input string) ([]string, error) {
	if strings.TrimSpace(input) == "" {
		return []string{}, nil
	}
	var segments []string
	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !isKnownSegmentType(part) {
			return nil, fmt.Errorf("unknown segment type %q (valid: %s)", part, strings.Join(knownSegmentTypes, ", "))
		}
		segments = append(segments, part)
	}
	return segments, nil
}
