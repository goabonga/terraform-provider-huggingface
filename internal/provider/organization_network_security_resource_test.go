// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// testAccCheckNetworkSecurity compares the network security settings of
// the organization acme with the wanted ones.
func testAccCheckNetworkSecurity(h *fakeHub, want client.NetworkSecurity) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.networkSecurity()
		sort.Strings(got.IPRanges)
		if len(got.IPRanges) == 0 {
			got.IPRanges = nil
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("network security: got %+v, want %+v", got, want)
		}
		return nil
	}
}

func TestAccOrganizationNetworkSecurityResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_organization_network_security.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_organization_network_security\" \"test\" {\n  organization = \"acme\"\n  " + attributes + "\n}\n"
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
	}
	const restricted = `enforce_auth           = true
  enforce_ip_restriction = true
  ip_ranges              = ["192.0.2.0/24", "2001:db8::/32"]`
	want := client.NetworkSecurity{EnforceAuth: true, EnforceIPRestriction: true, IPRanges: []string{"192.0.2.0/24", "2001:db8::/32"}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Removing the resource turns every setting off.
		CheckDestroy: testAccCheckNetworkSecurity(h, client.NetworkSecurity{}),
		Steps: []resource.TestStep{
			{
				Config: config(restricted),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme"),
					resource.TestCheckResourceAttr(name, "high_rate_limits", "false"),
					resource.TestCheckResourceAttr(name, "keep_repos_metadata_visible", "false"),
					resource.TestCheckResourceAttr(name, "ip_ranges.#", "2"),
					testAccCheckNetworkSecurity(h, want),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org(fakeOrgName).Security = client.NetworkSecurity{EnforceAuth: true, HighRateLimits: true}
				},
				Config:           config(restricted),
				ConfigPlanChecks: update,
				Check:            testAccCheckNetworkSecurity(h, want),
			},
			{
				// What the configuration leaves out is turned off.
				Config:           config(`keep_repos_metadata_visible = true`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "enforce_auth", "false"),
					resource.TestCheckResourceAttr(name, "ip_ranges.#", "0"),
					testAccCheckNetworkSecurity(h, client.NetworkSecurity{KeepReposMetadataVisible: true}),
				),
			},
		},
	})
}

func TestAccOrganizationNetworkSecurityResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct{ org, attributes, want string }{
		"not a range":      {"acme", `ip_ranges = ["192.0.2.1"]`, `Invalid Attribute Value`},
		"without the plan": {"other", `enforce_auth = true`, `Unable to write the network security settings of other`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + "\nresource \"huggingface_organization_network_security\" \"test\" {\n  organization = \"" + tc.org + "\"\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
