// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// container returns a copy of a container of the fake Hub, by namespace/name, or
// nil.
func (h *fakeHub) container(id string) *client.Container {
	h.mu.Lock()
	defer h.mu.Unlock()
	if found, ok := h.containers[id]; ok {
		return &found
	}
	return nil
}

// moveContainer renames a container. As the Hub, it answers with a body
// that is not JSON.
func (h *fakeHub) moveContainer(w http.ResponseWriter, from, to string) {
	container, exists := h.containers[from]
	if !exists {
		h.fail(w, http.StatusNotFound, "Repository not found")
		return
	}
	if _, taken := h.containers[to]; taken {
		h.fail(w, http.StatusConflict, "A repository already has this name")
		return
	}
	namespace, _, _ := strings.Cut(to, "/")
	if namespace != fakeHubUser && namespace != fakeHubOrg {
		h.fail(w, http.StatusForbidden, "You don't have the rights to move to \""+namespace+"\"")
		return
	}
	delete(h.containers, from)
	container.ID = to
	h.containers[to] = container
	_, _ = w.Write([]byte("OK"))
}

// serveContainers answers /api/containers/{namespace}/{name}[/settings] like the
// Hub, and returns false for another address.
func (h *fakeHub) serveContainers(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/containers/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || len(parts) > 3 || (len(parts) == 3 && parts[2] != "settings") {
		h.fail(w, http.StatusNotFound, "Not found")
		return true
	}
	id := parts[0] + "/" + parts[1]
	container, exists := h.containers[id]
	// The description and the regions are absent of a request that leaves
	// them alone. The regions are named cdn at the creation.
	var body struct {
		Private     bool                `json:"private"`
		Description *string             `json:"description"`
		CDN         []client.CDNRegion  `json:"cdn"`
		CDNRegions  *[]client.CDNRegion `json:"cdnRegions"`
	}
	_ = json.Unmarshal(raw, &body)
	switch {
	case len(parts) == 2 && r.Method == http.MethodPost:
		if exists {
			h.fail(w, http.StatusConflict, "You already created this container repo: "+id)
			return true
		}
		container = client.Container{ID: id, Private: body.Private}
		if body.Description != nil {
			container.Description = *body.Description
		}
		if len(body.CDN) > 0 {
			container.CDNRegions = body.CDN
		}
		h.containers[id] = container
		_ = json.NewEncoder(w).Encode(map[string]string{"name": id, "id": h.objectID()})
	case !exists:
		h.fail(w, http.StatusNotFound, "Repository not found")
	case len(parts) == 2 && r.Method == http.MethodGet:
		described := map[string]any{"id": id, "author": parts[0], "private": container.Private, "repoType": "container"}
		// The Hub always gives the list, empty without a region.
		described["cdnRegions"] = append([]client.CDNRegion{}, container.CDNRegions...)
		if container.Description != "" {
			described["description"] = container.Description
		}
		_ = json.NewEncoder(w).Encode(described)
	case len(parts) == 2 && r.Method == http.MethodDelete:
		delete(h.containers, id)
		w.WriteHeader(http.StatusNoContent)
	case len(parts) == 3 && r.Method == http.MethodPut:
		container.Private = body.Private
		if body.Description != nil {
			container.Description = *body.Description
		}
		if body.CDNRegions != nil {
			container.CDNRegions = nil
			if len(*body.CDNRegions) > 0 {
				container.CDNRegions = *body.CDNRegions
			}
		}
		h.containers[id] = container
		_ = json.NewEncoder(w).Encode(map[string]bool{"private": container.Private})
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
	return true
}
