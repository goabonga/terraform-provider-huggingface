// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"
)

// The test gives the member HF_E2E_ORG_MEMBER the role
// HF_E2E_ORG_MEMBER_ROLE: the one the member has already, so that nothing
// changes in the organization. Removing the resource leaves the member as
// it is.
func TestE2EOrganizationMemberResource(t *testing.T) {
	member, role := orgMember(t), os.Getenv("HF_E2E_ORG_MEMBER_ROLE")
	if role == "" {
		t.Skip("HF_E2E_ORG_MEMBER_ROLE is not set")
	}
	opts := orgSetup(t, "organization_member_resource", map[string]any{"username": member, "role": role})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": os.Getenv("HF_E2E_ORG") + "/" + member, "role": role})
}
