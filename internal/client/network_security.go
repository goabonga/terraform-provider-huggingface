// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
)

// NetworkSecurity is the network security settings of an organization.
type NetworkSecurity struct {
	// EnforceAuth refuses the requests to the repositories of the
	// organization that are not authenticated.
	EnforceAuth bool `json:"enforceAuth"`
	// EnforceIPRestriction only lets the addresses of IPRanges in.
	EnforceIPRestriction bool `json:"enforceIpRestriction"`
	HighRateLimits       bool `json:"highRateLimits"`
	// IPRanges are CIDR ranges, IPv4 or IPv6.
	IPRanges                 []string `json:"ipRanges"`
	KeepReposMetadataVisible bool     `json:"keepReposMetadataVisible"`
}

func networkSecurityPath(org string) string {
	return orgPath(org) + "/settings/network-security"
}

// GetNetworkSecurity reads the network security settings of an
// organization.
func (c *Client) GetNetworkSecurity(ctx context.Context, org string) (*NetworkSecurity, error) {
	var settings NetworkSecurity
	if err := c.do(ctx, http.MethodGet, networkSecurityPath(org), nil, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

// SetNetworkSecurity writes the network security settings of an
// organization.
func (c *Client) SetNetworkSecurity(ctx context.Context, org string, settings NetworkSecurity) error {
	if settings.IPRanges == nil {
		settings.IPRanges = []string{}
	}
	// The answer is not read: its enforceAuth may be the text "pending".
	return c.do(ctx, http.MethodPatch, networkSecurityPath(org), settings, nil)
}
