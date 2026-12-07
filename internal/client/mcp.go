// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"fmt"
	"net/http"
)

// MCPSpaceTool is a Space the MCP server of the Hub offers as a tool to
// the agents of a user.
type MCPSpaceTool struct {
	// ID is the identifier of the object of the Space, not its name.
	ID string `json:"_id"`
	// Name is namespace/name.
	Name string `json:"name"`
}

// MCPSettings is what a user chose for the MCP server of the Hub.
type MCPSettings struct {
	SpaceTools []MCPSpaceTool `json:"spaceTools"`
}

// GetMCPSettings reads the MCP settings of the owner of the token.
func (c *Client) GetMCPSettings(ctx context.Context) (*MCPSettings, error) {
	var settings MCPSettings
	if err := c.do(ctx, http.MethodGet, "/api/settings/mcp", nil, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

// SetMCPSpaceTools replaces the Spaces the MCP server offers as tools, by
// the identifiers of their objects. An empty list offers none.
func (c *Client) SetMCPSpaceTools(ctx context.Context, ids []string) error {
	tools := make([]map[string]string, 0, len(ids))
	for _, id := range ids {
		tools = append(tools, map[string]string{"_id": id})
	}
	return c.do(ctx, http.MethodPut, "/api/settings/mcp", map[string]any{"spaceTools": tools}, nil)
}

// GetRepoObjectID returns the identifier of the object of a repository,
// which the routes that do not take its name want.
func (c *Client) GetRepoObjectID(ctx context.Context, ref RepoRef) (string, error) {
	var repo struct {
		ObjectID string `json:"_id"`
	}
	if err := c.do(ctx, http.MethodGet, ref.apiPath(), nil, &repo); err != nil {
		return "", err
	}
	if repo.ObjectID == "" {
		return "", fmt.Errorf("hub: GET %s: no object id in the response", ref.apiPath())
	}
	return repo.ObjectID, nil
}
