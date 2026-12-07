// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c, err := New(server.URL+"/", "hf_test", "test/1.0")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewRejectsBadEndpoints(t *testing.T) {
	for _, endpoint := range []string{"", "huggingface.co", "ftp://huggingface.co", "https://", "://x"} {
		if _, err := New(endpoint, "", ""); err == nil {
			t.Errorf("New(%q): no error", endpoint)
		}
	}
}

// The Hub is given more time than it takes to create a repository on a
// slow day: a call given up before the answer leaves an orphan.
func TestNewGivesTheHubTime(t *testing.T) {
	c, err := New(DefaultEndpoint, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if c.http.Timeout < time.Minute {
		t.Errorf("timeout: got %s, want at least a minute", c.http.Timeout)
	}
}

func TestWhoAmI(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/whoami-v2" {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer hf_test" {
			t.Errorf("authorization: got %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "test/1.0" {
			t.Errorf("user agent: got %q", got)
		}
		_, _ = w.Write([]byte(`{
			"type": "user", "id": "42", "name": "alice", "fullname": "Alice A.",
			"orgs": [{"name": "acme", "fullname": "Acme Inc.", "roleInOrg": "admin"}],
			"auth": {"type": "access_token", "accessToken": {"displayName": "ci", "role": "write"}},
			"unknown": true
		}`))
	})
	who, err := c.WhoAmI(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if who.Type != "user" || who.ID != "42" || who.Name != "alice" || who.Fullname != "Alice A." {
		t.Errorf("owner: got %+v", who)
	}
	if len(who.Orgs) != 1 || who.Orgs[0] != (Org{Name: "acme", Fullname: "Acme Inc.", RoleInOrg: "admin"}) {
		t.Errorf("orgs: got %+v", who.Orgs)
	}
	if who.Auth.AccessToken != (AccessToken{DisplayName: "ci", Role: "write"}) {
		t.Errorf("token: got %+v", who.Auth.AccessToken)
	}
}

func TestWhoAmIWithoutToken(t *testing.T) {
	c, err := New(DefaultEndpoint, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.WhoAmI(context.Background()); !errors.Is(err, ErrNoToken) {
		t.Errorf("got %v, want ErrNoToken", err)
	}
}

func TestErrorResponse(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"Invalid username or password."}`))
	})
	_, err := c.WhoAmI(context.Background())
	var failure *Error
	if !errors.As(err, &failure) {
		t.Fatalf("got %v, want an *Error", err)
	}
	if failure.StatusCode != http.StatusUnauthorized || failure.Message != "Invalid username or password." {
		t.Errorf("got %+v", failure)
	}
	if got, want := failure.Error(), "hub: Unauthorized: Invalid username or password."; got != want {
		t.Errorf("message: got %q, want %q", got, want)
	}
}

func TestErrorResponseWithoutJSON(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>"))
	})
	_, err := c.WhoAmI(context.Background())
	if err == nil || err.Error() != "hub: Bad Gateway" {
		t.Errorf("got %v", err)
	}
}

func TestInvalidResponse(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("not json"))
	})
	if _, err := c.WhoAmI(context.Background()); err == nil {
		t.Error("no error")
	}
}
