// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EMCPSettingsDataSource(t *testing.T) {
	mcpSettings(t)
	opts := setup(t, "mcp_settings_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"same_spaces": "true", "id": "mcp"})
}
