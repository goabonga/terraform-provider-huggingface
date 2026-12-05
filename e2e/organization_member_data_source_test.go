// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"slices"
	"testing"
)

func TestE2EOrganizationMemberDataSource(t *testing.T) {
	member := orgMember(t)
	opts := orgSetup(t, "organization_member_data_source", map[string]any{"username": member})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": os.Getenv("HF_E2E_ORG") + "/" + member, "has_fullname": "true"})
	if role := output(t, opts, "role"); !slices.Contains([]string{"admin", "write", "contributor", "read", "no_access"}, role) {
		t.Errorf("output role: got %q", role)
	}
}
