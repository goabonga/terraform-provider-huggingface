// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"slices"
	"strings"
	"testing"
)

func TestE2ERepoResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_resource", map[string]any{
		"name": name, "private": true, "gated": "auto", "discussions_disabled": true,
	})
	apply(t, opts)
	repoID := output(t, opts, "repo_id")
	namespace, _, _ := strings.Cut(repoID, "/")
	expectOutputs(t, opts, map[string]string{
		"id":      "model/" + namespace + "/" + name,
		"repo_id": namespace + "/" + name,
		"url":     "https://huggingface.co/" + namespace + "/" + name,
		"private": "true",
		"gated":   "auto",

		"discussions_disabled": "true",
	})

	// Renamed, made public, gated another way and open to discussions in
	// place: the repository is not created again.
	opts.Vars = map[string]any{"name": name + "-renamed", "private": false, "gated": "manual"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{
		"repo_id": namespace + "/" + name + "-renamed",
		"private": "false",
		"gated":   "manual",

		"discussions_disabled": "false",
	})

	// Not gated any more: the output is null, which the CLI does not keep.
	opts.Vars = map[string]any{"name": name + "-renamed", "private": false}
	applyInPlace(t, opts)
	if outputs := outputNames(t, opts); slices.Contains(outputs, "gated") {
		t.Errorf("the repository is still gated: outputs %v", outputs)
	}
}
