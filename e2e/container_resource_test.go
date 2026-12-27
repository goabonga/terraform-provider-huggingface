// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2EContainerResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "container_resource", map[string]any{"name": name})
	apply(t, opts)
	id := output(t, opts, "id")
	if !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{
		"url":         "https://huggingface.co/containers/" + id,
		"description": "none",
		"cdn_regions": "none",
	})

	opts.Vars["description"] = "Made by an end-to-end test"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"description": "Made by an end-to-end test"})

	// Without a description, the one of the container is removed.
	delete(opts.Vars, "description")
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"description": "none"})

	// The CDN is warmed up in two regions, then in none.
	opts.Vars["cdn_regions"] = []map[string]string{
		{"provider": "gcp", "region": "us"},
		{"provider": "aws", "region": "eu"},
	}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"cdn_regions": "aws/eu,gcp/us"})

	// They stay when the configuration stops managing them.
	delete(opts.Vars, "cdn_regions")
	expectNoChange(t, opts)

	opts.Vars["cdn_regions"] = []map[string]string{}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"cdn_regions": "none"})

	// Renamed in place: the container is not created again.
	opts.Vars["name"] = name + "-renamed"
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{
		"id":  id + "-renamed",
		"url": "https://huggingface.co/containers/" + id + "-renamed",
	})
}
