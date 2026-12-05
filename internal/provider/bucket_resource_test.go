// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseBucketID(t *testing.T) {
	if ref, ok := parseBucketID("alice/data"); !ok || ref.Namespace != "alice" || ref.Name != "data" {
		t.Errorf("alice/data: got %+v %v", ref, ok)
	}
	for _, id := range []string{"", "data", "/data", "alice/", "alice/data/raw"} {
		if _, ok := parseBucketID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
