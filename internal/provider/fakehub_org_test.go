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
	// Members holds the members, by name.
	Members map[string]*client.OrgMember
	// Accounts holds the service accounts.
	Accounts []*client.ServiceAccount
	// Security is the network security settings.
	Security client.NetworkSecurity
}

// org returns an organization of the fake Hub, made on its first use. The
// caller holds the lock.
func (h *fakeHub) org(name string) *fakeOrg {
	if h.orgs[name] == nil {
		h.orgs[name] = &fakeOrg{Members: map[string]*client.OrgMember{}}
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
	if strings.Join(parts[1:], "/") == "settings/network-security" {
		// An organization without the plan of these settings.
		if parts[0] != fakeOrgName {
			h.fail(w, http.StatusForbidden, "Authorization error.")
			return true
		}
		if r.Method == http.MethodPatch {
			var settings client.NetworkSecurity
			if err := json.Unmarshal(raw, &settings); err != nil || settings.IPRanges == nil {
				h.fail(w, http.StatusBadRequest, "Invalid input")
				return true
			}
			org.Security = settings
		}
		described := org.Security
		if described.IPRanges == nil {
			described.IPRanges = []string{}
		}
		_ = json.NewEncoder(w).Encode(described)
		return true
	}
	if len(parts) > 1 && parts[1] == "service-accounts" {
		h.serveServiceAccounts(w, r.Method, parts[0], org, parts[2:], raw)
		return true
	}
	if len(parts) > 1 && parts[1] == "members" {
		h.serveOrgMembers(w, r, org, parts[2:], raw)
		return true
	}
	h.fail(w, http.StatusNotFound, "Not found")
	return true
}

// fakeOrgName is the organization of the tests.
const fakeOrgName = "acme"

// addOrgMember puts a member in the organization of the tests, as if the
// user had joined it before the test.
func (h *fakeHub) addOrgMember(username, role string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.org(fakeOrgName).Members[username] = &client.OrgMember{User: username, Fullname: strings.ToUpper(username[:1]) + username[1:], Role: role}
}

// orgMemberRole returns the role of a member of the organization of the
// tests, empty for someone who is not one.
func (h *fakeHub) orgMemberRole(username string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if member := h.org(fakeOrgName).Members[username]; member != nil {
		return member.Role
	}
	return ""
}

// serveOrgMembers answers members and members/{username}/role. The search
// of the list matches the start of a name.
func (h *fakeHub) serveOrgMembers(w http.ResponseWriter, r *http.Request, org *fakeOrg, parts []string, raw []byte) {
	if len(parts) == 0 && r.Method == http.MethodGet {
		found := []*client.OrgMember{}
		for name, member := range org.Members {
			if strings.HasPrefix(name, r.URL.Query().Get("search")) {
				found = append(found, member)
			}
		}
		_ = json.NewEncoder(w).Encode(found)
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	_ = json.Unmarshal(raw, &body)
	switch {
	case len(parts) != 2 || parts[1] != "role" || r.Method != http.MethodPut:
		h.fail(w, http.StatusNotFound, "Not found")
	case org.Members[parts[0]] == nil:
		h.fail(w, http.StatusNotFound, "User is not a member of the organization")
	case body.Role == "":
		h.fail(w, http.StatusBadRequest, "Invalid input")
	default:
		org.Members[parts[0]].Role = body.Role
	}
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

// serviceAccounts returns copies of the service accounts of the
// organization of the tests.
func (h *fakeHub) serviceAccounts() []client.ServiceAccount {
	h.mu.Lock()
	defer h.mu.Unlock()
	var accounts []client.ServiceAccount
	for _, account := range h.org(fakeOrgName).Accounts {
		accounts = append(accounts, *account)
	}
	return accounts
}

// serveServiceAccounts answers the service-accounts[/{id}] routes: a new
// account is answered with 201 and its name as fullname.
func (h *fakeHub) serveServiceAccounts(w http.ResponseWriter, method, name string, org *fakeOrg, parts []string, raw []byte) {
	if len(parts) == 0 {
		var body struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &body); err != nil || method != http.MethodPost || body.Name == "" {
			h.fail(w, http.StatusBadRequest, "Invalid input")
			return
		}
		account := &client.ServiceAccount{
			ID: h.objectID(), User: name + "-" + body.Name, Name: body.Name, Description: body.Description,
			Tokens: []client.ServiceAccountToken{},
		}
		org.Accounts = append(org.Accounts, account)
		w.WriteHeader(http.StatusCreated)
		described := map[string]string{"_id": account.ID, "user": account.User, "fullname": account.Name}
		if account.Description != "" {
			described["description"] = account.Description
		}
		_ = json.NewEncoder(w).Encode(described)
		return
	}
	index := -1
	for i, account := range org.Accounts {
		if account.ID == parts[0] {
			index = i
		}
	}
	switch {
	case index < 0:
		h.fail(w, http.StatusNotFound, "Service account not found")
	case len(parts) > 1 && parts[1] == "tokens":
		h.serveServiceAccountTokens(w, method, org.Accounts[index], parts[2:], raw)
	case len(parts) == 1 && method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(org.Accounts[index])
	case len(parts) == 1 && method == http.MethodDelete:
		org.Accounts = append(org.Accounts[:index], org.Accounts[index+1:]...)
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}

// serveServiceAccountTokens answers the tokens[/{id}] routes of a service
// account: the secret of a token is only in the answer that creates it.
func (h *fakeHub) serveServiceAccountTokens(w http.ResponseWriter, method string, account *client.ServiceAccount, parts []string, raw []byte) {
	var body struct {
		DisplayName string   `json:"displayName"`
		Permissions []string `json:"permissions"`
	}
	if err := json.Unmarshal(raw, &body); err != nil && method != http.MethodDelete {
		h.fail(w, http.StatusBadRequest, "Invalid input")
		return
	}
	if len(parts) == 0 {
		if method != http.MethodPost {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		token := client.ServiceAccountToken{ID: h.objectID(), DisplayName: body.DisplayName, Permissions: body.Permissions}
		account.Tokens = append(account.Tokens, token)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "hf_" + token.ID, "tokenInfo": token})
		return
	}
	index := -1
	for i, token := range account.Tokens {
		if token.ID == parts[0] {
			index = i
		}
	}
	switch {
	case index < 0 || len(parts) != 1:
		h.fail(w, http.StatusNotFound, "Token not found")
	case method == http.MethodPatch:
		account.Tokens[index].DisplayName = body.DisplayName
		account.Tokens[index].Permissions = body.Permissions
		_ = json.NewEncoder(w).Encode(account.Tokens[index])
	case method == http.MethodDelete:
		account.Tokens = append(account.Tokens[:index], account.Tokens[index+1:]...)
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}

// networkSecurity returns the network security settings of the
// organization of the tests.
func (h *fakeHub) networkSecurity() client.NetworkSecurity {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.org(fakeOrgName).Security
}
