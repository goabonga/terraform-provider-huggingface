// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpaceCustomDomainDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_space_custom_domain.test"
	space := h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// A new Space only has its hf.space domain.
				Config: space + `
data "huggingface_space_custom_domain" "test" {
  repo_id = huggingface_repo.space.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckNoResourceAttr(name, "domain"),
					resource.TestCheckNoResourceAttr(name, "status"),
				),
			},
			{
				// The data source reads what the resource manages.
				Config: space + `
resource "huggingface_space_custom_domain" "space" {
  repo_id = huggingface_repo.space.repo_id
  domain  = "demo.example.com"
}

data "huggingface_space_custom_domain" "test" {
  repo_id = huggingface_space_custom_domain.space.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "domain", "demo.example.com"),
					resource.TestCheckResourceAttr(name, "status", "PENDING"),
				),
			},
			{
				Config: space + `
data "huggingface_space_custom_domain" "test" {
  repo_id = "alice/nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the Space alice/nope`),
			},
		},
	})
}
