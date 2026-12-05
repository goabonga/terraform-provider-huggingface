// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const refsJSON = `{
	"tags": [{"name": "v1.0", "ref": "refs/tags/v1.0", "targetCommit": "61ed73d67d46f1a001280a3a2af7a0a131243d19"}],
	"branches": [
		{"name": "feature/one", "ref": "refs/heads/feature/one", "targetCommit": "154ecd9feaf253f9202042f1c79a591f5e3ec0e0"},
		{"name": "main", "ref": "refs/heads/main", "targetCommit": "154ecd9feaf253f9202042f1c79a591f5e3ec0e0"}
	],
	"converts": []
}`

func TestGetRepoRefs(t *testing.T) {
	c, calls := record(t, http.StatusOK, refsJSON)
	refs, err := c.GetRepoRefs(context.Background(), space)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs.Branches) != 2 || len(refs.Tags) != 1 {
		t.Errorf("got %+v", refs)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo/refs", nil)
}

func TestGetBranchAndTag(t *testing.T) {
	c, _ := record(t, http.StatusOK, refsJSON)
	ctx := context.Background()
	branch, err := c.GetBranch(ctx, space, "feature/one")
	if err != nil || branch.TargetCommit != "154ecd9feaf253f9202042f1c79a591f5e3ec0e0" {
		t.Errorf("branch: got %+v, %v", branch, err)
	}
	tag, err := c.GetTag(ctx, space, "v1.0")
	if err != nil || tag.TargetCommit != "61ed73d67d46f1a001280a3a2af7a0a131243d19" {
		t.Errorf("tag: got %+v, %v", tag, err)
	}
	// A branch is not a tag, and the other way round.
	if _, err := c.GetBranch(ctx, space, "v1.0"); !IsNotFound(err) {
		t.Errorf("branch v1.0: got %v, want a not found error", err)
	}
	if _, err := c.GetTag(ctx, space, "main"); !IsNotFound(err) {
		t.Errorf("tag main: got %v, want a not found error", err)
	}
}

func TestCreateBranch(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"success": true}`)
	if err := c.CreateBranch(context.Background(), space, "dev", ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/branch/dev", map[string]any{})

	c, calls = record(t, http.StatusOK, `{"success": true}`)
	if err := c.CreateBranch(context.Background(), space, "dev", "v1.0"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/branch/dev", map[string]any{"startingPoint": "v1.0"})
}

// The slash of a name is escaped: it is one segment of the path.
func TestRefNamesAreEscaped(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.EscapedPath())
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(server.Close)
	c, err := New(server.URL, "hf_test", "test/1.0")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, call := range []func() error{
		func() error { return c.CreateBranch(ctx, space, "feature/one", "") },
		func() error { return c.DeleteBranch(ctx, space, "feature/one") },
		func() error { return c.CreateTag(ctx, space, "v1.0", "feature/one", "") },
		func() error { return c.DeleteTag(ctx, space, "release/v1.0") },
	} {
		if err := call(); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"POST /api/spaces/alice/demo/branch/feature%2Fone",
		"DELETE /api/spaces/alice/demo/branch/feature%2Fone",
		"POST /api/spaces/alice/demo/tag/feature%2Fone",
		"DELETE /api/spaces/alice/demo/tag/release%2Fv1.0",
	}
	if len(paths) != len(want) {
		t.Fatalf("got %v", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("request %d: got %q, want %q", i, paths[i], want[i])
		}
	}
}

func TestCreateTag(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.CreateTag(context.Background(), space, "v1.0", "main", "first release"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/tag/main", map[string]any{"tag": "v1.0", "message": "first release"})

	c, calls = record(t, http.StatusOK, `{}`)
	if err := c.CreateTag(context.Background(), space, "v1.0", "main", ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/spaces/alice/demo/tag/main", map[string]any{"tag": "v1.0"})
}

func TestDeleteBranchAndTag(t *testing.T) {
	c, calls := record(t, http.StatusForbidden, `{"error": "Cannot delete refs/heads/main"}`)
	if err := c.DeleteBranch(context.Background(), space, "main"); err == nil || IsNotFound(err) {
		t.Errorf("got %v", err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/branch/main", nil)

	c, calls = record(t, http.StatusNotFound, `{"error": "Invalid rev id: v1.0"}`)
	if err := c.DeleteTag(context.Background(), space, "v1.0"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/tag/v1.0", nil)
}
