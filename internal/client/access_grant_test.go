// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

var gatedModel = RepoRef{Type: RepoTypeModel, Namespace: "alice", Name: "bert"}

func TestGrantRepoAccess(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.GrantRepoAccess(context.Background(), gatedModel, "bob"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/models/alice/bert/user-access-request/grant", map[string]any{"user": "bob"})
}

func TestHasRepoAccess(t *testing.T) {
	c, calls := record(t, http.StatusOK, `[
		{"requestId": "1", "status": "accepted", "user": {"_id": "7", "user": "Bob", "fullname": "Bob B."}},
		{"requestId": "2", "status": "accepted"}]`)
	granted, err := c.HasRepoAccess(context.Background(), gatedModel, "bob")
	if err != nil || !granted {
		t.Errorf("bob: got %v %v", granted, err)
	}
	expectCall(t, calls, http.MethodGet, "/api/models/alice/bert/user-access-request/accepted", nil)

	if granted, err := c.HasRepoAccess(context.Background(), gatedModel, "carol"); err != nil || granted {
		t.Errorf("carol: got %v %v", granted, err)
	}
}

// Past what the Hub lists, a user who is not found may still have access.
func TestHasRepoAccessPastThePage(t *testing.T) {
	page := "[" + strings.TrimSuffix(strings.Repeat(`{"user": {"user": "someone"}},`, accessGrantsPage), ",") + "]"
	c, _ := record(t, http.StatusOK, page)
	if _, err := c.HasRepoAccess(context.Background(), gatedModel, "bob"); !errors.Is(err, ErrTooManyAccessGrants) {
		t.Errorf("got %v, want ErrTooManyAccessGrants", err)
	}
	if granted, err := c.HasRepoAccess(context.Background(), gatedModel, "someone"); err != nil || !granted {
		t.Errorf("someone: got %v %v", granted, err)
	}
}

// The access is reset, not rejected: the user may ask for it again.
func TestRevokeRepoAccess(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.RevokeRepoAccess(context.Background(), gatedModel, "bob"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/models/alice/bert/user-access-request/handle",
		map[string]any{"user": "bob", "status": "reset"})

	c, _ = record(t, http.StatusNotFound, `{"error": "No access request found matching your criteria"}`)
	if err := c.RevokeRepoAccess(context.Background(), gatedModel, "bob"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}
