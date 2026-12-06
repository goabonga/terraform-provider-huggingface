// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOrganizationMemberDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	h.addOrgMember("bob", "write")
	h.addOrgMember("bobby", "admin")
	const name = "data.huggingface_organization_member.test"
	config := func(username string) string {
		return h.providerConfig() + `
data "huggingface_organization_member" "test" {
  organization = "acme"
  username     = "` + username + `"
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("bob"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme/bob"),
					resource.TestCheckResourceAttr(name, "role", "write"),
					resource.TestCheckResourceAttr(name, "fullname", "Bob"),
					resource.TestCheckResourceAttr(name, "external", "false"),
				),
			},
			{
				// A name that only starts like the one of a member.
				Config:      config("bo"),
				ExpectError: regexp.MustCompile(`Unable to read the member bo of acme`),
			},
		},
	})
}
