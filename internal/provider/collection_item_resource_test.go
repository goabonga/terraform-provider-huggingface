// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestParseCollectionItemID(t *testing.T) {
	const slug = "alice/my-models-6b1407bd1caa2fabe345c93c"
	valid := map[string][3]string{
		slug + "/model/alice/bert":   {slug, "model", "alice/bert"},
		slug + "/paper/1706.03762":   {slug, "paper", "1706.03762"},
		slug + "/collection/" + slug: {slug, "collection", slug},
	}
	for id, want := range valid {
		gotSlug, gotType, gotItem, ok := parseCollectionItemID(id)
		if !ok || [3]string{gotSlug, gotType, gotItem} != want {
			t.Errorf("%q: got %q %q %q %v", id, gotSlug, gotType, gotItem, ok)
		}
	}
	for _, id := range []string{"", slug, slug + "/model", slug + "/model/", slug + "/repo/alice/bert", "alice/my-models/model/alice/bert"} {
		if _, _, _, ok := parseCollectionItemID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckCollectionItems compares what a collection of the Hub holds,
// without the identifiers of the items, with what is wanted.
func testAccCheckCollectionItems(h *fakeHub, id string, want ...fakeCollectionItem) resource.TestCheckFunc {
	return func(*terraform.State) error {
		collection := h.collection(id)
		if collection == nil {
			return fmt.Errorf("the collection %s is not on the hub", id)
		}
		got := []fakeCollectionItem{}
		for _, item := range collection.Items {
			item.ObjectID = ""
			got = append(got, item)
		}
		if len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
			return fmt.Errorf("items of %s: got %+v, want %+v", id, got, want)
		}
		return nil
	}
}

const testAccCollectionItemCollections = `
resource "huggingface_collection" "first" {
  title = "First"
}

# Created one after the other: their identifiers are known.
resource "huggingface_collection" "second" {
  title      = "Second"
  depends_on = [huggingface_collection.first]
}
`

func TestAccCollectionItemResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const (
		name   = "huggingface_collection_item.test"
		first  = "000000000000000000000001"
		second = "000000000000000000000002"
	)
	config := func(collections, item string) string {
		// The item comes after both collections: its identifier is known.
		return h.providerConfig() + collections + "\nresource \"huggingface_collection_item\" \"test\" {\n  " + item +
			"\n  depends_on = [huggingface_collection.second]\n}\n"
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCollectionsDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: config(testAccCollectionItemCollections, `collection = huggingface_collection.first.slug
  type       = "model"
  item_id    = "acme/bert"
  note       = "the one"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "000000000000000000000003"),
					resource.TestCheckResourceAttr(name, "collection", "alice/first-"+first),
					testAccCheckCollectionItems(h, first, fakeCollectionItem{Type: "model", ID: "acme/bert", Note: "the one"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateId:     "alice/first-" + first + "/model/acme/bert",
				ImportStateVerify: true,
			},
			{
				// Without a note, in place.
				Config: config(testAccCollectionItemCollections, `collection = huggingface_collection.first.slug
  type       = "model"
  item_id    = "acme/bert"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "note"),
					resource.TestCheckResourceAttr(name, "id", "000000000000000000000003"),
					testAccCheckCollectionItems(h, first, fakeCollectionItem{Type: "model", ID: "acme/bert"}),
				),
			},
			{
				// The collection is renamed: its slug changes, the item stays.
				Config: config(`
resource "huggingface_collection" "first" {
  title = "Renamed"
}

resource "huggingface_collection" "second" {
  title      = "Second"
  depends_on = [huggingface_collection.first]
}
`, `collection = huggingface_collection.first.slug
  type       = "model"
  item_id    = "acme/bert"
  note       = "still here"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "000000000000000000000003"),
					resource.TestCheckResourceAttr(name, "collection", "alice/renamed-"+first),
					testAccCheckCollectionItems(h, first, fakeCollectionItem{Type: "model", ID: "acme/bert", Note: "still here"}),
				),
			},
			{
				// Another collection: the item moves, in place.
				Config: config(testAccCollectionItemCollections, `collection = huggingface_collection.second.slug
  type       = "model"
  item_id    = "acme/bert"
  note       = "still here"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "000000000000000000000004"),
					testAccCheckCollectionItems(h, first),
					testAccCheckCollectionItems(h, second, fakeCollectionItem{Type: "model", ID: "acme/bert", Note: "still here"}),
				),
			},
			{
				// Something else is another item.
				Config: config(testAccCollectionItemCollections, `collection = huggingface_collection.second.slug
  type       = "dataset"
  item_id    = "acme/bert"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: testAccCheckCollectionItems(h, second, fakeCollectionItem{Type: "dataset", ID: "acme/bert"}),
			},
			{
				// Removed outside of the configuration: added again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.collections[second].Items = nil
				},
				Config: config(testAccCollectionItemCollections, `collection = huggingface_collection.second.slug
  type       = "dataset"
  item_id    = "acme/bert"`),
				Check: testAccCheckCollectionItems(h, second, fakeCollectionItem{Type: "dataset", ID: "acme/bert"}),
			},
			{
				// Without the resource, the collection is empty.
				Config: h.providerConfig() + testAccCollectionItemCollections,
				Check:  testAccCheckCollectionItems(h, second),
			},
		},
	})
}

func TestAccCollectionItemResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		item string
		want string
	}{
		"not a slug": {`collection = "alice/first"
  type       = "model"
  item_id    = "acme/bert"`, `Invalid Attribute Value Match`},
		"unknown kind": {`collection = huggingface_collection.first.slug
  type       = "repo"
  item_id    = "acme/bert"`, `Invalid Attribute Value Match`},
		"nothing to add": {`collection = huggingface_collection.first.slug
  type       = "model"
  item_id    = "nobody/nothing"`, `Unable to add the model nobody/nothing`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + testAccCollectionItemCollections +
						"\nresource \"huggingface_collection_item\" \"test\" {\n  " + tc.item + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

// The same thing twice in a collection: the Hub refuses the second one.
func TestAccCollectionItemResource_twice(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + testAccCollectionItemCollections + `
resource "huggingface_collection_item" "one" {
  collection = huggingface_collection.first.slug
  type       = "model"
  item_id    = "acme/bert"
}

resource "huggingface_collection_item" "two" {
  collection = huggingface_collection_item.one.collection
  type       = "model"
  item_id    = "acme/bert"
}
`,
			ExpectError: regexp.MustCompile(`Unable to add the model acme/bert`),
		}},
	})
}
