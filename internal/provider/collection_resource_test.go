// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func testAccCheckCollectionsDestroyed(h *fakeHub) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if n := h.collectionCount(); n != 0 {
			return fmt.Errorf("%d collections left on the hub", n)
		}
		return nil
	}
}

// testAccCheckCollection compares a collection of the Hub, without what it
// holds, with what is wanted.
func testAccCheckCollection(h *fakeHub, id string, want fakeCollection) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.collection(id)
		if got == nil {
			return fmt.Errorf("the collection %s is not on the hub", id)
		}
		got.Items = nil
		if !reflect.DeepEqual(*got, want) {
			return fmt.Errorf("collection %s: got %+v, want %+v", id, *got, want)
		}
		return nil
	}
}

func TestAccCollectionResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const (
		name = "huggingface_collection.test"
		id   = "000000000000000000000001"
	)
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
				// The namespace defaults to the owner of the token.
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  title = "My models"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", id),
					resource.TestCheckResourceAttr(name, "namespace", "alice"),
					resource.TestCheckResourceAttr(name, "slug", "alice/my-models-"+id),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/collections/alice/my-models-"+id),
					resource.TestCheckResourceAttr(name, "private", "false"),
					resource.TestCheckResourceAttr(name, "theme", "indigo"),
					resource.TestCheckNoResourceAttr(name, "description"),
					testAccCheckCollection(h, id, fakeCollection{Namespace: "alice", Title: "My models", Theme: "indigo"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateId:     "alice/my-models-" + id,
				ImportStateVerify: true,
			},
			{
				// Everything but the title changes in place, and the slug stays.
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  title       = "My models"
  description = "The best ones"
  private     = true
  theme       = "green"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("slug"), knownvalue.StringExact("alice/my-models-"+id)),
					},
				},
				Check: testAccCheckCollection(h, id, fakeCollection{
					Namespace: "alice", Title: "My models", Description: "The best ones", Private: true, Theme: "green",
				}),
			},
			{
				// A new title changes the slug, not the identifier; without a
				// description, the collection has none.
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  title   = "Best models"
  private = true
}
`,
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", id),
					resource.TestCheckResourceAttr(name, "slug", "alice/best-models-"+id),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/collections/alice/best-models-"+id),
					resource.TestCheckResourceAttr(name, "theme", "green"),
					testAccCheckCollection(h, id, fakeCollection{Namespace: "alice", Title: "Best models", Private: true, Theme: "green"}),
				),
			},
			{
				// Renamed outside of the configuration: the state still has the
				// older slug, and the title is put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.collections[id].Title = "Elsewhere"
				},
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  title   = "Best models"
  private = true
}
`,
				ConfigPlanChecks: update,
				Check:            resource.TestCheckResourceAttr(name, "slug", "alice/best-models-"+id),
			},
			{
				// Another namespace is another collection.
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  namespace = "acme"
  title     = "Best models"
  theme     = "pink"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "slug", "acme/best-models-000000000000000000000002"),
					testAccCheckCollection(h, "000000000000000000000002", fakeCollection{Namespace: "acme", Title: "Best models", Theme: "pink"}),
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.collections, "000000000000000000000002")
				},
				Config: h.providerConfig() + `
resource "huggingface_collection" "test" {
  namespace = "acme"
  title     = "Best models"
  theme     = "pink"
}
`,
				Check: resource.TestCheckResourceAttr(name, "id", "000000000000000000000003"),
			},
		},
	})
}

func TestAccCollectionResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"unknown theme": {`title = "My models"
  theme = "red"`, `Invalid Attribute Value Match`},
		"namespace of somebody else": {`title     = "My models"
  namespace = "bob"`, `Unable to create the collection My models of bob`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + "\nresource \"huggingface_collection\" \"test\" {\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
	t.Run("import", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{{
				Config:        h.providerConfig() + "\nresource \"huggingface_collection\" \"test\" {\n  title = \"My models\"\n}\n",
				ResourceName:  "huggingface_collection.test",
				ImportState:   true,
				ImportStateId: "my-models",
				ExpectError:   regexp.MustCompile(`Invalid import identifier`),
			}},
		})
	})
}
