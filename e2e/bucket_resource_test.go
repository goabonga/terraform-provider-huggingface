// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2EBucketResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "bucket_resource", map[string]any{"name": name})
	apply(t, opts)
	id := output(t, opts, "id")
	if !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{
		"url":         "https://huggingface.co/buckets/" + id,
		"description": "none",
	})

	opts.Vars["description"] = "Made by an end-to-end test"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"description": "Made by an end-to-end test"})

	// Without a description, the one of the bucket is removed.
	delete(opts.Vars, "description")
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"description": "none"})
}
