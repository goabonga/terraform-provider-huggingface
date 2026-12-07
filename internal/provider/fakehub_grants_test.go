// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"slices"
)

// fakeHubUsers are the users of the fake Hub, besides the owner of the
// token.
var fakeHubUsers = []string{"bob", "carol"}

// granted returns the users who were given the access to a repository of
// the fake Hub, by type/namespace/name.
func (h *fakeHub) granted(key string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.grants[key])
}

// serveGrants answers /api/{type}s/{namespace}/{name}/user-access-request/
// {action} like the Hub: grant and handle with a user, or the list of the
// requests of a status.
func (h *fakeHub) serveGrants(w http.ResponseWriter, method string, repo *fakeRepo, action, user, status string) {
	key := repo.Type + "/" + repo.ID
	at := slices.Index(h.grants[key], user)
	switch {
	case repo.Type == "space":
		h.fail(w, http.StatusNotFound, "Not found")
	case method == http.MethodGet:
		requests := []map[string]any{}
		if action == "accepted" {
			for _, name := range h.grants[key] {
				requests = append(requests, map[string]any{
					"requestId": h.objectID(), "status": "accepted", "user": map[string]string{"user": name},
				})
			}
		}
		_ = json.NewEncoder(w).Encode(requests)
	case method == http.MethodPost && action == "grant":
		switch {
		case repo.Gated == "":
			h.fail(w, http.StatusBadRequest, repo.Type+" "+repo.ID+" is not gated")
		case user != fakeHubUser && !slices.Contains(fakeHubUsers, user):
			h.fail(w, http.StatusNotFound, "User not found")
		case at >= 0:
			h.fail(w, http.StatusBadRequest, "That user already has access to the repo")
		default:
			h.grants[key] = append(h.grants[key], user)
			_, _ = w.Write([]byte("{}"))
		}
	case method == http.MethodPost && action == "handle" && status == "reset":
		if at < 0 {
			h.fail(w, http.StatusNotFound, "No access request found matching your criteria")
			return
		}
		h.grants[key] = slices.Delete(h.grants[key], at, at+1)
		_, _ = w.Write([]byte("{}"))
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}
