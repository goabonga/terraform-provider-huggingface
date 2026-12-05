// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ESpaceSecretResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_secret_resource", map[string]any{"name": name, "value": "first"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/API_KEY") {
		t.Errorf("output id: got %q", id)
	}

	// The value changes in place.
	opts.Vars["value"] = "second"
	applyInPlace(t, opts)
}
