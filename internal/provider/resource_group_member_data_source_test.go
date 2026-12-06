// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResourceGroupMemberDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_resource_group_member.test"
	member := h.providerConfig() + testAccResourceGroup + `
resource "huggingface_resource_group_member" "bob" {
  organization      = huggingface_resource_group.research.organization
  resource_group_id = huggingface_resource_group.research.group_id
  username          = "bob"
  role              = "contributor"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckResourceGroups(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: member + `
data "huggingface_resource_group_member" "test" {
  organization      = huggingface_resource_group_member.bob.organization
  resource_group_id = huggingface_resource_group_member.bob.resource_group_id
  username          = huggingface_resource_group_member.bob.username
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_resource_group_member.bob", "id"),
					resource.TestCheckResourceAttr(name, "role", "contributor"),
				),
			},
			{
				Config: member + `
data "huggingface_resource_group_member" "test" {
  organization      = huggingface_resource_group_member.bob.organization
  resource_group_id = huggingface_resource_group_member.bob.resource_group_id
  username          = "carol"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read carol in the resource group acme/`),
			},
		},
	})
}
