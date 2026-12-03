package config

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func newFakeJellyfin(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(r.URL.Path, "/Users/") {
			_, _ = w.Write([]byte(`{"Id":"user-id","Name":"me"}`))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func writeTestConfig(t *testing.T, configPath string, host string) {
	t.Helper()
	content := "host: " + host + "\nusername: me\ndevice: device\n"
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLegacy(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jfsh.yaml")
	statePath := filepath.Join(dir, "state", "state.yaml")
	legacy := `host: http://example.com
username: me
password: hunter2
device: mydevice
device_id: old-device-id
token: old-token
user_id: old-user-id
client_version: old-version
skip_segments:
  - Intro
skip_watched_reporting: false
`
	if err := os.WriteFile(configPath, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	var currentSettings settings
	if err := readYAML(configPath, &currentSettings); err != nil {
		t.Fatal(err)
	}
	var currentState state
	if err := readYAML(statePath, &currentState); err != nil {
		t.Fatal(err)
	}

	migrateLegacy(configPath, statePath, &currentSettings, &currentState)

	if currentState.Token != "old-token" || currentState.UserID != "old-user-id" {
		t.Fatalf("state credentials = %q/%q, want old-token/old-user-id", currentState.Token, currentState.UserID)
	}
	if currentState.DeviceID != "old-device-id" {
		t.Fatalf("state device id = %q, want old-device-id", currentState.DeviceID)
	}
	if currentSettings.skipWatchedReporting() {
		t.Fatal("skip_watched_reporting: false was not preserved")
	}

	// The settings file must no longer contain any legacy credential keys.
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"password", "token", "user_id", "device_id", "client_version"} {
		if _, ok := raw[key]; ok {
			t.Errorf("migrated settings still contain legacy key %q", key)
		}
	}
	if raw["host"] != "http://example.com" || raw["username"] != "me" {
		t.Errorf("migrated settings lost declarative values: %v", raw)
	}

	// Credentials and passwords must not leak into the state file.
	stateData, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(stateData), "hunter2") || strings.Contains(string(stateData), "password") {
		t.Errorf("state file contains password data: %s", stateData)
	}
}

func TestSettingsSkipWatchedReportingDefaultsTrue(t *testing.T) {
	var s settings
	if !s.skipWatchedReporting() {
		t.Fatal("skip_watched_reporting should default to true")
	}
	disabled := false
	s.SkipWatchedReporting = &disabled
	if s.skipWatchedReporting() {
		t.Fatal("skip_watched_reporting: false should be honored")
	}
}

func TestCreateSessionRequiresPassword(t *testing.T) {
	_, err := createSession(
		settings{Host: "http://example.com", Username: "me"},
		state{DeviceID: "device-id"},
		"v1", "config", "state", "device", "",
	)
	if err == nil || !strings.Contains(err.Error(), "password") {
		t.Fatalf("createSession error = %v, want password error", err)
	}
}

func TestApplyRequiresPasswordWhenAccountChanges(t *testing.T) {
	prev := &Session{
		Host:   "http://old.example.com",
		UserID: "user-id",
		Token:  "token",
		settings: settings{
			Host:     "http://old.example.com",
			Username: "me",
		},
		state:         state{DeviceID: "device-id", Token: "token", UserID: "user-id"},
		configPath:    filepath.Join(t.TempDir(), "jfsh.yaml"),
		statePath:     filepath.Join(t.TempDir(), "state.yaml"),
		clientVersion: "v1",
		device:        "device",
	}

	_, err := Apply(prev, Settings{Host: "http://new.example.com", Username: "me"})
	if !errors.Is(err, errPasswordRequired) {
		t.Fatalf("Apply error = %v, want errPasswordRequired", err)
	}
	if prev.state.Token != "token" {
		t.Fatal("Apply mutated the previous session state")
	}
}

func TestRunUsesExistingStateToken(t *testing.T) {
	server := newFakeJellyfin(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jfsh.yaml")
	statePath := filepath.Join(dir, "state", "state.yaml")
	writeTestConfig(t, configPath, server.URL)
	if err := writeState(statePath, state{
		DeviceID: "device-id",
		Token:    "token",
		UserID:   "user-id",
	}); err != nil {
		t.Fatal(err)
	}

	session := Run("v1", configPath, statePath)
	if session == nil {
		t.Fatal("Run returned nil session")
	}
	if session.Token != "token" || session.UserID != "user-id" {
		t.Fatalf("session credentials = %q/%q", session.Token, session.UserID)
	}
	if session.Host != server.URL {
		t.Fatalf("session host = %q, want %q", session.Host, server.URL)
	}
	if !session.SkipWatchedReporting {
		t.Fatal("skip watched reporting should default to true")
	}
}

func TestApplyUpdatesSettingsWithoutPassword(t *testing.T) {
	server := newFakeJellyfin(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jfsh.yaml")
	statePath := filepath.Join(dir, "state", "state.yaml")
	writeTestConfig(t, configPath, server.URL)
	if err := writeState(statePath, state{
		DeviceID: "device-id",
		Token:    "token",
		UserID:   "user-id",
	}); err != nil {
		t.Fatal(err)
	}
	session := Run("v1", configPath, statePath)

	updated, err := Apply(session, Settings{
		Host:         server.URL,
		Username:     "me",
		Device:       "device",
		SkipSegments: []string{"Intro", "Outro"},
	})
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if len(updated.SkipSegments) != 2 {
		t.Fatalf("updated skip segments = %v", updated.SkipSegments)
	}
	if updated.Token != "token" {
		t.Fatalf("Apply re-authenticated unexpectedly: token = %q", updated.Token)
	}

	var saved settings
	if err := readYAML(configPath, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.SkipSegments) != 2 || saved.SkipSegments[0] != "Intro" {
		t.Fatalf("saved skip segments = %v", saved.SkipSegments)
	}
}

func TestSessionSettingsHidesPassword(t *testing.T) {
	session := &Session{
		settings: settings{
			Host:         "http://example.com",
			Username:     "me",
			SkipSegments: []string{"Intro"},
		},
		device: "device",
	}
	got := session.Settings()
	if got.Password != "" {
		t.Fatalf("Settings leaked a password: %q", got.Password)
	}
	if got.Host != "http://example.com" || got.Username != "me" || got.Device != "device" {
		t.Fatalf("Settings = %+v", got)
	}
	if len(got.SkipSegments) != 1 || got.SkipSegments[0] != "Intro" {
		t.Fatalf("Settings skip segments = %v", got.SkipSegments)
	}
}
