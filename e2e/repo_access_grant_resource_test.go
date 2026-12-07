// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ERepoAccessGrantResource(t *testing.T) {
	opts := setup(t, "repo_access_grant_resource", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	if id, want := output(t, opts, "id"), output(t, opts, "expected_id"); id != want {
		t.Errorf("output id: got %q, want %q", id, want)
	}

	// The access is taken back, then given again: the Hub forgot the first
	// grant.
	opts.Vars["granted"] = false
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"id": "none"})
	opts.Vars["granted"] = true
	terraformApply(t, opts)
	expectNoChange(t, opts)
	if id, want := output(t, opts, "id"), output(t, opts, "expected_id"); id != want {
		t.Errorf("output id: got %q, want %q", id, want)
	}
}
