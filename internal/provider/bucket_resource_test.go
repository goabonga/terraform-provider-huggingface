// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestParseBucketID(t *testing.T) {
	if ref, ok := parseBucketID("alice/data"); !ok || ref.Namespace != "alice" || ref.Name != "data" {
		t.Errorf("alice/data: got %+v %v", ref, ok)
	}
	for _, id := range []string{"", "data", "/data", "alice/", "alice/data/raw"} {
		if _, ok := parseBucketID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// No region is no attribute; the regions come back as they went.
func TestCDNRegionsValue(t *testing.T) {
	if got := cdnRegionsValue(nil); got.IsNull() || len(got.Elements()) != 0 {
		t.Errorf("no region: got %s", got)
	}
	if got := cdnRegionsValue([]client.CDNRegion{}); got.IsNull() || len(got.Elements()) != 0 {
		t.Errorf("empty list: got %s", got)
	}
	regions := []client.CDNRegion{{Provider: "aws", Region: "eu"}, {Provider: "gcp", Region: "us"}}
	var diags diag.Diagnostics
	got := cdnRegions(context.Background(), cdnRegionsValue(regions), &diags)
	if diags.HasError() || !reflect.DeepEqual(got, regions) {
		t.Errorf("got %+v %v", got, diags)
	}
	if got := cdnRegions(context.Background(), cdnRegionsValue(nil), &diags); got == nil || len(got) != 0 || diags.HasError() {
		t.Errorf("no region: got %+v %v", got, diags)
	}
	for _, unset := range []types.Set{types.SetNull(cdnRegionType), types.SetUnknown(cdnRegionType)} {
		if got := cdnRegions(context.Background(), unset, &diags); got != nil || diags.HasError() {
			t.Errorf("%s: got %+v %v", unset, got, diags)
		}
	}
}

// testAccCheckBucket compares a bucket of the fake Hub with the wanted
// one; nil is no bucket.
func testAccCheckBucket(h *fakeHub, id string, want *client.Bucket) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.bucket(id)
		switch {
		case want == nil && got != nil:
			return fmt.Errorf("%s is on the hub: %+v", id, got)
		case want != nil && got == nil:
			return errors.New(id + " is not on the hub")
		case want != nil && !reflect.DeepEqual(got, want):
			return fmt.Errorf("%s: got %+v, want %+v", id, got, want)
		}
		return nil
	}
}

func TestAccBucketResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_bucket.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_bucket\" \"test\" {\n  " + attributes + "\n}\n"
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	destroyed := func(*terraform.State) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if len(h.buckets) != 0 {
			return fmt.Errorf("buckets are left on the hub: %+v", h.buckets)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             destroyed,
		Steps: []resource.TestStep{
			{
				// The namespace is the owner of the token.
				Config: config(`name = "data"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/data"),
					resource.TestCheckResourceAttr(name, "namespace", "alice"),
					resource.TestCheckResourceAttr(name, "private", "false"),
					resource.TestCheckNoResourceAttr(name, "description"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/buckets/alice/data"),
					testAccCheckBucket(h, "alice/data", &client.Bucket{ID: "alice/data"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           config("name        = \"data\"\n  private     = true\n  description = \"Raw data\""),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "description", "Raw data"),
					testAccCheckBucket(h, "alice/data", &client.Bucket{ID: "alice/data", Private: true, Description: "Raw data"}),
				),
			},
			{
				// Without a description, the one of the bucket is removed.
				Config:           config("name    = \"data\"\n  private = true"),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "description"),
					testAccCheckBucket(h, "alice/data", &client.Bucket{ID: "alice/data", Private: true}),
				),
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.buckets["alice/data"] = client.Bucket{ID: "alice/data", Description: "Other"}
				},
				Config: config("name    = \"data\"\n  private = true"),
				Check:  testAccCheckBucket(h, "alice/data", &client.Bucket{ID: "alice/data", Private: true}),
			},
			{
				// Another name is another bucket.
				Config:           config("namespace = \"acme\"\n  name      = \"raw\""),
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme/raw"),
					testAccCheckBucket(h, "acme/raw", &client.Bucket{ID: "acme/raw"}),
					testAccCheckBucket(h, "alice/data", nil),
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.buckets, "acme/raw")
				},
				Config: config("namespace = \"acme\"\n  name      = \"raw\""),
				Check:  testAccCheckBucket(h, "acme/raw", &client.Bucket{ID: "acme/raw"}),
			},
		},
	})
}

// A bucket that exists already is not taken over.
func TestAccBucketResource_conflict(t *testing.T) {
	h := newFakeHub(t)
	h.buckets["alice/data"] = client.Bucket{ID: "alice/data"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      h.providerConfig() + "\nresource \"huggingface_bucket\" \"test\" {\n  name = \"data\"\n}\n",
			ExpectError: regexp.MustCompile(`Unable to create the bucket alice/data`),
		}},
	})
}

func TestAccBucketResource_cdnRegions(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_bucket.test"
	config := func(regions string) string {
		return h.providerConfig() + "\nresource \"huggingface_bucket\" \"test\" {\n  name = \"data\"\n" + regions + "}\n"
	}
	awsEU := client.CDNRegion{Provider: "aws", Region: "eu"}
	gcpUS := client.CDNRegion{Provider: "gcp", Region: "us"}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
	}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Created with its regions.
				Config: config(`  cdn_regions = [
    { provider = "aws", region = "eu" },
    { provider = "gcp", region = "us" },
  ]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "cdn_regions.#", "2"),
					testAccCheckBucket(h, "alice/data", &client.Bucket{
						ID: "alice/data", CDNRegions: []client.CDNRegion{awsEU, gcpUS},
					}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The order of the regions does not matter.
				Config: config(`  cdn_regions = [
    { provider = "gcp", region = "us" },
    { provider = "aws", region = "eu" },
  ]
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config:           config("  cdn_regions = [{ provider = \"gcp\", region = \"us\" }]\n"),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "cdn_regions.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(name, "cdn_regions.*", map[string]string{
						"provider": "gcp", "region": "us",
					}),
					testAccCheckBucket(h, "alice/data", &client.Bucket{
						ID: "alice/data", CDNRegions: []client.CDNRegion{gcpUS},
					}),
				),
			},
			{
				// Added outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.buckets["alice/data"] = client.Bucket{ID: "alice/data", CDNRegions: []client.CDNRegion{gcpUS, awsEU}}
				},
				Config: config("  cdn_regions = [{ provider = \"gcp\", region = \"us\" }]\n"),
				Check: testAccCheckBucket(h, "alice/data", &client.Bucket{
					ID: "alice/data", CDNRegions: []client.CDNRegion{gcpUS},
				}),
			},
			{
				// Chosen on the Hub: they stay without the attribute, even when
				// something else changes.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.buckets["alice/data"] = client.Bucket{ID: "alice/data", CDNRegions: []client.CDNRegion{awsEU}}
				},
				Config:           config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check:            resource.TestCheckResourceAttr(name, "cdn_regions.#", "1"),
			},
			{
				Config:           config("  private = true\n"),
				ConfigPlanChecks: update,
				Check: testAccCheckBucket(h, "alice/data", &client.Bucket{
					ID: "alice/data", Private: true, CDNRegions: []client.CDNRegion{awsEU},
				}),
			},
			{
				// An empty set removes them.
				Config:           config("  cdn_regions = []\n"),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "cdn_regions.#", "0"),
					testAccCheckBucket(h, "alice/data", &client.Bucket{ID: "alice/data"}),
				),
			},
		},
	})
}

func TestAccBucketResource_invalidCDNRegions(t *testing.T) {
	h := newFakeHub(t)
	for name, tc := range map[string]struct{ regions, message string }{
		"provider": {`[{ provider = "azure", region = "eu" }]`, `must\s+be\s+one\s+of`},
		"region":   {`[{ provider = "aws", region = "asia" }]`, `must\s+be\s+one\s+of`},
	} {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_bucket" "test" {
  name        = "data"
  cdn_regions = ` + tc.regions + `
}
`,
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.message),
				}},
			})
		})
	}
}
