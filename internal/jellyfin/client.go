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

type Client struct {
	api    *api.APIClient
	Host   string
	UserID string
	Token  string
}

// get token and user id
func authorize(host, username, password, device, deviceID, version string) (token, userID string, err error) {
	authHeader := fmt.Sprintf("MediaBrowser Client=\"jfsh\", Device=%q, DeviceId=%q, Version=%q", device, deviceID, version)
	config := &api.Configuration{
		Servers:       api.ServerConfigurations{{URL: host}},
		DefaultHeader: map[string]string{"Authorization": authHeader},
		HTTPClient:    &http.Client{Timeout: httpTimeout},
	}
	cl := api.NewAPIClient(config)
	res, _, err := cl.UserAPI.AuthenticateUserByName(context.Background()).AuthenticateUserByName(api.AuthenticateUserByName{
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

func buildAPIClient(host, device, deviceID, version, token string) *api.APIClient {
	authHeader := fmt.Sprintf("MediaBrowser Client=\"jfsh\", Device=%q, DeviceId=%q, Version=%q, Token=%q", device, deviceID, version, token)
	config := &api.Configuration{
		Servers:       api.ServerConfigurations{{URL: host}},
		DefaultHeader: map[string]string{"Authorization": authHeader},
		HTTPClient:    &http.Client{Timeout: httpTimeout},
	}
	return api.NewAPIClient(config)
}

func (c *Client) validateToken() bool {
	_, _, err := c.api.UserAPI.GetUserById(context.Background(), c.UserID).Execute()
	if err != nil {
		slog.Warn("saved token is invalid or expired", "err", err)
		return false
	}
	return true
}

func NewClient(host, username, password, device, deviceID, version, token, userID string) (*Client, error) {
	host, err := normalizeHost(host)
	if err != nil {
		return nil, err
	}
	if token == "" || userID == "" {
		newToken, newUserID, err := authorize(host, username, password, device, deviceID, version)
		if err != nil {
			return nil, err
		}
		token = newToken
		userID = newUserID
	}

	apiClient := buildAPIClient(host, device, deviceID, version, token)
	client := &Client{api: apiClient, Host: host, UserID: userID, Token: token}

	if !client.validateToken() {
		slog.Info("re-authenticating due to invalid token")
		newToken, newUserID, err := authorize(host, username, password, device, deviceID, version)
		if err != nil {
			return nil, err
		}
		token = newToken
		userID = newUserID
		apiClient = buildAPIClient(host, device, deviceID, version, token)
		client = &Client{api: apiClient, Host: host, UserID: userID, Token: token}
	}

	return client, nil
}
