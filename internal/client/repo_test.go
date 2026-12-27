// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

// call is a request the test server received.
type call struct {
	method string
	path   string
	body   map[string]any
}

// record serves status and response to every request and returns what it
// received.
func record(t *testing.T, status int, response string) (*Client, *[]call) {
	t.Helper()
	var calls []call
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got := call{method: r.Method, path: r.URL.Path}
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("content type: got %q", r.Header.Get("Content-Type"))
			}
			if err := json.Unmarshal(raw, &got.body); err != nil {
				t.Errorf("body: %v", err)
			}
		}
		calls = append(calls, got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	})
	return c, &calls
}

func expectCall(t *testing.T, calls *[]call, method, path string, body map[string]any) {
	t.Helper()
	if len(*calls) != 1 {
		t.Fatalf("got %d requests, want 1", len(*calls))
	}
	got := (*calls)[0]
	if got.method != method || got.path != path {
		t.Errorf("request: got %s %s, want %s %s", got.method, got.path, method, path)
	}
	want, _ := json.Marshal(body)
	have, _ := json.Marshal(got.body)
	if string(have) != string(want) {
		t.Errorf("body: got %s, want %s", have, want)
	}
}

var space = RepoRef{Type: RepoTypeSpace, Namespace: "alice", Name: "demo"}

func TestRepoRef(t *testing.T) {
	c, _ := record(t, http.StatusOK, "")
	cases := []struct {
		ref  RepoRef
		api  string
		page string
	}{
		{RepoRef{RepoTypeModel, "alice", "bert"}, "/api/models/alice/bert", "/alice/bert"},
		{RepoRef{RepoTypeDataset, "acme", "reviews"}, "/api/datasets/acme/reviews", "/datasets/acme/reviews"},
		{space, "/api/spaces/alice/demo", "/spaces/alice/demo"},
	}
	for _, tc := range cases {
		if got := tc.ref.apiPath(); got != tc.api {
			t.Errorf("api path: got %q, want %q", got, tc.api)
		}
		if got := c.RepoURL(tc.ref); got != c.Endpoint()+tc.page {
			t.Errorf("url: got %q, want %q", got, c.Endpoint()+tc.page)
		}
	}
	if got := space.ID(); got != "alice/demo" {
		t.Errorf("id: got %q", got)
	}
}

func TestCreateRepo(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"url": "https://hub/spaces/alice/demo", "name": "alice/demo", "id": "1"}`)
	if err := c.CreateRepo(context.Background(), space, CreateRepoOptions{Private: true, SDK: "docker"}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/repos/create", map[string]any{
		"type": "space", "name": "demo", "organization": "alice", "private": true, "sdk": "docker",
	})
}

func TestCreateRepoWithoutSDK(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{}`)
	model := RepoRef{Type: RepoTypeModel, Namespace: "alice", Name: "bert"}
	if err := c.CreateRepo(context.Background(), model, CreateRepoOptions{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/repos/create", map[string]any{
		"type": "model", "name": "bert", "organization": "alice", "private": false,
	})
}

func TestGetRepo(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"id": "alice/demo", "private": true, "sdk": "gradio", "likes": 3}`)
	repo, err := c.GetRepo(context.Background(), space)
	if err != nil {
		t.Fatal(err)
	}
	if *repo != (Repo{ID: "alice/demo", Private: true, SDK: "gradio"}) {
		t.Errorf("got %+v", repo)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo", nil)
}

func TestGetRepoNotFound(t *testing.T) {
	c, _ := record(t, http.StatusNotFound, `{"error": "Repository not found"}`)
	_, err := c.GetRepo(context.Background(), space)
	if !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
	if IsNotFound(ErrNoToken) || IsNotFound(nil) {
		t.Error("IsNotFound accepts other errors")
	}
}

func TestGetRepoWithoutID(t *testing.T) {
	c, _ := record(t, http.StatusOK, `{}`)
	if _, err := c.GetRepo(context.Background(), space); err == nil {
		t.Error("no error")
	}
}

func TestSetRepoPrivate(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"private": false}`)
	if err := c.SetRepoPrivate(context.Background(), space, false); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/spaces/alice/demo/settings", map[string]any{"private": false})
}

