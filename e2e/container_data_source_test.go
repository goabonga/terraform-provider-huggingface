// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EContainerDataSource(t *testing.T) {
	opts := setup(t, "container_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":     "true",
		"same_url":    "true",
		"private":     "true",
		"description": "Made by an end-to-end test",
		"cdn_regions": "aws/eu",
	})
}
