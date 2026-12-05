// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// trustedPublishers returns a copy of the trusted publishers of
// fakeRefsRepo.
func (h *fakeHub) trustedPublishers() []client.TrustedPublisher {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]client.TrustedPublisher(nil), h.publishers[fakeRefsRepo]...)
}

// servePublishers answers the settings/trusted-publishers[/{id}] routes of
// a repository like the Hub: it leaves the default permission out, accepts
// the same publisher twice and answers a deletion with text.
func (h *fakeHub) servePublishers(w http.ResponseWriter, method, repo, id string, raw []byte) {
	describe := func(publisher client.TrustedPublisher) client.TrustedPublisher {
		if len(publisher.Permissions) == 1 && publisher.Permissions[0] == client.PermissionRepoWrite {
			publisher.Permissions = nil
		}
		return publisher
	}
	switch {
	case method == http.MethodGet && id == "":
		listed := []client.TrustedPublisher{}
		for _, publisher := range h.publishers[repo] {
			listed = append(listed, describe(publisher))
		}
		_ = json.NewEncoder(w).Encode(listed)
	case method == http.MethodPost && id == "":
		var publisher client.TrustedPublisher
		if err := json.Unmarshal(raw, &publisher); err != nil || len(publisher.Claims) == 0 {
			h.fail(w, http.StatusBadRequest, "At least one claim is required")
			return
		}
		for _, claim := range publisher.Claims {
			if claim.Kind != client.ClaimEquals && claim.Kind != client.ClaimPrefix {
				h.fail(w, http.StatusBadRequest, "Invalid input")
				return
			}
		}
		publisher.ID = h.objectID()
		h.publishers[repo] = append(h.publishers[repo], publisher)
		_ = json.NewEncoder(w).Encode(describe(publisher))
	case method == http.MethodDelete && id != "":
		for i, publisher := range h.publishers[repo] {
			if publisher.ID == id {
				h.publishers[repo] = append(h.publishers[repo][:i], h.publishers[repo][i+1:]...)
				_, _ = w.Write([]byte("OK"))
				return
			}
		}
		h.fail(w, http.StatusNotFound, "Publisher not found")
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}
