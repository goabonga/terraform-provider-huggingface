// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestParseContainerID(t *testing.T) {
	if ref, ok := parseContainerID("alice/data"); !ok || ref.Namespace != "alice" || ref.Name != "data" {
		t.Errorf("alice/data: got %+v %v", ref, ok)
	}
	for _, id := range []string{"", "data", "/data", "alice/", "alice/data/raw"} {
		if _, ok := parseContainerID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckContainer compares a container of the fake Hub with the wanted
// one; nil is no container.
func testAccCheckContainer(h *fakeHub, id string, want *client.Container) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.container(id)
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

func TestAccContainerResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_container.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_container\" \"test\" {\n  " + attributes + "\n}\n"
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	destroyed := func(*terraform.State) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if len(h.containers) != 0 {
			return fmt.Errorf("containers are left on the hub: %+v", h.containers)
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
					resource.TestCheckResourceAttr(name, "url", h.URL+"/containers/alice/data"),
					testAccCheckContainer(h, "alice/data", &client.Container{ID: "alice/data"}),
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
					testAccCheckContainer(h, "alice/data", &client.Container{ID: "alice/data", Private: true, Description: "Raw data"}),
				),
			},
			{
				// Without a description, the one of the container is removed.
				Config:           config("name    = \"data\"\n  private = true"),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "description"),
					testAccCheckContainer(h, "alice/data", &client.Container{ID: "alice/data", Private: true}),
				),
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.containers["alice/data"] = client.Container{ID: "alice/data", Description: "Other"}
				},
				Config: config("name    = \"data\"\n  private = true"),
				Check:  testAccCheckContainer(h, "alice/data", &client.Container{ID: "alice/data", Private: true}),
			},
			{
				// A new name and a new namespace move the container: it keeps
				// its images.
				Config:           config("namespace = \"acme\"\n  name      = \"raw\"\n  private   = true"),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme/raw"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/containers/acme/raw"),
					testAccCheckContainer(h, "acme/raw", &client.Container{ID: "acme/raw", Private: true}),
					testAccCheckContainer(h, "alice/data", nil),
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.containers, "acme/raw")
				},
				Config: config("namespace = \"acme\"\n  name      = \"raw\"\n  private   = true"),
				Check:  testAccCheckContainer(h, "acme/raw", &client.Container{ID: "acme/raw", Private: true}),
			},
		},
	})
}

// A container that exists already is not taken over.
func TestAccContainerResource_conflict(t *testing.T) {
	h := newFakeHub(t)
	h.containers["alice/data"] = client.Container{ID: "alice/data"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      h.providerConfig() + "\nresource \"huggingface_container\" \"test\" {\n  name = \"data\"\n}\n",
			ExpectError: regexp.MustCompile(`Unable to create the container alice/data`),
		}},
	})
}
