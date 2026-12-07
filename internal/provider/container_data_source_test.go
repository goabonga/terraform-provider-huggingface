// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccContainerDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_container.test"
	container := h.providerConfig() + `
resource "huggingface_container" "data" {
  name        = "data"
  private     = true
  description = "Raw data"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: container + `
data "huggingface_container" "test" {
  namespace = huggingface_container.data.namespace
  name      = huggingface_container.data.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/data"),
					resource.TestCheckResourceAttr(name, "private", "true"),
					resource.TestCheckResourceAttr(name, "description", "Raw data"),
					resource.TestCheckResourceAttrPair(name, "url", "huggingface_container.data", "url"),
				),
			},
			{
				Config: container + `
data "huggingface_container" "test" {
  namespace = "alice"
  name      = "nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the container alice/nope`),
			},
		},
	})
}
