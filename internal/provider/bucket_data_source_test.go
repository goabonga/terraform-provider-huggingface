// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccBucketDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_bucket.test"
	bucket := h.providerConfig() + `
resource "huggingface_bucket" "data" {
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
				Config: bucket + `
data "huggingface_bucket" "test" {
  namespace = huggingface_bucket.data.namespace
  name      = huggingface_bucket.data.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/data"),
					resource.TestCheckResourceAttr(name, "private", "true"),
					resource.TestCheckResourceAttr(name, "description", "Raw data"),
					resource.TestCheckResourceAttrPair(name, "url", "huggingface_bucket.data", "url"),
				),
			},
			{
				Config: bucket + `
data "huggingface_bucket" "test" {
  namespace = "alice"
  name      = "nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the bucket alice/nope`),
			},
		},
	})
}
