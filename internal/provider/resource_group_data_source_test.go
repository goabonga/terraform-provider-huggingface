// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResourceGroupDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_resource_group.test"
	group := h.providerConfig() + `
resource "huggingface_resource_group" "research" {
  organization = "acme"
  name         = "research"
  description  = "Models of the lab"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckResourceGroups(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: group + `
data "huggingface_resource_group" "test" {
  organization = huggingface_resource_group.research.organization
  group_id     = huggingface_resource_group.research.group_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_resource_group.research", "id"),
					resource.TestCheckResourceAttr(name, "name", "research"),
					resource.TestCheckResourceAttr(name, "description", "Models of the lab"),
				),
			},
			{
				Config: group + `
data "huggingface_resource_group" "test" {
  organization = "acme"
  group_id     = "000000000000000000000000"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the resource group acme/000000000000000000000000`),
			},
		},
	})
}
