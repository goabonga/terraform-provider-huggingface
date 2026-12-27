// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
)

func TestSetInferenceSpendingLimit(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.SetInferenceSpendingLimit(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/settings/inference-providers/usage-limits", map[string]any{"spendingLimitCents": 100})

	// What the Hub answers to a token that may not change the settings.
	c, _ = record(t, http.StatusForbidden, `{"error": "Authorization error."}`)
	if err := c.SetInferenceSpendingLimit(context.Background(), 100); err == nil || err.Error() != "hub: Forbidden: Authorization error." {
		t.Errorf("got %v", err)
	}
}
