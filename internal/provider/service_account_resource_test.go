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

// testAccCheckServiceAccounts checks the service accounts of the
// organization acme, as name=description.
func testAccCheckServiceAccounts(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var got []string
		for _, account := range h.serviceAccounts() {
			got = append(got, account.Name+"="+account.Description)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("service accounts: got %v, want %v", got, want)
		}
		return nil
	}
}

func TestAccServiceAccountResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_service_account.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_service_account\" \"test\" {\n  organization = \"acme\"\n  " + attributes + "\n}\n"
	}
	var first string
	remember := func(s *terraform.State) error {
		first = s.RootModule().Resources[name].Primary.Attributes["account_id"]
		return nil
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckServiceAccounts(h),
		Steps: []resource.TestStep{
			{
				Config: config(`name = "ci"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^acme/[0-9a-f]{24}$`)),
					resource.TestCheckResourceAttr(name, "username", "acme-ci"),
					resource.TestCheckNoResourceAttr(name, "description"),
					testAccCheckServiceAccounts(h, "ci="),
					remember,
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The Hub cannot change a service account: it is replaced.
				Config: config("name        = \"ci\"\n  description = \"Pipelines\""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckServiceAccounts(h, "ci=Pipelines"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[name].Primary.Attributes["account_id"]; got == first {
							return fmt.Errorf("the account was not replaced: still %s", got)
						}
						return nil
					},
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.org(fakeOrgName).Accounts = nil
				},
				Config: config("name        = \"ci\"\n  description = \"Pipelines\""),
				Check:  testAccCheckServiceAccounts(h, "ci=Pipelines"),
			},
		},
	})
}
