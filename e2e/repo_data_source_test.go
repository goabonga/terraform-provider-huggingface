// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ERepoDataSource(t *testing.T) {
	opts := setup(t, "repo_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":  "true",
		"same_url": "true",
		"private":  "true",
		"gated":    "manual",

		"discussions_disabled":      "true",
		"gpt2_discussions_disabled": "false",
		"gpt2_id":                   "model/openai-community/gpt2",
		"gpt2_private":              "false",
	})
}
