// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// fakeLFS is the content the fake Hub stores with Git LFS, as the Hub does
// for the files the .gitattributes of a repository name.
const fakeLFS = "LFS"

// file returns the content of a file of the default branch of fakeRefsRepo,
// and whether the branch has it.
func (h *fakeHub) file(path string) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	content, ok := h.files[fakeRefsRepo+"@main"][path]
	return content, ok
}

// putFile writes a file of the default branch of fakeRefsRepo, as a push
// does.
func (h *fakeHub) putFile(path, content string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.filesOf(fakeRefsRepo, "main")[path] = content
}

// filesOf returns the files of a branch. The caller holds the lock.
func (h *fakeHub) filesOf(repo, branch string) map[string]string {
	key := repo + "@" + branch
	if h.files[key] == nil {
		h.files[key] = map[string]string{}
	}
	return h.files[key]
}

// serveFile answers the address a file is read at:
// [/{type}s]/{namespace}/{name}/resolve/{branch}/{path}. It returns false
// for another address.
func (h *fakeHub) serveFile(w http.ResponseWriter, r *http.Request) bool {
	before, after, found := strings.Cut(r.URL.Path, "/resolve/")
	if !found || r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	repo := "model" + before
	for _, kind := range []string{"dataset", "space"} {
		if rest, ok := strings.CutPrefix(before, "/"+kind+"s/"); ok {
			repo = kind + "/" + rest
		}
	}
	// The branches of the tests have no slash.
	branch, path, _ := strings.Cut(after, "/")
	content, ok := h.files[repo+"@"+branch][path]
	if _, exists := h.repos[repo]; !exists || !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Entry not found"))
		return true
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = w.Write([]byte(content))
	return true
}

// serveFiles answers the paths-info/{branch} and commit/{branch} routes of
// a repository like the Hub: a commit moves its branch.
func (h *fakeHub) serveFiles(w http.ResponseWriter, repo, action, branch string, raw []byte) {
	if _, exists := h.refsOf(repo).Branches[branch]; !exists {
		h.fail(w, http.StatusNotFound, "Invalid rev id: "+branch)
		return
	}
	files := h.filesOf(repo, branch)
	if action == "paths-info" {
		var request struct {
			Paths []string `json:"paths"`
		}
		_ = json.Unmarshal(raw, &request)
		found := []map[string]any{}
		for _, path := range request.Paths {
			content, ok := files[path]
			if !ok {
				continue
			}
			entry := map[string]any{"type": "file", "path": path, "oid": client.BlobID(content), "size": len(content)}
			if content == fakeLFS {
				entry["lfs"] = map[string]int{"pointerSize": 130}
			}
			found = append(found, entry)
		}
		_ = json.NewEncoder(w).Encode(found)
		return
	}
	lines := bufio.NewScanner(bytes.NewReader(raw))
	lines.Buffer(nil, 4<<20)
	for lines.Scan() {
		var line struct {
			Key   string            `json:"key"`
			Value map[string]string `json:"value"`
		}
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			h.fail(w, http.StatusBadRequest, "Invalid commit")
			return
		}
		path := line.Value["path"]
		switch line.Key {
		case "file":
			files[path] = line.Value["content"]
		case "deletedFile":
			if _, ok := files[path]; !ok {
				h.fail(w, http.StatusNotFound, "A file with the name \""+path+"\" does not exist")
				return
			}
			delete(files, path)
		}
	}
	commit := h.commit()
	h.refsOf(repo).Branches[branch] = commit
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "commitOid": commit, "hookOutput": ""})
}

// serveOneCommit serves a request, and refuses a commit sent to a
// repository that is receiving one. The Hub queues such commits and
// answers this to those that wait too long: the fake does not wait.
func (h *fakeHub) serveOneCommit(w http.ResponseWriter, r *http.Request) {
	repo, _, isCommit := strings.Cut(r.URL.Path, "/commit/")
	if !isCommit {
		h.serve(w, r)
		return
	}
	if _, busy := h.committing.LoadOrStore(repo, true); busy {
		w.Header().Set("Content-Type", "application/json")
		h.fail(w, http.StatusTooManyRequests, "maximum time in concurrency queue reached")
		return
	}
	defer h.committing.Delete(repo)
	// Long enough for another commit to arrive meanwhile.
	time.Sleep(20 * time.Millisecond)
	h.serve(w, r)
}
