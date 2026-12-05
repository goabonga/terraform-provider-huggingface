// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ECollectionItemResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "collection_item_resource", map[string]any{"title": name, "note": "A classic"})
	apply(t, opts)
	id, collection := output(t, opts, "id"), output(t, opts, "collection")
	if len(id) != 24 || !strings.Contains(collection, "/"+name+"-") {
		t.Errorf("outputs: id %q, collection %q", id, collection)
	}

	// Without its note, in place.
	opts.Vars = map[string]any{"title": name}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"id": id})

	// The collection is renamed: its items follow its slug and stay in it.
	opts.Vars = map[string]any{"title": name + " renamed", "note": "Still here"}
	plan := terraformPlan(t, opts)
	if !strings.Contains(plan, "0 to add, 3 to change, 0 to destroy") {
		t.Errorf("the rename is not an update in place of the collection and of its items:\n%s", plan)
	}
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"id": id})
	if renamed := output(t, opts, "collection"); !strings.Contains(renamed, "/"+name+"-renamed-") {
		t.Errorf("output collection: got %q", renamed)
	}
}
