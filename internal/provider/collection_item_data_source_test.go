// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCollectionItemDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_collection_item.test"
	items := h.providerConfig() + `
resource "huggingface_collection" "models" {
  title = "My models"
}

resource "huggingface_collection_item" "paper" {
  collection = huggingface_collection.models.slug
  type       = "paper"
  item_id    = "1706.03762"
}

resource "huggingface_collection_item" "model" {
  collection = huggingface_collection_item.paper.collection
  type       = "model"
  item_id    = "acme/bert"
  note       = "the one"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCollectionsDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: items + `
data "huggingface_collection_item" "test" {
  collection = huggingface_collection_item.model.collection
  type       = huggingface_collection_item.model.type
  item_id    = huggingface_collection_item.model.item_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_collection_item.model", "id"),
					resource.TestCheckResourceAttr(name, "note", "the one"),
					resource.TestCheckResourceAttr(name, "position", "1"),
				),
			},
			{
				Config: items + `
data "huggingface_collection_item" "test" {
  collection = huggingface_collection_item.paper.collection
  type       = "paper"
  item_id    = "1706.03762"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "note"),
					resource.TestCheckResourceAttr(name, "position", "0"),
				),
			},
			{
				// The dataset of the same name is not in the collection.
				Config: items + `
data "huggingface_collection_item" "test" {
  collection = huggingface_collection_item.model.collection
  type       = "dataset"
  item_id    = "acme/bert"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the dataset acme/bert`),
			},
		},
	})
}
