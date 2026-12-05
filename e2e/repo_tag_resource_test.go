// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ERepoTagResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_tag_resource", map[string]any{"name": name, "tag": "v1.0"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasPrefix(id, "model/") || !strings.HasSuffix(id, "/"+name+"/v1.0") {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"revision": "main", "at_main": "true"})

	// A message makes another tag, an object of its own.
	opts.Vars["message"] = "First release"
	plan := terraformPlan(t, opts)
	if !strings.Contains(plan, "1 to add, 0 to change, 1 to destroy") {
		t.Errorf("the message does not replace the tag:\n%s", plan)
	}
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"at_main": "false"})
}
