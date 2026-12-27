// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"strings"
)

// spaceDomainSuffix ends the domain the Hub gives to every Space.
const spaceDomainSuffix = ".hf.space"

// SpaceDomain is a domain a Space is served on.
type SpaceDomain struct {
	Domain string `json:"domain"`
	// Stage is how far the Hub is with the domain, such as PENDING or
	// READY.
	Stage string `json:"stage"`
}

// GetSpaceCustomDomain reads the domain of its owner a Space is served on.
// A Space without one is a not found error, as a Space that does not exist.
func (c *Client) GetSpaceCustomDomain(ctx context.Context, repoID string) (*SpaceDomain, error) {
	var space struct {
		Runtime struct {
			Domains []SpaceDomain `json:"domains"`
		} `json:"runtime"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/spaces/"+repoID, nil, &space); err != nil {
		return nil, err
	}
	for _, domain := range space.Runtime.Domains {
		if !strings.HasSuffix(domain.Domain, spaceDomainSuffix) {
			return &domain, nil
		}
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no custom domain on " + repoID}
}

// SetSpaceCustomDomain serves a Space on a domain of its owner, in place
// of the one it had.
func (c *Client) SetSpaceCustomDomain(ctx context.Context, repoID, domain string) error {
	return c.do(ctx, http.MethodPost, spacePath(repoID, "custom-domain"), map[string]string{"domain": domain}, nil)
}

// DeleteSpaceCustomDomain removes the custom domain of a Space.
func (c *Client) DeleteSpaceCustomDomain(ctx context.Context, repoID string) error {
	return c.do(ctx, http.MethodDelete, spacePath(repoID, "custom-domain"), nil, nil)
}
