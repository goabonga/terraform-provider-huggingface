// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseRepoFileID(t *testing.T) {
	valid := map[string][3]string{
		"model/alice/bert/main:README.md":            {"model/alice/bert", "main", "README.md"},
		"space/acme/app/feature/one:src/app.py":      {"space/acme/app", "feature/one", "src/app.py"},
		"dataset/acme/reviews/main:data/a:b/c.jsonl": {"dataset/acme/reviews", "main", "data/a:b/c.jsonl"},
	}
	for id, want := range valid {
		repo, branch, file, ok := parseRepoFileID(id)
		if !ok || repo.Type+"/"+repo.ID() != want[0] || branch != want[1] || file != want[2] {
			t.Errorf("%q: got %+v %q %q %v", id, repo, branch, file, ok)
		}
		if got := repoFileID(repo, branch, file); got != id {
			t.Errorf("%q: written back as %q", id, got)
		}
	}
	for _, id := range []string{
		"", "model/alice/bert/main", "model/alice/bert/main:", "model/alice/bert:README.md", "alice/bert/main:README.md",
		"model/alice/bert/main:/README.md", "model/alice/bert/main:docs//notes.md", "model/alice/bert/main:../notes.md",
		"model/alice/bert/main:docs/",
	} {
		if _, _, _, ok := parseRepoFileID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
