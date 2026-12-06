// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccServiceAccountDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_service_account.test"
	account := h.providerConfig() + `
resource "huggingface_service_account" "ci" {
  organization = "acme"
  name         = "ci"
  description  = "Pipelines"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckServiceAccounts(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: account + `
data "huggingface_service_account" "test" {
  organization = huggingface_service_account.ci.organization
  account_id   = huggingface_service_account.ci.account_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_service_account.ci", "id"),
					resource.TestCheckResourceAttr(name, "name", "ci"),
					resource.TestCheckResourceAttr(name, "description", "Pipelines"),
					resource.TestCheckResourceAttr(name, "username", "acme-ci"),
				),
			},
			{
				Config: account + `
data "huggingface_service_account" "test" {
  organization = "acme"
  account_id   = "000000000000000000000000"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the service account acme/000000000000000000000000`),
			},
		},
	})
}
