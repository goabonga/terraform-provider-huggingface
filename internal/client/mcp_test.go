// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetMCPSettings(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"experimental": [], "spaceTools": [
		{"_id": "0123456789abcdef01234567", "name": "alice/demo", "emoji": "x", "subdomain": "alice-demo"}]}`)
	got, err := c.GetMCPSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []MCPSpaceTool{{ID: "0123456789abcdef01234567", Name: "alice/demo"}}
	if !reflect.DeepEqual(got.SpaceTools, want) {
		t.Errorf("got %+v", got.SpaceTools)
	}
	expectCall(t, calls, http.MethodGet, "/api/settings/mcp", nil)
}

// No Space is an empty list, which removes those of the settings.
func TestSetMCPSpaceTools(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"experimental": [], "spaceTools": []}`)
	if err := c.SetMCPSpaceTools(context.Background(), []string{"0123456789abcdef01234567"}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/settings/mcp", map[string]any{
		"spaceTools": []any{map[string]any{"_id": "0123456789abcdef01234567"}},
	})

	c, calls = record(t, http.StatusOK, `{"experimental": [], "spaceTools": []}`)
	if err := c.SetMCPSpaceTools(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/settings/mcp", map[string]any{"spaceTools": []any{}})
}

func TestGetRepoObjectID(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"_id": "0123456789abcdef01234567", "id": "alice/demo"}`)
	got, err := c.GetRepoObjectID(context.Background(), space)
	if err != nil || got != "0123456789abcdef01234567" {
		t.Errorf("got %q %v", got, err)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo", nil)

	c, _ = record(t, http.StatusOK, `{"id": "alice/demo"}`)
	if _, err := c.GetRepoObjectID(context.Background(), space); err == nil {
		t.Error("no object id: no error")
	}
}
