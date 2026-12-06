// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"testing"
)

func TestE2EResourceGroupResource(t *testing.T) {
	name := uniqueName(t)
	opts := orgSetup(t, "resource_group_resource", map[string]any{"name": name})
	apply(t, opts)
	group := output(t, opts, "group_id")
	expectOutputs(t, opts, map[string]string{"id": os.Getenv("HF_E2E_ORG") + "/" + group, "name": name})

	// The name and the description change in place.
	opts.Vars["name"] = name + "-renamed"
	opts.Vars["description"] = "Made by an end-to-end test"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"group_id": group, "name": name + "-renamed"})

	// Without a description, the one of the group is removed.
	delete(opts.Vars, "description")
	applyInPlace(t, opts)
}
