// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ERepoBranchDataSource(t *testing.T) {
	opts := setup(t, "repo_branch_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"same_commit": "true", "at_main": "true"})
	if at := output(t, opts, "main_commit"); !commit.MatchString(at) {
		t.Errorf("output main_commit: got %q", at)
	}
}
