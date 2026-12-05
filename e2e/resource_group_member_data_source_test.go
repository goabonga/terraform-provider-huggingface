// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EResourceGroupMemberDataSource(t *testing.T) {
	opts := orgSetup(t, "resource_group_member_data_source", map[string]any{
		"name": uniqueName(t), "username": orgMember(t),
	})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"same_id": "true", "role": "read"})
}
