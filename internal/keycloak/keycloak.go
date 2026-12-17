// Package keycloak calls the Keycloak admin REST API for the few things aimcmp
// does itself (changing the bootstrap admin's password).
package keycloak

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrCredentials means Keycloak rejected the admin name or password.
var ErrCredentials = errors.New("admin credentials rejected")

// Client talks to one Keycloak. BaseURL is an address reachable from this host.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a client with a request timeout.
func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// SetAdminPassword logs in to the master realm as user with currentPassword and
// sets newPassword (not temporary).
func (c *Client) SetAdminPassword(ctx context.Context, user, currentPassword, newPassword string) error {
	token, err := c.token(ctx, user, currentPassword)
	if err != nil {
		return err
	}
	id, err := c.userID(ctx, token, user)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"type": "password", "value": newPassword, "temporary": false})
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		c.BaseURL+"/admin/realms/master/users/"+url.PathEscape(id)+"/reset-password", strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("reach Keycloak: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("the Keycloak server refused the new password (HTTP %d)", resp.StatusCode)
	}
	return nil
}

func (c *Client) token(ctx context.Context, user, password string) (string, error) {
	form := url.Values{"client_id": {"admin-cli"}, "grant_type": {"password"}, "username": {user}, "password": {password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/realms/master/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("reach Keycloak: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
		return "", ErrCredentials
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the Keycloak server is not ready (HTTP %d)", resp.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("read token response: unexpected body")
	}
	return out.AccessToken, nil
}

func (c *Client) userID(ctx context.Context, token, user string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.BaseURL+"/admin/realms/master/users?exact=true&username="+url.QueryEscape(user), nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("reach Keycloak: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("look up the admin user (HTTP %d)", resp.StatusCode)
	}
	var users []struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&users); err != nil || len(users) != 1 {
		return "", fmt.Errorf("admin user %q not found", user)
	}
	return users[0].ID, nil
}
