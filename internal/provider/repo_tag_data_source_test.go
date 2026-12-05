// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoTagDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo_tag.test"
	tag := h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_tag" "release" {
  repo_id = huggingface_repo.model.repo_id
  name    = "v1.0"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: tag + `
data "huggingface_repo_tag" "test" {
  repo_id = huggingface_repo_tag.release.repo_id
  name    = huggingface_repo_tag.release.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/v1.0"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttrPair(name, "target_commit", "huggingface_repo_tag.release", "target_commit"),
				),
			},
			{
				// A branch is not a tag.
				Config: tag + `
data "huggingface_repo_tag" "test" {
  repo_id = huggingface_repo_tag.release.repo_id
  name    = "main"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the tag main of the model alice/bert`),
			},
		},
	})
}
