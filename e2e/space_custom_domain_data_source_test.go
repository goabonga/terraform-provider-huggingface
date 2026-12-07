// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ESpaceCustomDomainDataSource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_custom_domain_data_source", map[string]any{"name": name})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"domain":     name + ".example.com",
		"has_status": "true",
	})
}
