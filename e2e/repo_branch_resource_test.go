// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"regexp"
	"strings"
	"testing"
)

var commit = regexp.MustCompile(`^[0-9a-f]{40}$`)

func TestE2ERepoBranchResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_branch_resource", map[string]any{"name": name, "branch": "dev"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasPrefix(id, "model/") || !strings.HasSuffix(id, "/"+name+"/dev") {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"starting_point": "main"})
	at := output(t, opts, "target_commit")
	if !commit.MatchString(at) {
		t.Errorf("output target_commit: got %q", at)
	}

	// Another name, with a slash, is another branch at the same commit.
	opts.Vars["branch"] = "feature/one"
	plan := terraformPlan(t, opts)
	if !strings.Contains(plan, "1 to add, 0 to change, 1 to destroy") {
		t.Errorf("the new name does not replace the branch:\n%s", plan)
	}
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"target_commit": at})
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/feature/one") {
		t.Errorf("output id: got %q", id)
	}
}
