// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// The roles of a member of an organization.
const (
	RoleAdmin       = "admin"
	RoleWrite       = "write"
	RoleContributor = "contributor"
	RoleRead        = "read"
	RoleNoAccess    = "no_access"
	// RoleInherit is, in a resource group, the role the member has in the
	// organization.
	RoleInherit = "inherit"
)

// OrgRoles lists the roles of a member of an organization.
var OrgRoles = []string{RoleAdmin, RoleWrite, RoleContributor, RoleRead, RoleNoAccess}

// ResourceGroupRoles lists the roles of a member of a resource group.
var ResourceGroupRoles = append(append([]string{}, OrgRoles...), RoleInherit)

// ResourceGroup is a resource group of an organization.
type ResourceGroup struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Users       []ResourceGroupUser `json:"users"`
}

// ResourceGroupUser is a member of a resource group.
type ResourceGroupUser struct {
	Name string `json:"name"`
	// AssignedRole is the role given in the group, RoleInherit included;
	// Role is the one it amounts to.
	AssignedRole string `json:"assignedRole"`
	Role         string `json:"role"`
}

// User returns a member of the group, or nil.
func (g *ResourceGroup) User(username string) *ResourceGroupUser {
	for i := range g.Users {
		if g.Users[i].Name == username {
			return &g.Users[i]
		}
	}
	return nil
}

func orgPath(org string) string {
	return "/api/organizations/" + url.PathEscape(org)
}

func resourceGroupPath(org, id string) string {
	return orgPath(org) + "/resource-groups/" + url.PathEscape(id)
}

// CreateResourceGroup creates a resource group in an organization.
func (c *Client) CreateResourceGroup(ctx context.Context, org, name, description string) (*ResourceGroup, error) {
	body := map[string]string{"name": name}
	if description != "" {
		body["description"] = description
	}
	var group ResourceGroup
	if err := c.do(ctx, http.MethodPost, orgPath(org)+"/resource-groups", body, &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// GetResourceGroup reads a resource group and its members.
func (c *Client) GetResourceGroup(ctx context.Context, org, id string) (*ResourceGroup, error) {
	var group ResourceGroup
	if err := c.do(ctx, http.MethodGet, resourceGroupPath(org, id), nil, &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// UpdateResourceGroup changes the name and the description of a resource
// group.
func (c *Client) UpdateResourceGroup(ctx context.Context, org, id, name, description string) error {
	return c.do(ctx, http.MethodPatch, resourceGroupPath(org, id), map[string]string{"name": name, "description": description}, nil)
}

// DeleteResourceGroup deletes a resource group.
func (c *Client) DeleteResourceGroup(ctx context.Context, org, id string) error {
	_, err := c.send(ctx, http.MethodDelete, resourceGroupPath(org, id), "", nil)
	return err
}

// AddResourceGroupUser adds a member of the organization to a resource
// group.
func (c *Client) AddResourceGroupUser(ctx context.Context, org, id, username, role string) error {
	return c.do(ctx, http.MethodPost, resourceGroupPath(org, id)+"/users",
		map[string][]map[string]string{"users": {{"user": username, "role": role}}}, nil)
}

// SetResourceGroupUserRole changes the role of a member of a resource
// group.
func (c *Client) SetResourceGroupUserRole(ctx context.Context, org, id, username, role string) error {
	return c.do(ctx, http.MethodPatch, resourceGroupPath(org, id)+"/users/"+url.PathEscape(username),
		map[string]string{"role": role}, nil)
}

// RemoveResourceGroupUser removes a member from a resource group.
func (c *Client) RemoveResourceGroupUser(ctx context.Context, org, id, username string) error {
	_, err := c.send(ctx, http.MethodDelete, resourceGroupPath(org, id)+"/users/"+url.PathEscape(username), "", nil)
	return err
}
