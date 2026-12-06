// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckAccountTokens checks the tokens of the only service account
// of the organization acme, as name=permissions.
func testAccCheckAccountTokens(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		accounts := h.serviceAccounts()
		if len(accounts) != 1 {
			return fmt.Errorf("got %d service accounts, want 1", len(accounts))
		}
		var got []string
		for _, token := range accounts[0].Tokens {
			permissions := append([]string{}, token.Permissions...)
			sort.Strings(permissions)
			got = append(got, token.DisplayName+"="+strings.Join(permissions, ","))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("tokens: got %v, want %v", got, want)
		}
		return nil
	}
}

func TestAccServiceAccountTokenResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_service_account_token.test"
	const account = `
resource "huggingface_service_account" "ci" {
  organization = "acme"
  name         = "ci"
}
`
	config := func(displayName, permissions string) string {
		return h.providerConfig() + account + `
resource "huggingface_service_account_token" "test" {
  organization       = huggingface_service_account.ci.organization
  service_account_id = huggingface_service_account.ci.account_id
  display_name       = "` + displayName + `"
  permissions        = [` + permissions + `]
}
`
	}
	var secret string
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckServiceAccounts(h),
		Steps: []resource.TestStep{
			{
				Config: config("deploy", `"repo.write"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^acme/[0-9a-f]{24}/[0-9a-f]{24}$`)),
					resource.TestMatchResourceAttr(name, "token", regexp.MustCompile(`^hf_[0-9a-f]{24}$`)),
					testAccCheckAccountTokens(h, "deploy=repo.write"),
					func(s *terraform.State) error {
						secret = s.RootModule().Resources[name].Primary.Attributes["token"]
						return nil
					},
				),
			},
			{
				// The name and the permissions change in place: the secret stays.
				Config: config("release", `"repo.content.read", "repo.write"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccountTokens(h, "release=repo.content.read,repo.write"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[name].Primary.Attributes["token"]; got != secret {
							return fmt.Errorf("the secret changed")
						}
						return nil
					},
				),
			},
			{
				// Deleted outside of the configuration: created again, with
				// another secret.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org(fakeOrgName).Accounts[0].Tokens = nil
				},
				Config: config("release", `"repo.content.read", "repo.write"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccountTokens(h, "release=repo.content.read,repo.write"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[name].Primary.Attributes["token"]; got == secret {
							return fmt.Errorf("the secret did not change")
						}
						return nil
					},
				),
			},
			{
				// Without the resource, the token is deleted.
				Config: h.providerConfig() + account,
				Check:  testAccCheckAccountTokens(h),
			},
		},
	})
}

func TestAccServiceAccountTokenResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	for label, permissions := range map[string]string{"no permission": "", "unknown permission": `"repo.admin"`} {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_service_account_token" "test" {
  organization       = "acme"
  service_account_id = "000000000000000000000000"
  display_name       = "deploy"
  permissions        = [` + permissions + `]
}
`,
					ExpectError: regexp.MustCompile(`Invalid Attribute Value`),
				}},
			})
		})
	}
}
