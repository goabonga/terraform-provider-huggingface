// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

const testAccGitHubIssuer = "https://token.actions.githubusercontent.com"

// testAccCheckPublishers checks the number of trusted publishers of the
// model alice/bert and, when there is one, its permission.
func testAccCheckPublishers(h *fakeHub, count int, permission string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.trustedPublishers()
		if len(got) != count {
			return fmt.Errorf("got %d trusted publishers, want %d: %+v", len(got), count, got)
		}
		if count == 1 && (len(got[0].Permissions) != 1 || got[0].Permissions[0] != permission) {
			return fmt.Errorf("permissions: got %v, want %s", got[0].Permissions, permission)
		}
		return nil
	}
}

func TestAccRepoTrustedPublisherResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_trusted_publisher.test"
	config := func(attributes string) string {
		return h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_trusted_publisher" "test" {
  repo_id    = huggingface_repo.model.repo_id
  issuer_url = "` + testAccGitHubIssuer + `"
  ` + attributes + `
}
`
	}
	replace := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: config(`claims = {
    repository = { value = "acme/app" }
    ref        = { kind = "prefix", value = "refs/tags/v" }
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^model/alice/bert/[0-9a-f]{24}$`)),
					resource.TestMatchResourceAttr(name, "publisher_id", regexp.MustCompile(`^[0-9a-f]{24}$`)),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "claims.%", "2"),
					resource.TestCheckResourceAttr(name, "claims.repository.kind", "eq"),
					resource.TestCheckResourceAttr(name, "claims.repository.value", "acme/app"),
					resource.TestCheckResourceAttr(name, "claims.ref.kind", "prefix"),
					resource.TestCheckResourceAttr(name, "permissions.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "permissions.*", client.PermissionRepoWrite),
					testAccCheckPublishers(h, 1, client.PermissionRepoWrite),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The Hub cannot change a publisher: it is replaced.
				Config: config(`claims = {
    repository = { value = "acme/app" }
  }
  permissions = ["repo.content.read"]`),
				ConfigPlanChecks: replace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "claims.%", "1"),
					resource.TestCheckTypeSetElemAttr(name, "permissions.*", client.PermissionRepoRead),
					testAccCheckPublishers(h, 1, client.PermissionRepoRead),
				),
			},
			{
				// Removed outside of the configuration: added again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.publishers, fakeRefsRepo)
				},
				Config: config(`claims = {
    repository = { value = "acme/app" }
  }
  permissions = ["repo.content.read"]`),
				Check: testAccCheckPublishers(h, 1, client.PermissionRepoRead),
			},
			{
				// Without the resource, the publisher is removed.
				Config: h.providerConfig() + testAccRefModel,
				Check:  testAccCheckPublishers(h, 0, ""),
			},
		},
	})
}

func TestAccRepoTrustedPublisherResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"no claim":           {`claims = {}`, `Invalid Attribute Value`},
		"unknown kind":       {`claims = { repository = { kind = "regex", value = "x" } }`, `Invalid Attribute Value Match`},
		"empty value":        {`claims = { repository = { value = "" } }`, `Invalid Attribute Value Length`},
		"unknown permission": {"claims = { repository = { value = \"x\" } }\n  permissions = [\"repo.write\"]", `Invalid Attribute Value Match`},
		"no permission":      {"claims = { repository = { value = \"x\" } }\n  permissions = []", `Invalid Attribute Value`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_repo_trusted_publisher" "test" {
  repo_id    = "alice/bert"
  issuer_url = "` + testAccGitHubIssuer + `"
  ` + tc.attributes + `
}
`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
