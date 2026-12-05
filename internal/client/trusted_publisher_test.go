// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

const github = "https://token.actions.githubusercontent.com"

var publisherClaims = map[string]Claim{
	"repository": {Kind: ClaimEquals, Value: "acme/app"},
	"ref":        {Kind: ClaimPrefix, Value: "refs/tags/v"},
}

func TestCreateTrustedPublisher(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{
		"_id": "6b14217c5951b1600694e310", "issuerUrl": "https://token.actions.githubusercontent.com",
		"claims": {"repository": {"kind": "eq", "value": "acme/app"}, "ref": {"kind": "prefix", "value": "refs/tags/v"}},
		"configuredBy": {"name": "alice"}, "createdAt": "2026-12-05T14:36:44.466Z", "permissions": ["repo.content.read"]
	}`)
	got, err := c.CreateTrustedPublisher(context.Background(), space, TrustedPublisher{
		ID: "ignored", IssuerURL: github, Claims: publisherClaims, Permissions: []string{PermissionRepoRead},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &TrustedPublisher{
		ID: "6b14217c5951b1600694e310", IssuerURL: github, Claims: publisherClaims, Permissions: []string{PermissionRepoRead},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/settings/trusted-publishers", map[string]any{
		"issuerUrl": github,
		"claims": map[string]any{
			"repository": map[string]string{"kind": "eq", "value": "acme/app"},
			"ref":        map[string]string{"kind": "prefix", "value": "refs/tags/v"},
		},
		"permissions": []string{"repo.content.read"},
	})
}

// The Hub leaves the default permission out of its answers.
func TestGetTrustedPublisher(t *testing.T) {
	const answer = `[
		{"_id": "1", "issuerUrl": "https://gitlab.com", "claims": {"project_path": {"kind": "eq", "value": "a/b"}}, "permissions": ["repo.content.read"]},
		{"_id": "2", "issuerUrl": "https://token.actions.githubusercontent.com", "claims": {"repository": {"kind": "eq", "value": "acme/app"}}}
	]`
	c, calls := record(t, http.StatusOK, answer)
	got, err := c.GetTrustedPublisher(context.Background(), space, "2")
	if err != nil {
		t.Fatal(err)
	}
	want := &TrustedPublisher{
		ID: "2", IssuerURL: github, Claims: map[string]Claim{"repository": {Kind: ClaimEquals, Value: "acme/app"}},
		Permissions: []string{PermissionRepoWrite},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo/settings/trusted-publishers", nil)

	c, _ = record(t, http.StatusOK, answer)
	if _, err := c.GetTrustedPublisher(context.Background(), space, "3"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

// The Hub answers a deletion with text, not JSON.
func TestDeleteTrustedPublisher(t *testing.T) {
	c, calls := record(t, http.StatusOK, `OK`)
	if err := c.DeleteTrustedPublisher(context.Background(), space, "6b14217c5951b1600694e310"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/settings/trusted-publishers/6b14217c5951b1600694e310", nil)

	c, _ = record(t, http.StatusNotFound, `{"error": "Publisher not found"}`)
	if err := c.DeleteTrustedPublisher(context.Background(), space, "1"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}
