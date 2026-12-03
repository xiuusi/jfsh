// Package config loads application settings and creates an authenticated Jellyfin session.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
	"github.com/xiuusi/jfsh/internal/jellyfin"
	"gopkg.in/yaml.v3"
)

type settings struct {
	Host                 string   `yaml:"host,omitempty"`
	Username             string   `yaml:"username,omitempty"`
	Device               string   `yaml:"device,omitempty"`
	SkipSegments         []string `yaml:"skip_segments,omitempty"`
	SkipWatchedReporting *bool    `yaml:"skip_watched_reporting,omitempty"`
	PasswordFile         string   `yaml:"password_file,omitempty"`
}

// legacySettings are configuration keys written by older jfsh versions. They
// are migrated into state once and then removed from the settings file.
type legacySettings struct {
	Password      string `yaml:"password"`
	Token         string `yaml:"token"`
	UserID        string `yaml:"user_id"`
	DeviceID      string `yaml:"device_id"`
	ClientVersion string `yaml:"client_version"`
}

type state struct {
	DeviceID string `yaml:"device_id"`
	Token    string `yaml:"token,omitempty"`
	UserID   string `yaml:"user_id,omitempty"`
}

// Session contains the authenticated Jellyfin client and application configuration used with it.
type Session struct {
	Client       *jellyfin.Client
	Host         string
	UserID       string
	Token        string
	SkipSegments []string
	// SkipWatchedReporting is true when replaying watched movies/episodes
	// should not create new playback records. It defaults to true.
	SkipWatchedReporting bool

	settings      settings
	state         state
	configPath    string
	statePath     string
	clientVersion string
	device        string
}

var (
	errAuthenticationExpired = errors.New("saved authentication expired; enter your password")
	errPasswordRequired      = errors.New("password required to change the server or username")
)

// skipWatchedReporting returns the configured value, defaulting to true.
func (s settings) skipWatchedReporting() bool {
	if s.SkipWatchedReporting == nil {
		return true
	}
	return *s.SkipWatchedReporting
}

func readYAML(path string, value any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(data, value); err != nil {
		return fmt.Errorf("failed to parse %s: %w", path, err)
	}
	return nil
}

func marshalYAML(value any) ([]byte, error) {
	data, err := yaml.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("failed to encode YAML: %w", err)
	}
	return data, nil
}

func writeSettings(path string, value settings) error {
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o200 == 0 {
			return fmt.Errorf("%s is read-only; update its declarative configuration instead", path)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	data, err := marshalYAML(value)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("failed to write settings: %w", err)
	}
	return nil
}

func writeState(path string, value state) error {
	if _, err := os.Stat(filepath.Dir(path)); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return fmt.Errorf("failed to create state directory: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("failed to inspect state directory: %w", err)
	}
	data, err := marshalYAML(value)
	if err != nil {
		return err
	}

	// Write and rename in the same directory so interrupted writes cannot corrupt state.
	file, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return fmt.Errorf("failed to create temporary state file: %w", err)
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("failed to secure temporary state file: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("failed to write state: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to close state: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("failed to replace state: %w", err)
	}
	return nil
}

func readPassword(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read password file: %w", err)
	}
	password := strings.TrimSuffix(string(data), "\n")
	return strings.TrimSuffix(password, "\r"), nil
}

// migrateLegacy moves credentials written by older jfsh versions from the
// settings file into the state file and scrubs them from the settings file.
// Passwords are never migrated: the legacy password is dropped so it no longer
// has to be stored in plaintext.
func migrateLegacy(configPath, statePath string, currentSettings *settings, currentState *state) {
	var legacy legacySettings
	if err := readYAML(configPath, &legacy); err != nil {
		slog.Warn("failed to read legacy configuration", "err", err)
		return
	}
	if legacy == (legacySettings{}) {
		return
	}

	stateChanged := false
	if currentState.Token == "" && currentState.UserID == "" && legacy.Token != "" && legacy.UserID != "" {
		currentState.Token, currentState.UserID = legacy.Token, legacy.UserID
		stateChanged = true
	}
	if currentState.DeviceID == "" && legacy.DeviceID != "" {
		currentState.DeviceID = legacy.DeviceID
		stateChanged = true
	}
	if stateChanged {
		if err := writeState(statePath, *currentState); err != nil {
			slog.Warn("failed to persist migrated authentication state", "err", err)
			// Do not remove the legacy keys unless the credentials were
			// safely written to the state file, otherwise they would be lost.
			return
		}
	}

	// Rewriting the settings drops unknown legacy keys (including the
	// plaintext password) while preserving the declarative settings.
	if err := writeSettings(configPath, *currentSettings); err != nil {
		slog.Warn("failed to remove legacy credentials from the configuration file; remove password, token, user_id, device_id and client_version manually", "err", err)
		return
	}
	slog.Info("migrated legacy configuration to the new settings/state layout")
}

