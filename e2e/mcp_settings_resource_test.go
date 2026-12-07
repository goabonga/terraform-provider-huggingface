// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EMCPSettingsResource(t *testing.T) {
	mcpSettings(t)
	opts := setup(t, "mcp_settings_resource", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": "mcp", "spaces": output(t, opts, "repo_id")})

	// No Space is a setting too.
	opts.Vars["offered"] = false
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"spaces": ""})
}
