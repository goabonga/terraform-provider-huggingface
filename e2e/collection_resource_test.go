// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ECollectionResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "collection_resource", map[string]any{"title": name, "description": "Made by an end-to-end test"})
	apply(t, opts)
	id, slug := output(t, opts, "id"), output(t, opts, "slug")
	if len(id) != 24 || !strings.HasSuffix(slug, "/"+name+"-"+id) {
		t.Errorf("outputs: id %q, slug %q", id, slug)
	}
	expectOutputs(t, opts, map[string]string{"url": "https://huggingface.co/collections/" + slug})

	// A theme and no description, in place: the slug does not change.
	opts.Vars = map[string]any{"title": name, "theme": "green"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"slug": slug, "theme": "green"})

	// A new title changes the slug and keeps the identifier.
	opts.Vars = map[string]any{"title": name + " renamed", "theme": "green"}
	applyInPlace(t, opts)
	namespace, _, _ := strings.Cut(slug, "/")
	expectOutputs(t, opts, map[string]string{"id": id, "slug": namespace + "/" + name + "-renamed-" + id})
}
