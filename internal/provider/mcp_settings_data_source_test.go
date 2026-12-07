// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMCPSettingsDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_mcp_settings.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: h.providerConfig() + testAccMCPSpaces + `
resource "huggingface_mcp_settings" "tools" {
  spaces = [huggingface_repo.search.repo_id, huggingface_repo.draw.repo_id]
}

data "huggingface_mcp_settings" "test" {
  depends_on = [huggingface_mcp_settings.tools]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "mcp"),
					resource.TestCheckResourceAttr(name, "spaces.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "spaces.*", "alice/search"),
					resource.TestCheckTypeSetElemAttr(name, "spaces.*", "alice/draw"),
				),
			},
		},
	})
}
