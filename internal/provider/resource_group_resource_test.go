// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestSplitID(t *testing.T) {
	if parts, ok := splitID("acme/1/bob", 3); !ok || parts[0] != "acme" || parts[1] != "1" || parts[2] != "bob" {
		t.Errorf("got %v %v", parts, ok)
	}
	for _, id := range []string{"", "acme", "acme/", "/1", "acme/1/bob"} {
		if _, ok := splitID(id, 2); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckResourceGroups checks the resource groups of the
// organization acme, as name=description.
func testAccCheckResourceGroups(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var got []string
		for _, group := range h.resourceGroups("acme") {
			got = append(got, group.Name+"="+group.Description)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("resource groups: got %v, want %v", got, want)
		}
		return nil
	}
}

func TestAccResourceGroupResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_resource_group.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_resource_group\" \"test\" {\n  organization = \"acme\"\n  " + attributes + "\n}\n"
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckResourceGroups(h),
		Steps: []resource.TestStep{
			{
				Config: config(`name = "research"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^acme/[0-9a-f]{24}$`)),
					resource.TestMatchResourceAttr(name, "group_id", regexp.MustCompile(`^[0-9a-f]{24}$`)),
					resource.TestCheckNoResourceAttr(name, "description"),
					testAccCheckResourceGroups(h, "research="),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           config("name        = \"science\"\n  description = \"Models of the lab\""),
				ConfigPlanChecks: update,
				Check:            testAccCheckResourceGroups(h, "science=Models of the lab"),
			},
			{
				// Without a description, the one of the group is removed.
				Config:           config(`name = "science"`),
				ConfigPlanChecks: update,
				Check:            testAccCheckResourceGroups(h, "science="),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org("acme").Groups = nil
				},
				Config: config(`name = "science"`),
				Check:  testAccCheckResourceGroups(h, "science="),
			},
		},
	})
}
