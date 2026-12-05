// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
)

// SpaceVariable is a variable or a secret of a Space. The Hub never gives
// the value of a secret back.
type SpaceVariable struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// The settings of a Space that are lists of keys.
const (
	spaceVariables = "variables"
	spaceSecrets   = "secrets"
)

// spacePath is the path of a setting of the Space repoID (namespace/name).
func spacePath(repoID, setting string) string {
	return "/api/spaces/" + repoID + "/" + setting
}

func (c *Client) getSpaceKey(ctx context.Context, repoID, setting, key string) (*SpaceVariable, error) {
	var all map[string]SpaceVariable
	if err := c.do(ctx, http.MethodGet, spacePath(repoID, setting), nil, &all); err != nil {
		return nil, err
	}
	found, ok := all[key]
	if !ok {
		return nil, &Error{StatusCode: http.StatusNotFound, Message: "no " + key + " in the " + setting + " of " + repoID}
	}
	found.Key = key
	return &found, nil
}

func (c *Client) setSpaceKey(ctx context.Context, repoID, setting string, v SpaceVariable) error {
	return c.do(ctx, http.MethodPost, spacePath(repoID, setting), map[string]string{
		"key":         v.Key,
		"value":       v.Value,
		"description": v.Description,
	}, nil)
}

func (c *Client) deleteSpaceKey(ctx context.Context, repoID, setting, key string) error {
	return c.do(ctx, http.MethodDelete, spacePath(repoID, setting), map[string]string{"key": key}, nil)
}

// GetSpaceVariable reads a variable of a Space. A variable that does not
// exist is a not found error, as a Space that does not exist.
func (c *Client) GetSpaceVariable(ctx context.Context, repoID, key string) (*SpaceVariable, error) {
	return c.getSpaceKey(ctx, repoID, spaceVariables, key)
}

// SetSpaceVariable creates or replaces a variable of a Space.
func (c *Client) SetSpaceVariable(ctx context.Context, repoID string, v SpaceVariable) error {
	return c.setSpaceKey(ctx, repoID, spaceVariables, v)
}

// DeleteSpaceVariable deletes a variable of a Space.
func (c *Client) DeleteSpaceVariable(ctx context.Context, repoID, key string) error {
	return c.deleteSpaceKey(ctx, repoID, spaceVariables, key)
}

// GetSpaceSecret reads a secret of a Space, without its value. A secret
// that does not exist is a not found error, as a Space that does not exist.
func (c *Client) GetSpaceSecret(ctx context.Context, repoID, key string) (*SpaceVariable, error) {
	return c.getSpaceKey(ctx, repoID, spaceSecrets, key)
}

// SetSpaceSecret creates or replaces a secret of a Space.
func (c *Client) SetSpaceSecret(ctx context.Context, repoID string, v SpaceVariable) error {
	return c.setSpaceKey(ctx, repoID, spaceSecrets, v)
}

// DeleteSpaceSecret deletes a secret of a Space.
func (c *Client) DeleteSpaceSecret(ctx context.Context, repoID, key string) error {
	return c.deleteSpaceKey(ctx, repoID, spaceSecrets, key)
}
