// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
)

const resourceGroupAnswer = `{"id": "6b1489e35f905d98005d0042", "name": "research", "description": null,
	"autoJoin": {"enabled": false}, "resources": [],
	"users": [{"type": "user", "_id": "1", "fullname": "Bob", "name": "bob", "role": "write", "assignedRole": "inherit", "orgRole": "write"}]}`

func TestCreateResourceGroup(t *testing.T) {
	c, calls := record(t, http.StatusOK, resourceGroupAnswer)
	group, err := c.CreateResourceGroup(context.Background(), "acme", "research", "")
	if err != nil {
		t.Fatal(err)
	}
	if group.ID != "6b1489e35f905d98005d0042" || group.Name != "research" || group.Description != "" {
		t.Errorf("got %+v", group)
	}
	expectCall(t, calls, http.MethodPost, "/api/organizations/acme/resource-groups", map[string]any{"name": "research"})

	c, calls = record(t, http.StatusOK, resourceGroupAnswer)
	if _, err := c.CreateResourceGroup(context.Background(), "acme", "research", "Models"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/organizations/acme/resource-groups", map[string]any{"name": "research", "description": "Models"})
}

func TestGetResourceGroup(t *testing.T) {
	c, calls := record(t, http.StatusOK, resourceGroupAnswer)
	group, err := c.GetResourceGroup(context.Background(), "acme", "6b1489e35f905d98005d0042")
	if err != nil {
		t.Fatal(err)
	}
	if bob := group.User("bob"); bob == nil || *bob != (ResourceGroupUser{Name: "bob", AssignedRole: RoleInherit, Role: RoleWrite}) {
		t.Errorf("bob: got %+v", bob)
	}
	if group.User("carol") != nil {
		t.Error("carol is in the group")
	}
	expectCall(t, calls, http.MethodGet, "/api/organizations/acme/resource-groups/6b1489e35f905d98005d0042", nil)
}

func TestUpdateAndDeleteResourceGroup(t *testing.T) {
	c, calls := record(t, http.StatusOK, resourceGroupAnswer)
	if err := c.UpdateResourceGroup(context.Background(), "acme", "1", "research", ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPatch, "/api/organizations/acme/resource-groups/1", map[string]any{"name": "research", "description": ""})

	c, calls = record(t, http.StatusOK, `{"success": true}`)
	if err := c.DeleteResourceGroup(context.Background(), "acme", "1"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/organizations/acme/resource-groups/1", nil)
}

func TestResourceGroupUsers(t *testing.T) {
	c, calls := record(t, http.StatusOK, resourceGroupAnswer)
	if err := c.AddResourceGroupUser(context.Background(), "acme", "1", "bob", RoleInherit); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/organizations/acme/resource-groups/1/users", map[string]any{
		"users": []map[string]string{{"user": "bob", "role": "inherit"}},
	})

	c, calls = record(t, http.StatusOK, resourceGroupAnswer)
	if err := c.SetResourceGroupUserRole(context.Background(), "acme", "1", "bob", RoleRead); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPatch, "/api/organizations/acme/resource-groups/1/users/bob", map[string]any{"role": "read"})

	c, calls = record(t, http.StatusOK, resourceGroupAnswer)
	if err := c.RemoveResourceGroupUser(context.Background(), "acme", "1", "bob"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/organizations/acme/resource-groups/1/users/bob", nil)
}
