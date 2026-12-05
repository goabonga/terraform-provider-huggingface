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
)

// testAccCheckOrgMemberRole checks the role of bob in the organization
// acme.
func testAccCheckOrgMemberRole(h *fakeHub, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := h.orgMemberRole("bob"); got != want {
			return fmt.Errorf("role of bob: got %q, want %q", got, want)
		}
		return nil
	}
}

func TestAccOrganizationMemberResource_basic(t *testing.T) {
	h := newFakeHub(t)
	h.addOrgMember("bob", "read")
	h.addOrgMember("bobby", "admin")
	const name = "huggingface_organization_member.test"
	config := func(role string) string {
		return h.providerConfig() + `
resource "huggingface_organization_member" "test" {
  organization = "acme"
  username     = "bob"
  role         = "` + role + `"
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Removing the resource leaves the member with its role.
		CheckDestroy: testAccCheckOrgMemberRole(h, "contributor"),
		Steps: []resource.TestStep{
			{
				Config: config("write"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme/bob"),
					testAccCheckOrgMemberRole(h, "write"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() { h.addOrgMember("bob", "admin") },
				Config:    config("write"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: testAccCheckOrgMemberRole(h, "write"),
			},
			{
				Config: config("contributor"),
				Check:  testAccCheckOrgMemberRole(h, "contributor"),
			},
		},
	})
}

func TestAccOrganizationMemberResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct{ username, role, want string }{
		"not a member":     {"carol", "read", `Unable to change the role of carol in acme`},
		"role of a group":  {"bob", "inherit", `Invalid Attribute Value Match`},
		"not a known role": {"bob", "owner", `Invalid Attribute Value Match`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_organization_member" "test" {
  organization = "acme"
  username     = "` + tc.username + `"
  role         = "` + tc.role + `"
}
`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
