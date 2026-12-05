// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// fakeOrg is what the fake Hub holds of an organization.
type fakeOrg struct {
	Groups []*client.ResourceGroup
}

// org returns an organization of the fake Hub, made on its first use. The
// caller holds the lock.
func (h *fakeHub) org(name string) *fakeOrg {
	if h.orgs[name] == nil {
		h.orgs[name] = &fakeOrg{}
	}
	return h.orgs[name]
}

// resourceGroups returns copies of the resource groups of an organization.
func (h *fakeHub) resourceGroups(org string) []client.ResourceGroup {
	h.mu.Lock()
	defer h.mu.Unlock()
	var groups []client.ResourceGroup
	for _, group := range h.org(org).Groups {
		groups = append(groups, *group)
	}
	return groups
}

// serveOrgs answers /api/organizations/{name}/... like the OpenAPI schema
// of the Hub describes it, and returns false for another address.
func (h *fakeHub) serveOrgs(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/organizations/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	org := h.org(parts[0])
	if len(parts) > 1 && parts[1] == "resource-groups" {
		h.serveResourceGroups(w, r.Method, org, parts[2:], raw)
		return true
	}
	h.fail(w, http.StatusNotFound, "Not found")
	return true
}

// serveResourceGroups answers the resource-groups[/{id}] routes.
func (h *fakeHub) serveResourceGroups(w http.ResponseWriter, method string, org *fakeOrg, parts []string, raw []byte) {
	var body struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	_ = json.Unmarshal(raw, &body)
	if len(parts) == 0 {
		if method != http.MethodPost || body.Name == "" {
			h.fail(w, http.StatusBadRequest, "Invalid input")
			return
		}
		group := &client.ResourceGroup{ID: h.objectID(), Name: body.Name, Users: []client.ResourceGroupUser{}}
		if body.Description != nil {
			group.Description = *body.Description
		}
		org.Groups = append(org.Groups, group)
		_ = json.NewEncoder(w).Encode(group)
		return
	}
	index := -1
	for i, group := range org.Groups {
		if group.ID == parts[0] {
			index = i
		}
	}
	if index < 0 {
		h.fail(w, http.StatusNotFound, "Resource group not found")
		return
	}
	group := org.Groups[index]
	if len(parts) > 1 && parts[1] == "users" {
		h.serveResourceGroupUsers(w, method, group, parts[2:], raw)
		return
	}
	switch {
	case len(parts) == 1 && method == http.MethodGet:
	case len(parts) == 1 && method == http.MethodPatch:
		if body.Name != "" {
			group.Name = body.Name
		}
		if body.Description != nil {
			group.Description = *body.Description
		}
	case len(parts) == 1 && method == http.MethodDelete:
		org.Groups = append(org.Groups[:index], org.Groups[index+1:]...)
		_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
		return
	default:
		h.fail(w, http.StatusNotFound, "Not found")
		return
	}
	_ = json.NewEncoder(w).Encode(group)
}

// serveResourceGroupUsers answers the users[/{username}] routes of a
// resource group. A member who inherits its role has the read one.
func (h *fakeHub) serveResourceGroupUsers(w http.ResponseWriter, method string, group *client.ResourceGroup, parts []string, raw []byte) {
	member := func(name, role string) client.ResourceGroupUser {
		user := client.ResourceGroupUser{Name: name, AssignedRole: role, Role: role}
		if role == client.RoleInherit {
			user.Role = client.RoleRead
		}
		return user
	}
	if len(parts) == 0 {
		var body struct {
			Users []struct {
				User string `json:"user"`
				Role string `json:"role"`
			} `json:"users"`
		}
		if err := json.Unmarshal(raw, &body); err != nil || method != http.MethodPost || len(body.Users) == 0 {
			h.fail(w, http.StatusBadRequest, "Invalid input")
			return
		}
		for _, user := range body.Users {
			if group.User(user.User) != nil {
				h.fail(w, http.StatusConflict, user.User+" is already in the resource group")
				return
			}
			group.Users = append(group.Users, member(user.User, user.Role))
		}
		_ = json.NewEncoder(w).Encode(group)
		return
	}
	index := -1
	for i, user := range group.Users {
		if user.Name == parts[0] {
			index = i
		}
	}
	var body struct {
		Role string `json:"role"`
	}
	_ = json.Unmarshal(raw, &body)
	switch {
	case index < 0 || len(parts) != 1:
		h.fail(w, http.StatusNotFound, "User not found in the resource group")
		return
	case method == http.MethodPatch && body.Role != "":
		group.Users[index] = member(parts[0], body.Role)
	case method == http.MethodDelete:
		group.Users = append(group.Users[:index], group.Users[index+1:]...)
	default:
		h.fail(w, http.StatusBadRequest, "Invalid input")
		return
	}
	_ = json.NewEncoder(w).Encode(group)
}
