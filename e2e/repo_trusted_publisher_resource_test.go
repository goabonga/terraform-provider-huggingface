// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ERepoTrustedPublisherResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_trusted_publisher_resource", map[string]any{"name": name})
	apply(t, opts)
	first := output(t, opts, "publisher_id")
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/"+first) {
		t.Errorf("output id: got %q", id)
	}
	// The permission the Hub gives by default, and leaves out of its answers.
	expectOutputs(t, opts, map[string]string{"permissions": "repo.content.write"})

	// The Hub cannot change a publisher: other permissions replace it.
	opts.Vars["permissions"] = []string{"repo.content.read"}
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"permissions": "repo.content.read"})
	if second := output(t, opts, "publisher_id"); second == first {
		t.Errorf("the publisher was not replaced: still %s", first)
	}
}
