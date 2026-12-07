// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

// fakeObjectID is the identifier of the object of a repository of the
// fake Hub: 24 hexadecimal digits, as on the Hub.
func fakeObjectID(repo *fakeRepo) string {
	sum := sha256.Sum256([]byte(repo.Type + "/" + repo.ID))
	return hex.EncodeToString(sum[:12])
}

// mcpSpaces returns the names of the Spaces of the MCP settings of the
// fake Hub.
func (h *fakeHub) mcpSpaces() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.mcpSpaceNames()
}

// mcpSpaceNames is mcpSpaces for a caller that holds the lock. A Space
// that was deleted is not a tool anymore.
func (h *fakeHub) mcpSpaceNames() []string {
	names := []string{}
	for _, id := range h.mcpTools {
		for _, repo := range h.repos {
			if repo.Type == "space" && fakeObjectID(repo) == id {
				names = append(names, repo.ID)
			}
		}
	}
	return names
}

// serveMCP answers /api/settings/mcp like the Hub, and returns false for
// another address.
func (h *fakeHub) serveMCP(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	if r.URL.Path != "/api/settings/mcp" {
		return false
	}
	switch r.Method {
	case http.MethodGet:
		tools := []map[string]string{}
		for _, id := range h.mcpTools {
			for _, repo := range h.repos {
				if repo.Type == "space" && fakeObjectID(repo) == id {
					tools = append(tools, map[string]string{"_id": id, "name": repo.ID, "emoji": "x", "subdomain": "x"})
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"experimental": []string{}, "spaceTools": tools})
	case http.MethodPut:
		var body struct {
			SpaceTools []struct {
				ID string `json:"_id"`
			} `json:"spaceTools"`
		}
		_ = json.Unmarshal(raw, &body)
		ids := []string{}
		for _, tool := range body.SpaceTools {
			known := false
			for _, repo := range h.repos {
				known = known || (repo.Type == "space" && fakeObjectID(repo) == tool.ID)
			}
			if !known {
				h.fail(w, http.StatusBadRequest, "Invalid space tool "+tool.ID)
				return true
			}
			ids = append(ids, tool.ID)
		}
		h.mcpTools = ids
		_ = json.NewEncoder(w).Encode(map[string]any{"experimental": []string{}, "spaceTools": body.SpaceTools})
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
	return true
}
