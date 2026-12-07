// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

// A protected Space is one everyone uses while its files stay private: the
// Hub reads it as private.
func TestE2ERepoResourceProtected(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_resource_protected", map[string]any{"name": name, "visibility": "protected"})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"private": "true", "visibility": "protected"})

	// Private in place: the Space is not created again.
	opts.Vars = map[string]any{"name": name, "visibility": "private"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"private": "true", "visibility": "private"})
}
