// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
)

// fakeRefs holds the branches and the tags of a repository of the fake Hub:
// what each one points at, by name.
type fakeRefs struct {
	Branches map[string]string
	Tags     map[string]string
}

// refsOf returns the branches and the tags of a repository, which has its
// default branch from the start. The caller holds the lock.
func (h *fakeHub) refsOf(repo string) *fakeRefs {
	if refs, ok := h.refs[repo]; ok {
		return refs
	}
	refs := &fakeRefs{Branches: map[string]string{"main": h.commit()}, Tags: map[string]string{}}
	h.refs[repo] = refs
	return refs
}

// commit returns the identifier of a new commit.
func (h *fakeHub) commit() string {
	h.lastObject++
	return fmt.Sprintf("%040x", h.lastObject)
}

// fakeRefsRepo is the repository the tests of the branches and of the tags
// work on.
const fakeRefsRepo = "model/alice/bert"

// gitRefs returns a copy of the branches and of the tags of fakeRefsRepo.
func (h *fakeHub) gitRefs() fakeRefs {
	h.mu.Lock()
	defer h.mu.Unlock()
	refs := h.refsOf(fakeRefsRepo)
	copied := fakeRefs{Branches: map[string]string{}, Tags: map[string]string{}}
	for name, commit := range refs.Branches {
		copied.Branches[name] = commit
	}
	for name, commit := range refs.Tags {
		copied.Tags[name] = commit
	}
	return copied
}

// pushTo moves a branch of fakeRefsRepo to a new commit, as a push does.
func (h *fakeHub) pushTo(branch string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	commit := h.commit()
	h.refsOf(fakeRefsRepo).Branches[branch] = commit
	return commit
}

// serveRefs answers the refs, branch/{name} and tag/{revision or name}
// routes of a repository like the Hub.
func (h *fakeHub) serveRefs(w http.ResponseWriter, method, repo, action, name string, body map[string]any) {
	refs := h.refsOf(repo)
	text := func(key string) string {
		s, _ := body[key].(string)
		return s
	}
	// resolve finds the commit of a branch, of a tag or of a commit.
	resolve := func(revision string) (string, bool) {
		if commit, ok := refs.Branches[revision]; ok {
			return commit, true
		}
		if commit, ok := refs.Tags[revision]; ok {
			return commit, true
		}
		for _, commit := range refs.Branches {
			if commit == revision {
				return commit, true
			}
		}
		return "", false
	}
	list := func(all map[string]string, prefix string) []map[string]string {
		listed := []map[string]string{}
		for name, commit := range all {
			listed = append(listed, map[string]string{"name": name, "ref": prefix + name, "targetCommit": commit})
		}
		sort.Slice(listed, func(i, j int) bool { return listed[i]["name"] < listed[j]["name"] })
		return listed
	}
	switch method + " " + action {
	case "GET refs":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"branches": list(refs.Branches, "refs/heads/"), "tags": list(refs.Tags, "refs/tags/"), "converts": []string{},
		})
	case "POST branch":
		if _, exists := refs.Branches[name]; exists {
			h.fail(w, http.StatusConflict, "Reference refs/heads/"+name+" already exists. Use overwrite=true to force it.")
			return
		}
		from := text("startingPoint")
		if from == "" {
			from = "main"
		}
		commit, ok := resolve(from)
		if !ok {
			h.fail(w, http.StatusNotFound, "Invalid rev id: refs/heads/"+name)
			return
		}
		refs.Branches[name] = commit
		_, _ = w.Write([]byte(`{"success": true}`))
	case "DELETE branch":
		if name == "main" {
			h.fail(w, http.StatusForbidden, "Cannot delete refs/heads/main")
			return
		}
		if _, exists := refs.Branches[name]; !exists {
			h.fail(w, http.StatusNotFound, "Invalid rev id: refs/heads/"+name)
			return
		}
		delete(refs.Branches, name)
		_, _ = w.Write([]byte(`{"success": true}`))
	case "POST tag":
		// The path names the revision, the body the tag.
		tag := text("tag")
		if _, exists := refs.Tags[tag]; exists {
			h.fail(w, http.StatusConflict, "Tag reference exists already")
			return
		}
		commit, ok := resolve(name)
		if !ok {
			h.fail(w, http.StatusNotFound, "Invalid rev id: "+name)
			return
		}
		// A tag with a message is an object of its own.
		if text("message") != "" {
			commit = h.commit()
		}
		refs.Tags[tag] = commit
		_, _ = w.Write([]byte(`{}`))
	case "DELETE tag":
		if _, exists := refs.Tags[name]; !exists {
			h.fail(w, http.StatusNotFound, "Invalid rev id: "+name)
			return
		}
		delete(refs.Tags, name)
		_, _ = w.Write([]byte(`{}`))
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}
