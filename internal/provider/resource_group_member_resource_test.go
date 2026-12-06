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

// testAccResourceGroup is a resource group for the members of the tests.
const testAccResourceGroup = `
resource "huggingface_resource_group" "research" {
  organization = "acme"
  name         = "research"
}
`

// testAccCheckGroupMembers checks the members of the only resource group
// of the organization acme, as name=role.
func testAccCheckGroupMembers(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		groups := h.resourceGroups("acme")
		if len(groups) != 1 {
			return fmt.Errorf("got %d resource groups, want 1", len(groups))
		}
		var got []string
		for _, user := range groups[0].Users {
			got = append(got, user.Name+"="+user.AssignedRole)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("members: got %v, want %v", got, want)
		}
		return nil
	}
}

func TestAccResourceGroupMemberResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_resource_group_member.test"
	config := func(username, role string) string {
		return h.providerConfig() + testAccResourceGroup + `
resource "huggingface_resource_group_member" "test" {
  organization      = huggingface_resource_group.research.organization
  resource_group_id = huggingface_resource_group.research.group_id
  username          = "` + username + `"
  role              = "` + role + `"
}
`
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckResourceGroups(h),
		Steps: []resource.TestStep{
			{
				Config: config("bob", "inherit"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^acme/[0-9a-f]{24}/bob$`)),
					resource.TestCheckResourceAttr(name, "role", "inherit"),
					testAccCheckGroupMembers(h, "bob=inherit"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           config("bob", "write"),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check:            testAccCheckGroupMembers(h, "bob=write"),
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org("acme").Groups[0].Users[0].AssignedRole = "admin"
				},
				Config: config("bob", "write"),
				Check:  testAccCheckGroupMembers(h, "bob=write"),
			},
			{
				// Another user is another membership.
				Config:           config("carol", "read"),
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				Check:            testAccCheckGroupMembers(h, "carol=read"),
			},
			{
				// Removed outside of the configuration: added again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org("acme").Groups[0].Users = nil
				},
				Config: config("carol", "read"),
				Check:  testAccCheckGroupMembers(h, "carol=read"),
			},
			{
				// Without the resource, the user leaves the group.
				Config: h.providerConfig() + testAccResourceGroup,
				Check:  testAccCheckGroupMembers(h),
			},
		},
	})
}

func TestAccResourceGroupMemberResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_resource_group_member" "test" {
  organization      = "acme"
  resource_group_id = "000000000000000000000000"
  username          = "bob"
  role              = "owner"
}
`,
			ExpectError: regexp.MustCompile(`Invalid Attribute Value Match`),
		}},
	})
}
