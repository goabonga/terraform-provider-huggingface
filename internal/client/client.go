// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package client is a client of the Hugging Face Hub API.
package client

import (
	"bytes"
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

// requestTimeout bounds one call. The Hub sometimes takes more than half a
// minute to create or to change a repository, and still does it: a call
// given up earlier leaves on the Hub something the state knows nothing of.
const requestTimeout = 2 * time.Minute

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
		http:      &http.Client{Timeout: requestTimeout},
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
	if err := c.do(ctx, http.MethodGet, "/api/whoami-v2", nil, &who); err != nil {
		return nil, err
	}
	return &who, nil
}

// Endpoint is the address of the Hub of the client, without a trailing slash.
func (c *Client) Endpoint() string {
	return c.endpoint
}

// IsNotFound reports whether err is the answer of the Hub for something
// that does not exist.
func IsNotFound(err error) bool {
	var failure *Error
	return errors.As(err, &failure) && failure.StatusCode == http.StatusNotFound
}

// do sends a request with in as its JSON body unless it is nil, and decodes
// the JSON response into out unless it is nil.
func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var encoded []byte
	contentType := ""
	if in != nil {
		var err error
		if encoded, err = json.Marshal(in); err != nil {
			return err
		}
		contentType = "application/json"
	}
	body, err := c.send(ctx, method, path, contentType, encoded)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("hub: %s %s: %w", method, path, err)
	}
	return nil
}

// send sends an authenticated request, with payload as its body of the
// given content type unless it is empty, and returns the body of the
// response, of which at most maxBody bytes are read.
func (c *Client) send(ctx context.Context, method, path, contentType string, payload []byte) ([]byte, error) {
	var reader io.Reader = http.NoBody
	if contentType != "" {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, reader)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var failure struct {
			Error string `json:"error"`
		}
		// The body of an error is not always JSON: the status is enough.
		_ = json.Unmarshal(body, &failure)
		return nil, &Error{StatusCode: resp.StatusCode, Message: failure.Error}
	}
	return body, nil
}
