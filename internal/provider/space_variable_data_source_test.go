// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpaceVariableDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_space_variable.test"
	space := h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}

resource "huggingface_space_variable" "model" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "MODEL_ID"
  value       = "bert"
  description = "served model"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: space + `
data "huggingface_space_variable" "test" {
  repo_id = huggingface_space_variable.model.repo_id
  key     = huggingface_space_variable.model.key
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo/MODEL_ID"),
					resource.TestCheckResourceAttr(name, "value", "bert"),
					resource.TestCheckResourceAttr(name, "description", "served model"),
				),
			},
			{
				Config: space + `
data "huggingface_space_variable" "test" {
  repo_id = huggingface_space_variable.model.repo_id
  key     = "MISSING"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the variable MISSING of the Space alice/demo`),
			},
		},
	})
}
