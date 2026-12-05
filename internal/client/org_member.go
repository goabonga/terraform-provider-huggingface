// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// OrgMember is a member of an organization.
type OrgMember struct {
	User     string `json:"user"`
	Fullname string `json:"fullname"`
	Role     string `json:"role"`
	// External tells an external collaborator, who does not sign in with
	// the SSO of the organization.
	External bool `json:"isExternalCollaborator"`
}

// GetOrgMember reads a member of an organization: someone who is not a
// member is a not-found error. The member is searched by name in the list
// of the organization, external collaborators included.
func (c *Client) GetOrgMember(ctx context.Context, org, username string) (*OrgMember, error) {
	query := url.Values{"search": {username}, "limit": {"100"}, "includeExternal": {"true"}}
	var members []OrgMember
	if err := c.do(ctx, http.MethodGet, orgPath(org)+"/members?"+query.Encode(), nil, &members); err != nil {
		return nil, err
	}
	for _, member := range members {
		if member.User == username {
			return &member, nil
		}
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: username + " is not a member of " + org}
}

// SetOrgMemberRole changes the role of a member of an organization.
func (c *Client) SetOrgMemberRole(ctx context.Context, org, username, role string) error {
	_, err := c.send(ctx, http.MethodPut, orgPath(org)+"/members/"+url.PathEscape(username)+"/role",
		"application/json", []byte(`{"role":"`+role+`"}`))
	return err
}
