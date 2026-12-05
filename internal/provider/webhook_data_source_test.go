// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWebhookDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_webhook.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckWebhooksDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: h.providerConfig() + `
resource "huggingface_webhook" "hook" {
  url = "https://example.com/hook"
  watched = [
    { type = "user", name = "alice" },
    { type = "model", name = "alice/bert" },
  ]
  domains  = ["repo", "discussion"]
  secret   = "s3cr3t"
  disabled = true
}

data "huggingface_webhook" "test" {
  id = huggingface_webhook.hook.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "url", "https://example.com/hook"),
					resource.TestCheckResourceAttr(name, "watched.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(name, "watched.*", map[string]string{"type": "model", "name": "alice/bert"}),
					resource.TestCheckResourceAttr(name, "domains.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "domains.*", "discussion"),
					resource.TestCheckResourceAttr(name, "has_secret", "true"),
					resource.TestCheckResourceAttr(name, "disabled", "true"),
				),
			},
			{
				Config: h.providerConfig() + `
data "huggingface_webhook" "test" {
  id = "00000000000000000000beef"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the webhook 00000000000000000000beef`),
			},
		},
	})
}
