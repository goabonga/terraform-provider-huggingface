// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseGitRefID(t *testing.T) {
	valid := map[string][2]string{
		"model/alice/bert/dev":            {"model/alice/bert", "dev"},
		"space/acme/app/feature/one":      {"space/acme/app", "feature/one"},
		"dataset/acme/reviews/release/v1": {"dataset/acme/reviews", "release/v1"},
	}
	for id, want := range valid {
		repo, name, ok := parseGitRefID(id)
		if !ok || repo.Type+"/"+repo.ID() != want[0] || name != want[1] {
			t.Errorf("%q: got %+v %q %v", id, repo, name, ok)
		}
		if got := gitRefID(repo, name); got != id {
			t.Errorf("%q: written back as %q", id, got)
		}
	}
	for _, id := range []string{"", "alice/bert/dev", "model/alice/bert", "model/alice/bert/", "repo/alice/bert/dev", "model//bert/dev"} {
		if _, _, ok := parseGitRefID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