func authenticate(currentState *state, host string, currentSettings settings, clientVersion, device, password string) error {
	token, userID, err := jellyfin.Authenticate(
		host,
		currentSettings.Username,
		password,
		device,
		currentState.DeviceID,
		clientVersion,
	)
	if err != nil {
		return err
	}
	currentState.Token, currentState.UserID = token, userID
	return nil
}

func createSession(currentSettings settings, currentState state, clientVersion, configPath, statePath, device, password string) (*Session, error) {
	host, err := jellyfin.NormalizeHost(currentSettings.Host)
	if err != nil {
		return nil, err
	}
	if currentSettings.Username == "" {
		return nil, errors.New("username must not be empty")
	}

	needsAuth := currentState.Token == "" || currentState.UserID == ""
	if needsAuth {
		if password == "" {
			return nil, errors.New("password required for initial authentication")
		}
		if err := authenticate(&currentState, host, currentSettings, clientVersion, device, password); err != nil {
			return nil, err
		}
	}

	client, err := jellyfin.NewClient(host, device, currentState.DeviceID, clientVersion, currentState.Token)
	if err != nil {
		return nil, err
	}
	if !needsAuth && !client.ValidateToken(currentState.UserID) {
		if password == "" {
			return nil, errAuthenticationExpired
		}
		if err := authenticate(&currentState, host, currentSettings, clientVersion, device, password); err != nil {
			return nil, err
		}
		client, err = jellyfin.NewClient(host, device, currentState.DeviceID, clientVersion, currentState.Token)
		if err != nil {
			return nil, err
		}
	}

	return &Session{
		Client:               client,
		Host:                 host,
		UserID:               currentState.UserID,
		Token:                currentState.Token,
		SkipSegments:         currentSettings.SkipSegments,
		SkipWatchedReporting: currentSettings.skipWatchedReporting(),
		settings:             currentSettings,
		state:                currentState,
		configPath:           configPath,
		statePath:            statePath,
		clientVersion:        clientVersion,
		device:               device,
	}, nil
}

func Run(clientVersion, configPath, statePath string) *Session {
	var currentSettings settings
	if err := readYAML(configPath, &currentSettings); err != nil {
		panic(err)
	}
	var currentState state
	if err := readYAML(statePath, &currentState); err != nil {
		panic(err)
	}

	migrateLegacy(configPath, statePath, &currentSettings, &currentState)

	// Resolve generated defaults in memory and persist only mutable state.
	device := strings.TrimSpace(currentSettings.Device)
	if device == "" {
		device, _ = os.Hostname()
	}
	if strings.TrimSpace(device) == "" {
		device = uuid.NewString()
	}
	if currentState.DeviceID == "" {
		currentState.DeviceID = uuid.NewString()
		if err := writeState(statePath, currentState); err != nil {
			panic(err)
		}
	}

	// Read external credentials only when no reusable authentication state exists.
	password := ""
	var initialErr error
	if currentState.Token == "" || currentState.UserID == "" {
		if currentSettings.PasswordFile != "" {
			password, initialErr = readPassword(currentSettings.PasswordFile)
		}
	}
	if currentSettings.Host != "" && currentSettings.Username != "" && initialErr == nil {
		session, err := createSession(currentSettings, currentState, clientVersion, configPath, statePath, device, password)
		if err == nil {
			if session.Token != currentState.Token || session.UserID != currentState.UserID {
				currentState.Token = session.Token
				currentState.UserID = session.UserID
				if err := writeState(statePath, currentState); err != nil {
					panic(err)
				}
			}
			return session
		}
		initialErr = err
		slog.Error("failed to create session", "err", err)
	}

	// Fall back to the interactive form for missing or invalid credentials.
	m, err := tea.NewProgram(initialModel(currentSettings, currentState, clientVersion, configPath, statePath, device, password, initialErr), tea.WithAltScreen()).Run()
	if err != nil {
		panic(err)
	}
	result := m.(model)
	return result.session
}

