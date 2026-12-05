// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetNetworkSecurity(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"enforceAuth": true, "areCidrRangesApproved": true, "enforceIpRestriction": true,
		"highRateLimits": false, "ipRanges": ["10.0.0.0/8"], "blockedContents": [], "allowedContents": [], "keepReposMetadataVisible": true}`)
	got, err := c.GetNetworkSecurity(context.Background(), "acme")
	if err != nil {
		t.Fatal(err)
	}
	want := &NetworkSecurity{EnforceAuth: true, EnforceIPRestriction: true, IPRanges: []string{"10.0.0.0/8"}, KeepReposMetadataVisible: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodGet, "/api/organizations/acme/settings/network-security", nil)
}

// No range is sent as an empty list, and the answer is not read.
func TestSetNetworkSecurity(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"enforceAuth": "pending"}`)
	if err := c.SetNetworkSecurity(context.Background(), "acme", NetworkSecurity{EnforceAuth: true}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPatch, "/api/organizations/acme/settings/network-security", map[string]any{
		"enforceAuth": true, "enforceIpRestriction": false, "highRateLimits": false, "ipRanges": []string{}, "keepReposMetadataVisible": false,
	})
}