func TestGetRepoGated(t *testing.T) {
	for answer, want := range map[string]Gated{
		`{"id": "alice/demo", "gated": false}`:    "",
		`{"id": "alice/demo"}`:                    "",
		`{"id": "alice/demo", "gated": "auto"}`:   RepoGatedAuto,
		`{"id": "alice/demo", "gated": "manual"}`: RepoGatedManual,
	} {
		c, _ := record(t, http.StatusOK, answer)
		repo, err := c.GetRepo(context.Background(), space)
		if err != nil {
			t.Fatalf("%s: %v", answer, err)
		}
		if repo.Gated != want {
			t.Errorf("%s: got %q, want %q", answer, repo.Gated, want)
		}
	}
	c, _ := record(t, http.StatusOK, `{"id": "alice/demo", "gated": true}`)
	if _, err := c.GetRepo(context.Background(), space); err == nil {
		t.Error("gated true: no error")
	}
}

func TestSetRepoGated(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"gated": "manual"}`)
	if err := c.SetRepoGated(context.Background(), space, RepoGatedManual); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/spaces/alice/demo/settings", map[string]any{"gated": "manual"})
}

func TestSetRepoGatedOff(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"gated": false}`)
	if err := c.SetRepoGated(context.Background(), space, ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/spaces/alice/demo/settings", map[string]any{"gated": false})
}

func TestGetRepoDiscussionsDisabled(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"discussions": [], "count": 0, "start": 0}`)
	disabled, err := c.GetRepoDiscussionsDisabled(context.Background(), space)
	if err != nil || disabled {
		t.Errorf("enabled: got %t (%v)", disabled, err)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo/discussions", nil)

	c, _ = record(t, http.StatusForbidden, `{"error": "Discussions are disabled for this repo"}`)
	disabled, err = c.GetRepoDiscussionsDisabled(context.Background(), space)
	if err != nil || !disabled {
		t.Errorf("disabled: got %t (%v)", disabled, err)
	}
}

// Another refusal is an error, not disabled discussions.
func TestGetRepoDiscussionsDisabledFails(t *testing.T) {
	for status, answer := range map[int]string{
		http.StatusForbidden: `{"error": "Forbidden"}`,
		http.StatusNotFound:  `{"error": "Repository not found"}`,
	} {
		c, _ := record(t, status, answer)
		if disabled, err := c.GetRepoDiscussionsDisabled(context.Background(), space); err == nil || disabled {
			t.Errorf("%d: got %t (%v), want an error", status, disabled, err)
		} else if refused := errors.Is(err, ErrDiscussionsRefused); refused != (status == http.StatusForbidden) {
			t.Errorf("%d: refused is %t", status, refused)
		}
	}
}

func TestSetRepoDiscussionsDisabled(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"discussionsDisabled": true}`)
	if err := c.SetRepoDiscussionsDisabled(context.Background(), space, true); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/spaces/alice/demo/settings", map[string]any{"discussionsDisabled": true})
}

func TestMoveRepo(t *testing.T) {
	c, calls := record(t, http.StatusOK, "")
	to := RepoRef{Type: RepoTypeSpace, Namespace: "acme", Name: "app"}
	if err := c.MoveRepo(context.Background(), space, to); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/repos/move", map[string]any{
		"fromRepo": "alice/demo", "toRepo": "acme/app", "type": "space",
	})
}

func TestDeleteRepo(t *testing.T) {
	c, calls := record(t, http.StatusOK, "")
	if err := c.DeleteRepo(context.Background(), space); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/repos/delete", map[string]any{
		"type": "space", "name": "demo", "organization": "alice",
	})
}
