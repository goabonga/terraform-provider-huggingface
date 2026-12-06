// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
)

func TestGetOrgMember(t *testing.T) {
	var query string
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/organizations/acme/members" {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`[
			{"user": "bobby", "fullname": "Bobby", "type": "user", "_id": "1", "role": "admin"},
			{"user": "bob", "fullname": "Bob B.", "type": "user", "_id": "2", "role": "write", "isExternalCollaborator": true}
		]`))
	})
	member, err := c.GetOrgMember(context.Background(), "acme", "bob")
	if err != nil {
		t.Fatal(err)
	}
	if *member != (OrgMember{User: "bob", Fullname: "Bob B.", Role: RoleWrite, External: true}) {
		t.Errorf("got %+v", member)
	}
	if query != "includeExternal=true&limit=100&search=bob" {
		t.Errorf("query: got %q", query)
	}
	// A name that only starts like the one of a member.
	if _, err := c.GetOrgMember(context.Background(), "acme", "bo"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

func TestSetOrgMemberRole(t *testing.T) {
	c, calls := record(t, http.StatusOK, ``)
	if err := c.SetOrgMemberRole(context.Background(), "acme", "bob", RoleRead); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/organizations/acme/members/bob/role", map[string]any{"role": "read"})
}
