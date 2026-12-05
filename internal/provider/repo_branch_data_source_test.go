// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoBranchDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo_branch.test"
	branch := h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_branch" "dev" {
  repo_id = huggingface_repo.model.repo_id
  name    = "dev"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages, and the
				// default branch nothing manages.
				Config: branch + `
data "huggingface_repo_branch" "test" {
  repo_id = huggingface_repo_branch.dev.repo_id
  name    = huggingface_repo_branch.dev.name
}

data "huggingface_repo_branch" "main" {
  repo_id = huggingface_repo.model.repo_id
  name    = "main"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/dev"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttrPair(name, "target_commit", "huggingface_repo_branch.dev", "target_commit"),
					resource.TestCheckResourceAttrPair(name, "target_commit", "data.huggingface_repo_branch.main", "target_commit"),
				),
			},
			{
				Config: branch + `
data "huggingface_repo_branch" "test" {
  repo_id = huggingface_repo_branch.dev.repo_id
  name    = "nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the branch nope of the model alice/bert`),
			},
		},
	})
}
