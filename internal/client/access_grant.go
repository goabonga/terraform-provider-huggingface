// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// accessGrantsPage is how many grants the Hub lists at most.
const accessGrantsPage = 1000

// ErrTooManyAccessGrants is returned when a repository has more grants
// than the Hub lists, and the user looked for is not among those it lists.
var ErrTooManyAccessGrants = errors.New("the repository has more access grants than the Hub lists")

// GrantRepoAccess gives a user the access to a gated repository, without a
// request of theirs.
func (c *Client) GrantRepoAccess(ctx context.Context, ref RepoRef, user string) error {
	return c.do(ctx, http.MethodPost, ref.apiPath()+"/user-access-request/grant", map[string]string{"user": user}, nil)
}

// HasRepoAccess reports whether a user was given the access to a gated
// repository.
func (c *Client) HasRepoAccess(ctx context.Context, ref RepoRef, user string) (bool, error) {
	var accepted []struct {
		User struct {
			Name string `json:"user"`
		} `json:"user"`
	}
	if err := c.do(ctx, http.MethodGet, ref.apiPath()+"/user-access-request/accepted", nil, &accepted); err != nil {
		return false, err
	}
	for _, request := range accepted {
		if strings.EqualFold(request.User.Name, user) {
			return true, nil
		}
	}
	if len(accepted) >= accessGrantsPage {
		return false, ErrTooManyAccessGrants
	}
	return false, nil
}

// RevokeRepoAccess takes the access to a gated repository back from a
// user, who may ask for it again. The Hub answers not found for a user
// without access.
func (c *Client) RevokeRepoAccess(ctx context.Context, ref RepoRef, user string) error {
	return c.do(ctx, http.MethodPost, ref.apiPath()+"/user-access-request/handle",
		map[string]string{"user": user, "status": "reset"}, nil)
}
