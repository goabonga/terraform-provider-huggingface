// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccMCPSpaces are two Spaces for the MCP settings of the tests.
const testAccMCPSpaces = `
resource "huggingface_repo" "search" {
  type = "space"
  name = "search"
  sdk  = "gradio"
}

resource "huggingface_repo" "draw" {
  type = "space"
  name = "draw"
  sdk  = "gradio"
}
`

// testAccCheckMCPSpaces checks the Spaces of the MCP settings of the fake
// Hub, in any order.
func testAccCheckMCPSpaces(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.mcpSpaces()
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			return fmt.Errorf("spaces of the MCP settings: got %v, want %v", got, want)
		}
		return nil
	}
}

func TestAccMCPSettingsResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_mcp_settings.test"
	config := func(spaces string) string {
		return h.providerConfig() + testAccMCPSpaces + `
resource "huggingface_mcp_settings" "test" {
  spaces = [` + spaces + `]
}
`
	}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
	}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckReposDestroyed(h),
			testAccCheckMCPSpaces(h),
		),
		Steps: []resource.TestStep{
			{
				Config: config(`huggingface_repo.search.repo_id`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "mcp"),
					resource.TestCheckResourceAttr(name, "spaces.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "spaces.*", "alice/search"),
					testAccCheckMCPSpaces(h, "alice/search"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateId:     "mcp",
				ImportStateVerify: true,
			},
			{
				Config:           config(`huggingface_repo.search.repo_id, huggingface_repo.draw.repo_id`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "spaces.#", "2"),
					testAccCheckMCPSpaces(h, "alice/search", "alice/draw"),
				),
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.mcpTools = h.mcpTools[:1]
				},
				Config:           config(`huggingface_repo.search.repo_id, huggingface_repo.draw.repo_id`),
				ConfigPlanChecks: update,
				Check:            testAccCheckMCPSpaces(h, "alice/search", "alice/draw"),
			},
			{
				// No Space is a setting too.
				Config:           config(``),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "spaces.#", "0"),
					testAccCheckMCPSpaces(h),
				),
			},
		},
	})
}

func TestAccMCPSettingsResource_unknownSpace(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_mcp_settings" "test" {
  spaces = ["alice/nope"]
}
`,
			ExpectError: regexp.MustCompile(`Unable to read the Space alice/nope`),
		}},
	})
}

func TestAccMCPSettingsResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_mcp_settings" "test" {
  spaces = ["search"]
}
`,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`must be namespace/name`),
		}},
	})
}
