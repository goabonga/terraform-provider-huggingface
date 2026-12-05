// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
)

func TestGetSpaceVariable(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{
		"MODEL": {"key": "MODEL", "value": "bert", "description": "served model", "updatedAt": "2026-01-01T00:00:00.000Z"},
		"DEBUG": {"key": "DEBUG", "value": "0"}
	}`)
	got, err := c.GetSpaceVariable(context.Background(), "alice/demo", "MODEL")
	if err != nil {
		t.Fatal(err)
	}
	if *got != (SpaceVariable{Key: "MODEL", Value: "bert", Description: "served model"}) {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo/variables", nil)
}

func TestGetSpaceVariableMissing(t *testing.T) {
	c, _ := record(t, http.StatusOK, `{"DEBUG": {"key": "DEBUG", "value": "0"}}`)
	if _, err := c.GetSpaceVariable(context.Background(), "alice/demo", "MODEL"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

func TestSetSpaceVariable(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	v := SpaceVariable{Key: "MODEL", Value: "bert", Description: "served model"}
	if err := c.SetSpaceVariable(context.Background(), "alice/demo", v); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/variables", map[string]any{
		"key": "MODEL", "value": "bert", "description": "served model",
	})
}

func TestDeleteSpaceVariable(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.DeleteSpaceVariable(context.Background(), "alice/demo", "MODEL"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/variables", map[string]any{"key": "MODEL"})
}

func TestGetSpaceSecret(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"API_KEY": {"key": "API_KEY", "description": "upstream"}}`)
	got, err := c.GetSpaceSecret(context.Background(), "alice/demo", "API_KEY")
	if err != nil {
		t.Fatal(err)
	}
	if *got != (SpaceVariable{Key: "API_KEY", Description: "upstream"}) {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo/secrets", nil)
}

func TestGetSpaceSecretOfMissingSpace(t *testing.T) {
	c, _ := record(t, http.StatusNotFound, `{"error": "Repository not found"}`)
	if _, err := c.GetSpaceSecret(context.Background(), "alice/demo", "API_KEY"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

func TestSetSpaceSecret(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.SetSpaceSecret(context.Background(), "alice/demo", SpaceVariable{Key: "API_KEY", Value: "s3cret"}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/secrets", map[string]any{
		"key": "API_KEY", "value": "s3cret", "description": "",
	})
}

func TestDeleteSpaceSecret(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.DeleteSpaceSecret(context.Background(), "alice/demo", "API_KEY"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/secrets", map[string]any{"key": "API_KEY"})
}
