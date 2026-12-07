// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
)

func TestGetSpaceCustomDomain(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"id": "alice/demo", "runtime": {"domains": [
		{"domain": "alice-demo.hf.space", "stage": "READY"},
		{"domain": "demo.example.com", "stage": "PENDING"}
	]}}`)
	got, err := c.GetSpaceCustomDomain(context.Background(), "alice/demo")
	if err != nil {
		t.Fatal(err)
	}
	if *got != (SpaceDomain{Domain: "demo.example.com", Stage: "PENDING"}) {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo", nil)
}

func TestGetSpaceCustomDomainWithoutOne(t *testing.T) {
	for _, answer := range []string{
		`{"id": "alice/demo", "runtime": {"domains": [{"domain": "alice-demo.hf.space", "stage": "READY"}]}}`,
		`{"id": "alice/demo", "runtime": {"stage": "RUNNING"}}`,
	} {
		c, _ := record(t, http.StatusOK, answer)
		if _, err := c.GetSpaceCustomDomain(context.Background(), "alice/demo"); !IsNotFound(err) {
			t.Errorf("%s: got %v, want a not found error", answer, err)
		}
	}
}

func TestSetSpaceCustomDomain(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.SetSpaceCustomDomain(context.Background(), "alice/demo", "demo.example.com"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/custom-domain", map[string]any{"domain": "demo.example.com"})
}

func TestDeleteSpaceCustomDomain(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.DeleteSpaceCustomDomain(context.Background(), "alice/demo"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/custom-domain", nil)
}