// Settings returns the editable settings of the current session. Password is
// always empty: jfsh never persists or reads it back from configuration.
func (s *Session) Settings() Settings {
	if s == nil {
		return Settings{}
	}
	return Settings{
		Host:         s.settings.Host,
		Username:     s.settings.Username,
		Device:       s.device,
		SkipSegments: append([]string(nil), s.settings.SkipSegments...),
	}
}

// Apply validates and persists new settings, authenticates when needed, and
// returns a session for the updated configuration. The password is used only
// for authentication and is never written to disk.
func Apply(prev *Session, next Settings) (*Session, error) {
	if prev == nil {
		return nil, errors.New("no active session")
	}

	currentSettings := prev.settings
	nextSettings := currentSettings
	nextSettings.Host = strings.TrimSpace(next.Host)
	nextSettings.Username = strings.TrimSpace(next.Username)
	nextSettings.Device = strings.TrimSpace(next.Device)
	nextSettings.SkipSegments = append([]string(nil), next.SkipSegments...)
	if nextSettings.Username == "" {
		return nil, errors.New("username must not be empty")
	}

	host, err := jellyfin.NormalizeHost(nextSettings.Host)
	if err != nil {
		return nil, err
	}
	device := nextSettings.Device
	if device == "" {
		device = prev.device
	}

	currentState := prev.state
	if currentState.DeviceID == "" {
		return nil, errors.New("missing device id")
	}

	accountChanged := host != prev.Host || nextSettings.Username != currentSettings.Username
	if accountChanged {
		currentState.Token, currentState.UserID = "", ""
	}

	password := next.Password
	if password == "" && (currentState.Token == "" || currentState.UserID == "") && currentSettings.PasswordFile != "" {
		password, err = readPassword(currentSettings.PasswordFile)
		if err != nil {
			return nil, err
		}
	}

	authenticated := false
	if currentState.Token == "" || currentState.UserID == "" || next.Password != "" {
		if password == "" {
			if accountChanged {
				return nil, errPasswordRequired
			}
			return nil, errors.New("password required to re-authenticate")
		}
		if err := authenticate(&currentState, host, nextSettings, prev.clientVersion, device, password); err != nil {
			return nil, err
		}
		authenticated = true
	}

	client, err := jellyfin.NewClient(host, device, currentState.DeviceID, prev.clientVersion, currentState.Token)
	if err != nil {
		return nil, err
	}
	if !authenticated && !client.ValidateToken(currentState.UserID) {
		return nil, errAuthenticationExpired
	}

	nextSettings.Host = host
	if !settingsEqual(currentSettings, nextSettings) {
		if err := writeSettings(prev.configPath, nextSettings); err != nil {
			return nil, err
		}
	}
	if currentState.Token != prev.state.Token || currentState.UserID != prev.state.UserID {
		if err := writeState(prev.statePath, currentState); err != nil {
			return nil, err
		}
	}

	return &Session{
		Client:               client,
		Host:                 host,
		UserID:               currentState.UserID,
		Token:                currentState.Token,
		SkipSegments:         nextSettings.SkipSegments,
		SkipWatchedReporting: nextSettings.skipWatchedReporting(),
		settings:             nextSettings,
		state:                currentState,
		configPath:           prev.configPath,
		statePath:            prev.statePath,
		clientVersion:        prev.clientVersion,
		device:               device,
	}, nil
}

func settingsEqual(a, b settings) bool {
	return a.Host == b.Host &&
		a.Username == b.Username &&
		a.Device == b.Device &&
		slices.Equal(a.SkipSegments, b.SkipSegments) &&
		a.PasswordFile == b.PasswordFile &&
		(a.SkipWatchedReporting == nil && b.SkipWatchedReporting == nil ||
			a.SkipWatchedReporting != nil && b.SkipWatchedReporting != nil && *a.SkipWatchedReporting == *b.SkipWatchedReporting)
}
