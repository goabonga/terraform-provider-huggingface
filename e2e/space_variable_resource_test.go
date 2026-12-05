// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ESpaceVariableResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_variable_resource", map[string]any{"name": name, "value": "openai-community/gpt2"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/MODEL_ID") {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"value": "openai-community/gpt2"})

	// The value changes in place.
	opts.Vars["value"] = "distilbert/distilgpt2"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"value": "distilbert/distilgpt2"})
}
