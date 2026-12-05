// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoFileDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo_file.test"
	file := h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_file" "config" {
  repo_id = huggingface_repo.model.repo_id
  path    = "config.json"
  content = jsonencode({ hidden_size = 768 })
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: file + `
data "huggingface_repo_file" "test" {
  repo_id = huggingface_repo_file.config.repo_id
  path    = huggingface_repo_file.config.path
}

output "hidden_size" {
  value = jsondecode(data.huggingface_repo_file.test.content).hidden_size
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/main:config.json"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "revision", "main"),
					resource.TestCheckResourceAttr(name, "content", `{"hidden_size":768}`),
					resource.TestCheckResourceAttr(name, "size", "19"),
					resource.TestCheckResourceAttrPair(name, "blob_id", "huggingface_repo_file.config", "blob_id"),
					resource.TestCheckOutput("hidden_size", "768"),
				),
			},
			{
				Config: file + `
data "huggingface_repo_file" "test" {
  repo_id = huggingface_repo_file.config.repo_id
  path    = "nope.json"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read nope.json at main in the model alice/bert`),
			},
		},
	})
}
