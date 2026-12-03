// Package jellyfin is a wrapper around the `github.com/sj14/jellyfin-go/api` to make it easier to use
package jellyfin

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sj14/jellyfin-go/api"
)

// httpTimeout guards against a hung server leaving the TUI stuck on "loading"
// forever (the generated client has no timeout by default).
const httpTimeout = 30 * time.Second

// Client is the generated Jellyfin API client under the application's package name.
type Client api.APIClient

func newClient(host, authHeader string) (*Client, error) {
	host, err := NormalizeHost(host)
	if err != nil {
		return nil, err
	}
	config := &api.Configuration{
		Servers:       api.ServerConfigurations{{URL: host}},
		DefaultHeader: map[string]string{"Authorization": authHeader},
		HTTPClient:    &http.Client{Timeout: httpTimeout},
	}
	return (*Client)(api.NewAPIClient(config)), nil
}

// Authenticate exchanges Jellyfin user credentials for an access token and user ID.
func Authenticate(host, username, password, device, deviceID, version string) (token, userID string, err error) {
	authHeader := fmt.Sprintf("MediaBrowser Client=\"jfsh\", Device=%q, DeviceId=%q, Version=%q", device, deviceID, version)
	client, err := newClient(host, authHeader)
	if err != nil {
		return "", "", err
	}
	res, _, err := client.UserAPI.AuthenticateUserByName(context.Background()).AuthenticateUserByName(api.AuthenticateUserByName{
		Username: *api.NewNullableString(&username),
		Pw:       *api.NewNullableString(&password),
	}).Execute()
	if err != nil {
		slog.Error("failed to authenticate", "err", err)
		return
	}
	token = res.GetAccessToken()
	if token == "" {
		err = fmt.Errorf("authenticate: access token is nil")
		return
	}
	user, ok := res.GetUserOk()
	if !ok || user.Id == nil {
		err = fmt.Errorf("authenticate: user id is nil")
		return
	}
	userID = *user.Id
	return
}

// NewClient creates an authenticated Jellyfin API client.
func NewClient(host, device, deviceID, version, token string) (*Client, error) {
	authHeader := fmt.Sprintf("MediaBrowser Client=\"jfsh\", Device=%q, DeviceId=%q, Version=%q, Token=%q", device, deviceID, version, token)
	return newClient(host, authHeader)
}

// ValidateToken reports whether the saved token is still accepted by the
// server for the given user.
func (c *Client) ValidateToken(userID string) bool {
	if userID == "" {
		return false
	}
	_, _, err := c.UserAPI.GetUserById(context.Background(), userID).Execute()
	if err != nil {
		slog.Warn("saved token is invalid or expired", "err", err)
		return false
	}
	return true
}
