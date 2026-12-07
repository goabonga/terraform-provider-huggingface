// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpaceVolumesDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_space_volumes.test"
	space := h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// A new Space mounts nothing.
				Config: space + `
data "huggingface_space_volumes" "test" {
  repo_id = huggingface_repo.space.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "volumes.#", "0"),
				),
			},
			{
				// The data source reads what the resource manages.
				Config: space + `
resource "huggingface_space_volumes" "space" {
  repo_id = huggingface_repo.space.repo_id
  volumes = [{
    type       = "bucket"
    source     = "alice/data"
    mount_path = "/data"
    }, {
    type       = "model"
    source     = "alice/bert"
    mount_path = "/models/bert"
    revision   = "v1"
  }]
}

data "huggingface_space_volumes" "test" {
  repo_id = huggingface_space_volumes.space.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "volumes.#", "2"),
					resource.TestCheckResourceAttr(name, "volumes.0.type", "bucket"),
					resource.TestCheckResourceAttr(name, "volumes.0.source", "alice/data"),
					resource.TestCheckResourceAttr(name, "volumes.0.mount_path", "/data"),
					resource.TestCheckResourceAttr(name, "volumes.0.read_only", "false"),
					resource.TestCheckNoResourceAttr(name, "volumes.0.revision"),
					resource.TestCheckResourceAttr(name, "volumes.1.read_only", "true"),
					resource.TestCheckResourceAttr(name, "volumes.1.revision", "v1"),
					resource.TestCheckNoResourceAttr(name, "volumes.1.path"),
				),
			},
			{
				Config: space + `
data "huggingface_space_volumes" "test" {
  repo_id = "alice/nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the volumes of the Space alice/nope`),
			},
		},
	})
}
