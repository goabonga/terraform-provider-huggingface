// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseCollectionItemID(t *testing.T) {
	const slug = "alice/my-models-6b1407bd1caa2fabe345c93c"
	valid := map[string][3]string{
		slug + "/model/alice/bert":   {slug, "model", "alice/bert"},
		slug + "/paper/1706.03762":   {slug, "paper", "1706.03762"},
		slug + "/collection/" + slug: {slug, "collection", slug},
	}
	for id, want := range valid {
		gotSlug, gotType, gotItem, ok := parseCollectionItemID(id)
		if !ok || [3]string{gotSlug, gotType, gotItem} != want {
			t.Errorf("%q: got %q %q %q %v", id, gotSlug, gotType, gotItem, ok)
		}
	}
	for _, id := range []string{"", slug, slug + "/model", slug + "/model/", slug + "/repo/alice/bert", "alice/my-models/model/alice/bert"} {
		if _, _, _, ok := parseCollectionItemID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
