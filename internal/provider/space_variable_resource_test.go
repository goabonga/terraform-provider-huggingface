// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseSpaceKeyID(t *testing.T) {
	repoID, key, err := parseSpaceKeyID("alice/demo/MODEL_ID")
	if err != nil {
		t.Fatal(err)
	}
	if repoID != "alice/demo" || key != "MODEL_ID" {
		t.Errorf("got %q and %q", repoID, key)
	}
	for _, id := range []string{"", "MODEL_ID", "alice/MODEL_ID", "alice/demo/", "alice/demo/1X", "a/b/c/KEY", "alice/de mo/KEY"} {
		if _, _, err := parseSpaceKeyID(id); err == nil {
			t.Errorf("parseSpaceKeyID(%q): no error", id)
		}
	}
}
