// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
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
	opts.Vars = map[string]any{
		"name": name + "-renamed", "private": false, "gated": "manual", "discussions_disabled": false,
	}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{
		"repo_id": namespace + "/" + name + "-renamed",
		"private": "false",
		"gated":   "manual",

		"discussions_disabled": "false",
	})

	// The gating and the discussions stay when the configuration stops
	// managing them: gated is only given again to remove it.
	opts.Vars["discussions_disabled"] = true
	applyInPlace(t, opts)
	opts.Vars = map[string]any{"name": name + "-renamed", "private": true}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"gated": "manual", "discussions_disabled": "true"})

	opts.Vars["gated"] = "none"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"gated": "none"})
}
