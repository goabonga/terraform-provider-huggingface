// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCollectionDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const (
		name = "data.huggingface_collection.test"
		id   = "000000000000000000000001"
	)
	h.collections[id] = &fakeCollection{
		Namespace: "acme", Title: "Best models", Description: "The best ones", Private: true, Theme: "green",
		Items: []fakeCollectionItem{
			{ObjectID: "00000000000000000000000a", Type: "model", ID: "acme/bert", Note: "the one"},
			{ObjectID: "00000000000000000000000b", Type: "paper", ID: "1706.03762"},
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Read by an older slug: the address has the current one.
				Config: h.providerConfig() + `
data "huggingface_collection" "test" {
  slug = "acme/old-title-` + id + `"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", id),
					resource.TestCheckResourceAttr(name, "namespace", "acme"),
					resource.TestCheckResourceAttr(name, "title", "Best models"),
					resource.TestCheckResourceAttr(name, "description", "The best ones"),
					resource.TestCheckResourceAttr(name, "private", "true"),
					resource.TestCheckResourceAttr(name, "theme", "green"),
					resource.TestCheckResourceAttr(name, "slug", "acme/old-title-"+id),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/collections/acme/best-models-"+id),
					resource.TestCheckResourceAttr(name, "items.#", "2"),
					resource.TestCheckResourceAttr(name, "items.0.id", "00000000000000000000000a"),
					resource.TestCheckResourceAttr(name, "items.0.type", "model"),
					resource.TestCheckResourceAttr(name, "items.0.item_id", "acme/bert"),
					resource.TestCheckResourceAttr(name, "items.0.note", "the one"),
					resource.TestCheckResourceAttr(name, "items.1.type", "paper"),
					resource.TestCheckNoResourceAttr(name, "items.1.note"),
				),
			},
			{
				Config: h.providerConfig() + `
data "huggingface_collection" "test" {
  slug = "acme/nope-00000000000000000000beef"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the collection acme/nope-00000000000000000000beef`),
			},
		},
	})
}

// The data source reads what the resource manages.
func TestAccCollectionDataSource_ofAResource(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_collection.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCollectionsDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_collection" "models" {
  title = "My models"
}

data "huggingface_collection" "test" {
  slug = huggingface_collection.models.slug
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair(name, "id", "huggingface_collection.models", "id"),
				resource.TestCheckResourceAttrPair(name, "url", "huggingface_collection.models", "url"),
				resource.TestCheckResourceAttr(name, "title", "My models"),
				resource.TestCheckNoResourceAttr(name, "description"),
				resource.TestCheckResourceAttr(name, "items.#", "0"),
			),
		}},
	})
}
