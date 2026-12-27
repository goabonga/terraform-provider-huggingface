// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// spaceVolumes returns a copy of the volumes of a Space.
func (h *fakeHub) spaceVolumes(repoID string) []client.SpaceVolume {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]client.SpaceVolume(nil), h.volumes[repoID]...)
}

// serveVolumes sets or removes the volumes of a Space. As the Hub, it
// decides whether a volume is read-only when the request does not say: a
// repository is, a bucket is not.
func (h *fakeHub) serveVolumes(w http.ResponseWriter, method string, repo *fakeRepo, raw []byte) {
	if repo.Type != "space" {
		h.fail(w, http.StatusNotFound, "Not found")
		return
	}
	if method == http.MethodDelete {
		delete(h.volumes, repo.ID)
		_, _ = w.Write([]byte("OK"))
		return
	}
	var request struct {
		Volumes []client.SpaceVolume `json:"volumes"`
	}
	if err := json.Unmarshal(raw, &request); err != nil || len(request.Volumes) == 0 {
		h.fail(w, http.StatusBadRequest, "\"volumes\" must have at least one item")
		return
	}
	for i, volume := range request.Volumes {
		if !strings.HasPrefix(volume.MountPath, "/") {
			h.fail(w, http.StatusBadRequest, "\"mountPath\" must start with /")
			return
		}
		if volume.ReadOnly == nil {
			readOnly := volume.Type != client.SpaceVolumeBucket
			request.Volumes[i].ReadOnly = &readOnly
		}
	}
	h.volumes[repo.ID] = request.Volumes
	_ = json.NewEncoder(w).Encode(request)
}
