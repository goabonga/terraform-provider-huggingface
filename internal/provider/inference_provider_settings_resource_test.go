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

// testAccCheckSpendingLimit checks the spending limit of the fake Hub.
func testAccCheckSpendingLimit(h *fakeHub, want int64) resource.TestCheckFunc {
	return func(*terraform.State) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.spendingLimit != want {
			return fmt.Errorf("spending limit: got %d, want %d", h.spendingLimit, want)
		}
		return nil
	}
}

func TestAccInferenceProviderSettingsResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_inference_provider_settings.test"
	config := func(cents string) string {
		return h.providerConfig() + "\nresource \"huggingface_inference_provider_settings\" \"test\" {\n  spending_limit_cents = " + cents + "\n}\n"
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Removing the resource leaves the limit as it is.
		CheckDestroy: testAccCheckSpendingLimit(h, 0),
		Steps: []resource.TestStep{
			{
				Config: config("100"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "inference-provider-settings"),
					resource.TestCheckResourceAttr(name, "spending_limit_cents", "100"),
					testAccCheckSpendingLimit(h, 100),
				),
			},
			{
				Config: config("0"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: testAccCheckSpendingLimit(h, 0),
			},
		},
	})
}

// A token that may not change the settings.
func TestAccInferenceProviderSettingsResource_forbidden(t *testing.T) {
	h := newFakeHub(t)
	h.spendingLimit = -1
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      h.providerConfig() + "\nresource \"huggingface_inference_provider_settings\" \"test\" {\n  spending_limit_cents = 100\n}\n",
			ExpectError: regexp.MustCompile(`Unable to set the spending limit of the inference providers`),
		}},
	})
}

func TestAccInferenceProviderSettingsResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      h.providerConfig() + "\nresource \"huggingface_inference_provider_settings\" \"test\" {\n  spending_limit_cents = 200001\n}\n",
			ExpectError: regexp.MustCompile(`Invalid Attribute Value`),
		}},
	})
}
