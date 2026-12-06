// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"strconv"
	"testing"
)

func TestE2EOrganizationNetworkSecurityDataSource(t *testing.T) {
	opts := networkSecuritySetup(t, "organization_network_security_data_source", map[string]any{})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": os.Getenv("HF_E2E_ORG")})
	if _, err := strconv.Atoi(output(t, opts, "ranges")); err != nil {
		t.Errorf("output ranges: %v", err)
	}
}
