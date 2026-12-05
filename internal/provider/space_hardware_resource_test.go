// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testAccSpaceHardwareConfig(h *fakeHub, attributes string) string {
	return h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}

resource "huggingface_space_hardware" "test" {
  repo_id = huggingface_repo.space.repo_id
  ` + attributes + `
}
`
}

func TestAccSpaceHardwareResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_space_hardware.test"
	onHub := func(hardware string, sleepTime int64) resource.TestCheckFunc {
		return testAccCheckRepo(h, "space/alice/demo", fakeRepo{
			Type: "space", ID: "alice/demo", SDK: "docker", Hardware: hardware, SleepTime: sleepTime,
		})
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: testAccSpaceHardwareConfig(h, `flavor = "t4-small"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "flavor", "t4-small"),
					resource.TestCheckResourceAttr(name, "sleep_time", "-1"),
					onHub("t4-small", 0),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The sleep time alone changes in place.
				Config: testAccSpaceHardwareConfig(h, `flavor     = "t4-small"
  sleep_time = 3600`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sleep_time", "3600"),
					onHub("t4-small", 3600),
				),
			},
			{
				// Another flavor, with its sleep time, in place too.
				Config: testAccSpaceHardwareConfig(h, `flavor     = "l4x1"
  sleep_time = 900`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "flavor", "l4x1"),
					resource.TestCheckResourceAttr(name, "sleep_time", "900"),
					onHub("l4x1", 900),
				),
			},
			{
				// The hardware changed outside of the configuration is put back.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["space/alice/demo"].Hardware = "a10g-small"
				},
				Config: testAccSpaceHardwareConfig(h, `flavor     = "l4x1"
  sleep_time = 900`),
				ConfigPlanChecks: update,
				Check:            onHub("l4x1", 900),
			},
			{
				// Without the resource, the Space is back on the free hardware.
				Config: h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`,
				Check: onHub("", 0),
			},
		},
	})
}

func TestAccSpaceHardwareResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"no sleep time": {`flavor     = "t4-small"
  sleep_time = 0`, `Invalid Attribute Value`},
		"sleep time on the free hardware": {`flavor     = "cpu-basic"
  sleep_time = 3600`, `Unable to set the hardware of the Space alice/demo`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      testAccSpaceHardwareConfig(h, tc.attributes),
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
