// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpaceHardwareDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_space_hardware.test"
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
				// A new Space runs on the free hardware, which sleeps after 48 hours.
				Config: space + `
data "huggingface_space_hardware" "test" {
  repo_id = huggingface_repo.space.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "flavor", "cpu-basic"),
					resource.TestCheckResourceAttr(name, "sleep_time", "172800"),
				),
			},
			{
				// The data source reads what the resource manages.
				Config: space + `
resource "huggingface_space_hardware" "gpu" {
  repo_id    = huggingface_repo.space.repo_id
  flavor     = "t4-small"
  sleep_time = 3600
}

data "huggingface_space_hardware" "test" {
  repo_id = huggingface_space_hardware.gpu.repo_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "flavor", "t4-small"),
					resource.TestCheckResourceAttr(name, "sleep_time", "3600"),
				),
			},
			{
				Config: space + `
data "huggingface_space_hardware" "test" {
  repo_id = "alice/nope"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the hardware of the Space alice/nope`),
			},
		},
	})
}
