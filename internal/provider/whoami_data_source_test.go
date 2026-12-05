// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestWhoamiError(t *testing.T) {
	cases := []struct {
		err     error
		summary string
		detail  string
	}{
		{client.ErrNoToken, "Missing token", "HF_TOKEN"},
		{fmt.Errorf("wrapped: %w", &client.Error{StatusCode: http.StatusUnauthorized, Message: "Invalid username or password."}),
			"Invalid token", "Invalid username or password."},
		{&client.Error{StatusCode: http.StatusBadGateway}, "Unable to read the owner of the token", "hub: Bad Gateway"},
		{errors.New("connection refused"), "Unable to read the owner of the token", "connection refused"},
	}
	for _, c := range cases {
		summary, detail := whoamiError(c.err)
		if summary != c.summary {
			t.Errorf("%v: summary: got %q, want %q", c.err, summary, c.summary)
		}
		if !strings.Contains(detail, c.detail) {
			t.Errorf("%v: detail: got %q, want it to contain %q", c.err, detail, c.detail)
		}
	}
}

// testAccProtoV6ProviderFactories starts the provider in process for the
// CLI that runs the acceptance tests.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	TypeName: providerserver.NewProtocol6WithError(New("test")()),
}

// testAccHub is a Hub that only knows the token hf_alice. The acceptance
// tests need neither the real Hub nor an account.
func testAccHub(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/whoami-v2" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer hf_alice" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Invalid username or password."}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"type": "user", "id": "42", "name": "alice", "fullname": "Alice A.",
			"orgs": [
				{"name": "acme", "fullname": "Acme Inc.", "roleInOrg": "admin"},
				{"name": "labs", "fullname": "Labs", "roleInOrg": "read"}
			],
			"auth": {"type": "access_token", "accessToken": {"displayName": "ci", "role": "write"}}
		}`))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func testAccWhoamiConfig(endpoint, token string) string {
	return fmt.Sprintf(`
provider "huggingface" {
  endpoint = %q
  token    = %q
}

data "huggingface_whoami" "me" {}
`, endpoint, token)
}

func TestAccWhoamiDataSource_basic(t *testing.T) {
	const name = "data.huggingface_whoami.me"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccWhoamiConfig(testAccHub(t), "hf_alice"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "id", "42"),
				resource.TestCheckResourceAttr(name, "name", "alice"),
				resource.TestCheckResourceAttr(name, "fullname", "Alice A."),
				resource.TestCheckResourceAttr(name, "type", "user"),
				resource.TestCheckResourceAttr(name, "orgs.#", "2"),
				resource.TestCheckResourceAttr(name, "orgs.0.name", "acme"),
				resource.TestCheckResourceAttr(name, "orgs.0.fullname", "Acme Inc."),
				resource.TestCheckResourceAttr(name, "orgs.0.role", "admin"),
				resource.TestCheckResourceAttr(name, "orgs.1.name", "labs"),
				resource.TestCheckResourceAttr(name, "token_name", "ci"),
				resource.TestCheckResourceAttr(name, "token_role", "write"),
			),
		}},
	})
}

func TestAccWhoamiDataSource_invalidToken(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      testAccWhoamiConfig(testAccHub(t), "hf_mallory"),
			ExpectError: regexp.MustCompile(`Invalid token`),
		}},
	})
}

func TestAccWhoamiDataSource_missingToken(t *testing.T) {
	t.Setenv("HF_TOKEN", "")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
provider "huggingface" {
  endpoint = %q
}

data "huggingface_whoami" "me" {}
`, testAccHub(t)),
			ExpectError: regexp.MustCompile(`Missing token`),
		}},
	})
}
