// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
)

// orgSetup is setup for the resources of an organization: the variable
// organization of the configuration is HF_E2E_ORG, an organization the
// token administers, with the plan the resource needs. The test is skipped
// without it.
func orgSetup(t *testing.T, fixture string, vars map[string]any) *terraform.Options {
	t.Helper()
	org := os.Getenv("HF_E2E_ORG")
	if org == "" {
		t.Skip("HF_E2E_ORG is not set")
	}
	vars["organization"] = org
	return setup(t, fixture, vars)
}

// orgMember returns HF_E2E_ORG_MEMBER, the name of a member of HF_E2E_ORG
// other than the owner of the token. The test is skipped without it.
func orgMember(t *testing.T) string {
	t.Helper()
	member := os.Getenv("HF_E2E_ORG_MEMBER")
	if member == "" {
		t.Skip("HF_E2E_ORG_MEMBER is not set")
	}
	return member
}
