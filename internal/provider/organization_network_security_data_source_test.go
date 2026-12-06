// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOrganizationNetworkSecurityDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_organization_network_security.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: h.providerConfig() + `
resource "huggingface_organization_network_security" "acme" {
  organization = "acme"
  enforce_auth = true
  ip_ranges    = ["192.0.2.0/24"]
}

data "huggingface_organization_network_security" "test" {
  organization = huggingface_organization_network_security.acme.organization
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme"),
					resource.TestCheckResourceAttr(name, "enforce_auth", "true"),
					resource.TestCheckResourceAttr(name, "enforce_ip_restriction", "false"),
					resource.TestCheckResourceAttr(name, "ip_ranges.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "ip_ranges.*", "192.0.2.0/24"),
				),
			},
			{
				Config: h.providerConfig() + `
data "huggingface_organization_network_security" "test" {
  organization = "other"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the network security settings of other`),
			},
		},
	})
}
