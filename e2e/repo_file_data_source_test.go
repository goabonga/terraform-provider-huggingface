// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ERepoFileDataSource(t *testing.T) {
	opts := setup(t, "repo_file_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_content":    "true",
		"same_blob":       "true",
		"hidden_size":     "768",
		"gpt2_model_type": "gpt2",
	})
}
