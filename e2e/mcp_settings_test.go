// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"
)

// mcpSettings skips a test of the MCP settings unless HF_E2E_MCP_SETTINGS
// is set: an account has one set of them, which the test replaces and
// leaves without a Space, and the Hub refuses the route to some tokens.
func mcpSettings(t *testing.T) {
	t.Helper()
	if os.Getenv("HF_E2E_MCP_SETTINGS") == "" {
		t.Skip("HF_E2E_MCP_SETTINGS is not set: the test replaces the MCP settings of the account")
	}
}
