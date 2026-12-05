// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoTrustedPublisherDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo_trusted_publisher.test"
	publisher := h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_trusted_publisher" "ci" {
  repo_id    = huggingface_repo.model.repo_id
  issuer_url = "` + testAccGitHubIssuer + `"
  claims = {
    repository = { value = "acme/app" }
    ref        = { kind = "prefix", value = "refs/tags/v" }
  }
  permissions = ["repo.content.read"]
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: publisher + `
data "huggingface_repo_trusted_publisher" "test" {
  repo_id      = huggingface_repo_trusted_publisher.ci.repo_id
  publisher_id = huggingface_repo_trusted_publisher.ci.publisher_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_repo_trusted_publisher.ci", "id"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "issuer_url", testAccGitHubIssuer),
					resource.TestCheckResourceAttr(name, "claims.%", "2"),
					resource.TestCheckResourceAttr(name, "claims.repository.kind", "eq"),
					resource.TestCheckResourceAttr(name, "claims.ref.value", "refs/tags/v"),
					resource.TestCheckResourceAttr(name, "permissions.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "permissions.*", "repo.content.read"),
				),
			},
			{
				Config: publisher + `
data "huggingface_repo_trusted_publisher" "test" {
  repo_id      = huggingface_repo_trusted_publisher.ci.repo_id
  publisher_id = "000000000000000000000000"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the trusted publisher 000000000000000000000000 of the model\s+alice/bert`),
			},
		},
	})
}
