// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EResourceGroupDataSource(t *testing.T) {
	name := uniqueName(t)
	opts := orgSetup(t, "resource_group_data_source", map[string]any{"name": name})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":     "true",
		"name":        name,
		"description": "Made by an end-to-end test",
	})
}
