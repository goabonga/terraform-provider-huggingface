// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// bucket returns a copy of a bucket of the fake Hub, by namespace/name, or
// nil.
func (h *fakeHub) bucket(id string) *client.Bucket {
	h.mu.Lock()
	defer h.mu.Unlock()
	if found, ok := h.buckets[id]; ok {
		return &found
	}
	return nil
}

// serveBuckets answers /api/buckets/{namespace}/{name}[/settings] like the
// Hub, and returns false for another address.
func (h *fakeHub) serveBuckets(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/buckets/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || len(parts) > 3 || (len(parts) == 3 && parts[2] != "settings") {
		h.fail(w, http.StatusNotFound, "Not found")
		return true
	}
	id := parts[0] + "/" + parts[1]
	bucket, exists := h.buckets[id]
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
			h.fail(w, http.StatusConflict, "You already created this bucket repo: "+id)
			return true
		}
		bucket = client.Bucket{ID: id, Private: body.Private}
		if body.Description != nil {
			bucket.Description = *body.Description
		}
		if len(body.CDN) > 0 {
			bucket.CDNRegions = body.CDN
		}
		h.buckets[id] = bucket
		_ = json.NewEncoder(w).Encode(map[string]string{"name": id, "id": h.objectID()})
	case !exists:
		h.fail(w, http.StatusNotFound, "Repository not found")
	case len(parts) == 2 && r.Method == http.MethodGet:
		described := map[string]any{"id": id, "author": parts[0], "private": bucket.Private, "repoType": "bucket"}
		// The Hub always gives the list, empty without a region.
		described["cdnRegions"] = append([]client.CDNRegion{}, bucket.CDNRegions...)
		if bucket.Description != "" {
			described["description"] = bucket.Description
		}
		_ = json.NewEncoder(w).Encode(described)
	case len(parts) == 2 && r.Method == http.MethodDelete:
		delete(h.buckets, id)
		w.WriteHeader(http.StatusNoContent)
	case len(parts) == 3 && r.Method == http.MethodPut:
		bucket.Private = body.Private
		if body.Description != nil {
			bucket.Description = *body.Description
		}
		if body.CDNRegions != nil {
			bucket.CDNRegions = nil
			if len(*body.CDNRegions) > 0 {
				bucket.CDNRegions = *body.CDNRegions
			}
		}
		h.buckets[id] = bucket
		_ = json.NewEncoder(w).Encode(map[string]bool{"private": bucket.Private})
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
	return true
}
