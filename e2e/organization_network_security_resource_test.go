// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
)

// networkSecuritySetup is orgSetup for the network security settings of
// HF_E2E_ORG, which need an Enterprise plan. The tests of the resource
// write the settings of the whole organization and turn every one of them
// off in the end: they are skipped unless HF_E2E_NETWORK_SECURITY is 1.
func networkSecuritySetup(t *testing.T, fixture string, vars map[string]any) *terraform.Options {
	t.Helper()
	if os.Getenv("HF_E2E_NETWORK_SECURITY") != "1" {
		t.Skip("HF_E2E_NETWORK_SECURITY is not 1")
	}
	return orgSetup(t, fixture, vars)
}

// The test never requires authentication nor restricts the addresses: it
// could lock the organization out.
func TestE2EOrganizationNetworkSecurityResource(t *testing.T) {
	opts := networkSecuritySetup(t, "organization_network_security_resource", map[string]any{"keep_repos_metadata_visible": true})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": os.Getenv("HF_E2E_ORG"), "settings": "false false false true 0"})

	opts.Vars["keep_repos_metadata_visible"] = false
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"settings": "false false false false 0"})
}
