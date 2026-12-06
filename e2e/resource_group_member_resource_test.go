// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2EResourceGroupMemberResource(t *testing.T) {
	member := orgMember(t)
	opts := orgSetup(t, "resource_group_member_resource", map[string]any{
		"name": uniqueName(t), "username": member, "role": "inherit",
	})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+member) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"role": "inherit"})

	// The role changes in place.
	opts.Vars["role"] = "read"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"role": "read"})
}
