// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ERepoFileResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "repo_file_resource", map[string]any{"name": name, "content": "hello\n"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name+"/main:docs/notes.md") {
		t.Errorf("output id: got %q", id)
	}
	// The identifier git hash-object gives to this content.
	expectOutputs(t, opts, map[string]string{"blob_id": "ce013625030ba8dba906f756967f9e9ca394464a"})
	first := output(t, opts, "commit")

	// Another content is a commit, in place.
	opts.Vars["content"] = "# Notes\n\nÀ jour.\n"
	applyInPlace(t, opts)
	second := output(t, opts, "commit")
	if second == first {
		t.Errorf("the new content made no commit: main is still at %s", first)
	}

	// Another message alone commits nothing.
	opts.Vars["commit_message"] = "Rewrite the notes"
	applyInPlace(t, opts)
	if third := output(t, opts, "commit"); third != second {
		t.Errorf("the message alone made a commit: main went from %s to %s", second, third)
	}
}
