// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"testing"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestParseRepoImportID(t *testing.T) {
	ref, err := parseRepoImportID("space/alice/demo")
	if err != nil {
		t.Fatal(err)
	}
	if ref != (client.RepoRef{Type: "space", Namespace: "alice", Name: "demo"}) {
		t.Errorf("got %+v", ref)
	}
	if got := repoImportID(ref); got != "space/alice/demo" {
		t.Errorf("round trip: got %q", got)
	}
	for _, id := range []string{"", "alice/demo", "spaces/alice/demo", "space/alice/", "space//demo", "space/alice/demo/x"} {
		if _, err := parseRepoImportID(id); err == nil {
			t.Errorf("parseRepoImportID(%q): no error", id)
		}
	}
}
