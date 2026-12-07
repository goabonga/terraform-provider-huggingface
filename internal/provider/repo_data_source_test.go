// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRepoDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	h.repos["space/alice/demo"] = &fakeRepo{Type: "space", ID: "alice/demo", SDK: "gradio", Gated: "manual", DiscussionsDisabled: true}
	const name = "data.huggingface_repo.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
data "huggingface_repo" "test" {
  type      = "space"
  namespace = "alice"
  name      = "demo"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "space/alice/demo"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "private", "false"),
					resource.TestCheckResourceAttr(name, "sdk", "gradio"),
					resource.TestCheckResourceAttr(name, "gated", "manual"),
					resource.TestCheckResourceAttr(name, "discussions_disabled", "true"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/spaces/alice/demo"),
				),
			},
			{
				Config: h.providerConfig() + `
data "huggingface_repo" "test" {
  namespace = "alice"
  name      = "nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the model alice/nope`),
			},
		},
	})
}

// The data source reads what the resource manages.
func TestAccRepoDataSource_ofAResource(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_repo.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_repo" "model" {
  name    = "bert"
  private = true
}

data "huggingface_repo" "test" {
  namespace = huggingface_repo.model.namespace
  name      = huggingface_repo.model.name
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "type", "model"),
				resource.TestCheckResourceAttrPair(name, "id", "huggingface_repo.model", "id"),
				resource.TestCheckResourceAttrPair(name, "url", "huggingface_repo.model", "url"),
				resource.TestCheckResourceAttr(name, "private", "true"),
				resource.TestCheckNoResourceAttr(name, "sdk"),
			),
		}},
	})
}
