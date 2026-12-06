// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBlobID(t *testing.T) {
	// git hash-object gives the same identifiers.
	for content, want := range map[string]string{
		"":                              "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391",
		"hello\n":                       "ce013625030ba8dba906f756967f9e9ca394464a",
		"# Hello\n\nfrom the probe é\n": "be474cc66c6c5b30d2fae13b16e776bbc0d7e7e9",
	} {
		if got := BlobID(content); got != want {
			t.Errorf("%q: got %s, want %s", content, got, want)
		}
	}
}

func TestGetRepoFile(t *testing.T) {
	const answer = `[
		{"type": "directory", "oid": "33fd0386c60634cd79c99547ec4466ca2816c6c0", "size": 0, "path": "docs"},
		{"type": "file", "oid": "be474cc66c6c5b30d2fae13b16e776bbc0d7e7e9", "size": 27, "path": "docs/notes.md"},
		{"type": "file", "oid": "0000000000000000000000000000000000000001", "size": 3, "path": "weights.bin", "lfs": {"pointerSize": 130}}
	]`
	c, calls := record(t, http.StatusOK, answer)
	ctx := context.Background()
	file, err := c.GetRepoFile(ctx, space, "feature/one", "docs/notes.md")
	if err != nil {
		t.Fatal(err)
	}
	if *file != (RepoFile{Path: "docs/notes.md", BlobID: "be474cc66c6c5b30d2fae13b16e776bbc0d7e7e9", Size: 27}) {
		t.Errorf("got %+v", file)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/paths-info/feature/one", map[string]any{"paths": []string{"docs/notes.md"}})

	c, _ = record(t, http.StatusOK, answer)
	if file, err := c.GetRepoFile(ctx, space, "main", "weights.bin"); err != nil || !file.LFS {
		t.Errorf("weights.bin: got %+v, %v", file, err)
	}
	// A directory is not a file, and the Hub leaves out what is missing.
	for _, path := range []string{"docs", "nope.txt"} {
		c, _ = record(t, http.StatusOK, answer)
		if _, err := c.GetRepoFile(ctx, space, "main", path); !IsNotFound(err) {
			t.Errorf("%s: got %v, want a not found error", path, err)
		}
	}
}

func TestReadRepoFile(t *testing.T) {
	const content = "# Hello\n\nnot json\n"
	cases := map[RepoRef]string{
		{RepoTypeModel, "alice", "bert"}:     "/alice/bert/resolve/feature%2Fone/docs/my%20notes.md",
		{RepoTypeDataset, "acme", "reviews"}: "/datasets/acme/reviews/resolve/feature%2Fone/docs/my%20notes.md",
		{RepoTypeSpace, "alice", "demo"}:     "/spaces/alice/demo/resolve/feature%2Fone/docs/my%20notes.md",
	}
	for ref, want := range cases {
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if got := r.Method + " " + r.URL.EscapedPath(); got != "GET "+want {
				t.Errorf("request: got %s, want GET %s", got, want)
			}
			_, _ = w.Write([]byte(content))
		})
		got, err := c.ReadRepoFile(context.Background(), ref, "feature/one", "docs/my notes.md")
		if err != nil || got != content {
			t.Errorf("%v: got %q, %v", ref, got, err)
		}
	}
}

// commitLines serves the answer of a commit and returns the lines of the
// request it received.
func commitLines(t *testing.T, path string) (*Client, *[]map[string]any) {
	t.Helper()
	var lines []map[string]any
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method + " " + r.URL.EscapedPath(); got != "POST "+path {
			t.Errorf("request: got %s, want POST %s", got, path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-ndjson" {
			t.Errorf("content type: got %q", got)
		}
		raw, _ := io.ReadAll(r.Body)
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var decoded map[string]any
			if err := json.Unmarshal([]byte(line), &decoded); err != nil {
				t.Errorf("line %q: %v", line, err)
			}
			lines = append(lines, decoded)
		}
		_, _ = w.Write([]byte(`{"success": true, "commitOid": "ef856a2aa8a5523e3c27bf25a1456fa067234bd4", "hookOutput": ""}`))
	})
	return c, &lines
}

func expectLines(t *testing.T, lines *[]map[string]any, want ...map[string]any) {
	t.Helper()
	have, _ := json.Marshal(*lines)
	wanted, _ := json.Marshal(want)
	if string(have) != string(wanted) {
		t.Errorf("lines: got %s, want %s", have, wanted)
	}
}

func TestWriteRepoFile(t *testing.T) {
	c, lines := commitLines(t, "/api/spaces/alice/demo/commit/feature%2Fone")
	commit, err := c.WriteRepoFile(context.Background(), space, "feature/one", "docs/notes.md", "# Hello\n", "Add the notes")
	if err != nil || commit != "ef856a2aa8a5523e3c27bf25a1456fa067234bd4" {
		t.Fatalf("got %q, %v", commit, err)
	}
	expectLines(t, lines,
		map[string]any{"key": "header", "value": map[string]string{"summary": "Add the notes"}},
		map[string]any{"key": "file", "value": map[string]string{"content": "# Hello\n", "encoding": "utf-8", "path": "docs/notes.md"}},
	)
}

func TestWriteRepoFileTooLarge(t *testing.T) {
	c := serve(t, func(http.ResponseWriter, *http.Request) {
		t.Error("a request was sent")
	})
	_, err := c.WriteRepoFile(context.Background(), space, "main", "big.txt", strings.Repeat("x", MaxFileSize+1), "Add")
	if err == nil {
		t.Error("no error")
	}
}

func TestDeleteRepoFile(t *testing.T) {
	c, lines := commitLines(t, "/api/spaces/alice/demo/commit/main")
	if _, err := c.DeleteRepoFile(context.Background(), space, "main", "docs/notes.md", "Delete the notes"); err != nil {
		t.Fatal(err)
	}
	expectLines(t, lines,
		map[string]any{"key": "header", "value": map[string]string{"summary": "Delete the notes"}},
		map[string]any{"key": "deletedFile", "value": map[string]string{"path": "docs/notes.md"}},
	)
}

func TestDeleteRepoFileMissing(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error": "A file with the name \"docs/notes.md\" does not exist"}`))
	})
	if _, err := c.DeleteRepoFile(context.Background(), space, "main", "docs/notes.md", "Delete"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

func TestCommitsToARepositoryAreSentOneAfterTheOther(t *testing.T) {
	// The commits the Space is receiving, and whether two overlapped.
	var inFlight atomic.Int32
	var overlapped atomic.Bool
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/spaces/") {
			if inFlight.Add(1) > 1 {
				overlapped.Store(true)
			}
			defer inFlight.Add(-1)
		}
		time.Sleep(10 * time.Millisecond)
		_, _ = w.Write([]byte(`{"commitOid": "ef856a2aa8a5523e3c27bf25a1456fa067234bd4"}`))
	})
	// Four commits to a Space, and one to another repository meanwhile.
	other := RepoRef{Type: RepoTypeModel, Namespace: "alice", Name: "bert"}
	var wait sync.WaitGroup
	for _, path := range []string{"README.md", "app.py", "requirements.txt", "text.py"} {
		wait.Go(func() {
			if _, err := c.WriteRepoFile(context.Background(), space, "main", path, "content\n", "Add "+path); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		})
	}
	wait.Go(func() {
		if _, err := c.DeleteRepoFile(context.Background(), other, "main", "notes.md", "Delete notes.md"); err != nil {
			t.Error(err)
		}
	})
	wait.Wait()
	if overlapped.Load() {
		t.Error("two commits were sent to the Space at the same time")
	}
}
