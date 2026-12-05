// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// The ways a claim of an OIDC token is matched.
const (
	ClaimEquals = "eq"
	ClaimPrefix = "prefix"
)

// ClaimKinds lists the ways a claim is matched.
var ClaimKinds = []string{ClaimEquals, ClaimPrefix}

// The permissions a trusted publisher gives on a repository.
const (
	PermissionRepoRead  = "repo.content.read"
	PermissionRepoWrite = "repo.content.write"
)

// RepoPermissions lists the permissions a trusted publisher can give.
var RepoPermissions = []string{PermissionRepoRead, PermissionRepoWrite}

// Claim is what a claim of an OIDC token must be: equal to Value, or
// starting with it.
type Claim struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// TrustedPublisher lets the OIDC tokens of an issuer that match its claims
// be exchanged for a short-lived token of a repository.
type TrustedPublisher struct {
	ID        string           `json:"_id,omitempty"`
	IssuerURL string           `json:"issuerUrl"`
	Claims    map[string]Claim `json:"claims"`
	// Permissions is empty in the answers of the Hub for the default one,
	// PermissionRepoWrite.
	Permissions []string `json:"permissions,omitempty"`
}

func trustedPublishersPath(ref RepoRef) string {
	return ref.apiPath() + "/settings/trusted-publishers"
}

// withDefaults gives a publisher the permission the Hub leaves out.
func (p TrustedPublisher) withDefaults() TrustedPublisher {
	if len(p.Permissions) == 0 {
		p.Permissions = []string{PermissionRepoWrite}
	}
	return p
}

// CreateTrustedPublisher adds a trusted publisher to a repository. The Hub
// accepts the same one twice.
func (c *Client) CreateTrustedPublisher(ctx context.Context, ref RepoRef, publisher TrustedPublisher) (*TrustedPublisher, error) {
	publisher.ID = ""
	var created TrustedPublisher
	if err := c.do(ctx, http.MethodPost, trustedPublishersPath(ref), publisher, &created); err != nil {
		return nil, err
	}
	created = created.withDefaults()
	return &created, nil
}

// GetTrustedPublisher reads a trusted publisher of a repository: a missing
// one is a not-found error, like a missing repository.
func (c *Client) GetTrustedPublisher(ctx context.Context, ref RepoRef, id string) (*TrustedPublisher, error) {
	var publishers []TrustedPublisher
	if err := c.do(ctx, http.MethodGet, trustedPublishersPath(ref), nil, &publishers); err != nil {
		return nil, err
	}
	for _, publisher := range publishers {
		if publisher.ID == id {
			publisher = publisher.withDefaults()
			return &publisher, nil
		}
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no trusted publisher " + id + " in " + ref.ID()}
}

// DeleteTrustedPublisher removes a trusted publisher from a repository.
func (c *Client) DeleteTrustedPublisher(ctx context.Context, ref RepoRef, id string) error {
	_, err := c.send(ctx, http.MethodDelete, trustedPublishersPath(ref)+"/"+url.PathEscape(id), "", nil)
	return err
}
