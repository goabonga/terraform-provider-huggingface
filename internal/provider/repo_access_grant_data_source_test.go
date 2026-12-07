// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoAccessGrantDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo_access_grant.test"
	grant := h.providerConfig() + testAccGatedModel + `
resource "huggingface_repo_access_grant" "bob" {
  repo_id = huggingface_repo.model.repo_id
  user    = "bob"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: grant + `
data "huggingface_repo_access_grant" "test" {
  repo_id = huggingface_repo_access_grant.bob.repo_id
  user    = huggingface_repo_access_grant.bob.user
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/bob"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_repo_access_grant.bob", "id"),
				),
			},
			{
				// Another user has no access.
				Config: grant + `
data "huggingface_repo_access_grant" "test" {
  repo_id = huggingface_repo_access_grant.bob.repo_id
  user    = "carol"
}
`,
				ExpectError: regexp.MustCompile(`No access of carol to the model alice/bert`),
			},
		},
	})
}
