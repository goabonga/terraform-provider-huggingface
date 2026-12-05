// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package client is a client of the Hugging Face Hub API.
package client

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

// DefaultEndpoint is the address of the Hugging Face Hub.
const DefaultEndpoint = "https://huggingface.co"

// maxBody bounds what is read of a response.
const maxBody = 1 << 20

// ErrNoToken is returned by the calls that need a token when the client has
// none.
var ErrNoToken = errors.New("no access token")

// Error is an error response of the Hub.
type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("hub: %s", http.StatusText(e.StatusCode))
	}
	return fmt.Sprintf("hub: %s: %s", http.StatusText(e.StatusCode), e.Message)
}

// Client calls the API of one Hub with one access token.
type Client struct {
	endpoint  string
	token     string
	userAgent string
	http      *http.Client
}

// New returns a client of the Hub at endpoint, an absolute http or https
// URL. The token may be empty: only the calls that need one fail.
func New(endpoint, token, userAgent string) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("endpoint %q: %w", endpoint, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("endpoint %q: not an absolute http or https URL", endpoint)
	}
	return &Client{
		endpoint:  strings.TrimRight(endpoint, "/"),
		token:     token,
		userAgent: userAgent,
		http:      &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// WhoAmI is the owner of an access token, as /api/whoami-v2 describes it.
type WhoAmI struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Fullname string `json:"fullname"`
	Orgs     []Org  `json:"orgs"`
	Auth     Auth   `json:"auth"`
}

// Org is an organization the owner of a token belongs to.
type Org struct {
	Name      string `json:"name"`
	Fullname  string `json:"fullname"`
	RoleInOrg string `json:"roleInOrg"`
}

// Auth is how a call was authenticated.
type Auth struct {
	AccessToken AccessToken `json:"accessToken"`
}

// AccessToken is the access token of a call.
type AccessToken struct {
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

// WhoAmI returns the owner of the token of the client.
func (c *Client) WhoAmI(ctx context.Context) (*WhoAmI, error) {
	if c.token == "" {
		return nil, ErrNoToken
	}
	var who WhoAmI
	if err := c.get(ctx, "/api/whoami-v2", &who); err != nil {
		return nil, err
	}
	return &who, nil
}

// get decodes the JSON response of an authenticated GET into out.
func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+path, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var failure struct {
			Error string `json:"error"`
		}
		// The body of an error is not always JSON: the status is enough.
		_ = json.Unmarshal(body, &failure)
		return &Error{StatusCode: resp.StatusCode, Message: failure.Error}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("hub: GET %s: %w", path, err)
	}
	return nil
}
