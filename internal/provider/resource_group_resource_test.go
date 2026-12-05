// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestSplitID(t *testing.T) {
	if parts, ok := splitID("acme/1/bob", 3); !ok || parts[0] != "acme" || parts[1] != "1" || parts[2] != "bob" {
		t.Errorf("got %v %v", parts, ok)
	}
	for _, id := range []string{"", "acme", "acme/", "/1", "acme/1/bob"} {
		if _, ok := splitID(id, 2); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
