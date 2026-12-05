// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"
)

func TestE2EServiceAccountResource(t *testing.T) {
	name := uniqueName(t)
	opts := orgSetup(t, "service_account_resource", map[string]any{"name": name})
	apply(t, opts)
	first := output(t, opts, "account_id")
	expectOutputs(t, opts, map[string]string{
		"id": os.Getenv("HF_E2E_ORG") + "/" + first, "name": name, "has_username": "true",
	})

	// The Hub cannot change a service account: a description replaces it.
	opts.Vars["description"] = "Made by an end-to-end test"
	terraformApply(t, opts)
	expectNoChange(t, opts)
	if second := output(t, opts, "account_id"); second == first {
		t.Errorf("the service account was not replaced: still %s", first)
	}
}
