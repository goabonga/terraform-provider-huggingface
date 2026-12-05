// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ERepoTagDataSource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_tag_data_source", map[string]any{"name": name})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"same_commit": "true"})
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/v1.0") {
		t.Errorf("output id: got %q", id)
	}
}
