// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestWhoamiError(t *testing.T) {
	cases := []struct {
		err     error
		summary string
		detail  string
	}{
		{client.ErrNoToken, "Missing token", "HF_TOKEN"},
		{fmt.Errorf("wrapped: %w", &client.Error{StatusCode: http.StatusUnauthorized, Message: "Invalid username or password."}),
			"Invalid token", "Invalid username or password."},
		{&client.Error{StatusCode: http.StatusBadGateway}, "Unable to read the owner of the token", "hub: Bad Gateway"},
		{errors.New("connection refused"), "Unable to read the owner of the token", "connection refused"},
	}
	for _, c := range cases {
		summary, detail := whoamiError(c.err)
		if summary != c.summary {
			t.Errorf("%v: summary: got %q, want %q", c.err, summary, c.summary)
		}
		if !strings.Contains(detail, c.detail) {
			t.Errorf("%v: detail: got %q, want it to contain %q", c.err, detail, c.detail)
		}
	}
}
