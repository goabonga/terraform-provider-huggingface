// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func testAccSpaceVolumesConfig(h *fakeHub, volumes string) string {
	return h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}

resource "huggingface_space_volumes" "test" {
  repo_id = huggingface_repo.space.repo_id
  volumes = [` + volumes + `]
}
`
}

// testAccCheckSpaceVolumes checks the volumes of alice/demo on the fake Hub.
func testAccCheckSpaceVolumes(h *fakeHub, want ...client.SpaceVolume) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := h.spaceVolumes("alice/demo"); !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
			return errors.New("the volumes of alice/demo are not what the configuration describes")
		}
		return nil
	}
}

func TestAccSpaceVolumesResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_space_volumes.test"
	no, yes := false, true
	const bucket = `{
    type       = "bucket"
    source     = "alice/data"
    mount_path = "/data"
  }`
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
				Config: testAccSpaceVolumesConfig(h, bucket),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "volumes.#", "1"),
					resource.TestCheckResourceAttr(name, "volumes.0.type", "bucket"),
					resource.TestCheckResourceAttr(name, "volumes.0.source", "alice/data"),
					resource.TestCheckResourceAttr(name, "volumes.0.mount_path", "/data"),
					resource.TestCheckResourceAttr(name, "volumes.0.read_only", "false"),
					resource.TestCheckNoResourceAttr(name, "volumes.0.revision"),
					resource.TestCheckNoResourceAttr(name, "volumes.0.path"),
					testAccCheckSpaceVolumes(h, client.SpaceVolume{
						Type: "bucket", Source: "alice/data", MountPath: "/data", ReadOnly: &no,
					}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSpaceVolumesConfig(h, bucket+`, {
    type       = "model"
    source     = "alice/bert"
    mount_path = "/models/bert"
    revision   = "v1"
    path       = "onnx"
  }, {
    type       = "bucket"
    source     = "acme/shared"
    mount_path = "/shared"
    read_only  = true
  }`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "volumes.#", "3"),
					resource.TestCheckResourceAttr(name, "volumes.1.read_only", "true"),
					resource.TestCheckResourceAttr(name, "volumes.1.revision", "v1"),
					resource.TestCheckResourceAttr(name, "volumes.1.path", "onnx"),
					resource.TestCheckResourceAttr(name, "volumes.2.read_only", "true"),
					testAccCheckSpaceVolumes(h,
						client.SpaceVolume{Type: "bucket", Source: "alice/data", MountPath: "/data", ReadOnly: &no},
						client.SpaceVolume{Type: "model", Source: "alice/bert", MountPath: "/models/bert", Revision: "v1", Path: "onnx", ReadOnly: &yes},
						client.SpaceVolume{Type: "bucket", Source: "acme/shared", MountPath: "/shared", ReadOnly: &yes},
					),
				),
			},
			{
				// Someone mounted the bucket elsewhere outside the configuration.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.volumes["alice/demo"] = []client.SpaceVolume{
						{Type: "bucket", Source: "alice/data", MountPath: "/elsewhere", ReadOnly: &no},
					}
				},
				Config:           testAccSpaceVolumesConfig(h, bucket),
				ConfigPlanChecks: update,
				Check: testAccCheckSpaceVolumes(h, client.SpaceVolume{
					Type: "bucket", Source: "alice/data", MountPath: "/data", ReadOnly: &no,
				}),
			},
			{
				// Without the resource, the Space mounts nothing.
				Config: h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`,
				Check: testAccCheckSpaceVolumes(h),
			},
		},
	})
}

// The volumes removed outside the configuration are set again.
func TestAccSpaceVolumesResource_goneFromTheHub(t *testing.T) {
	h := newFakeHub(t)
	config := testAccSpaceVolumesConfig(h, `{
    type       = "dataset"
    source     = "alice/reviews"
    mount_path = "/reviews"
  }`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.volumes, "alice/demo")
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("huggingface_space_volumes.test", plancheck.ResourceActionCreate),
					},
				},
				Check: resource.TestCheckResourceAttr("huggingface_space_volumes.test", "volumes.0.read_only", "true"),
			},
		},
	})
}

func TestAccSpaceVolumesResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		volumes string
		want    string
	}{
		"no volume": {``, `Invalid Attribute Value`},
		"unknown type": {`{
    type       = "disk"
    source     = "alice/data"
    mount_path = "/data"
  }`, `Invalid Attribute Value Match`},
		"relative mount path": {`{
    type       = "bucket"
    source     = "alice/data"
    mount_path = "data"
  }`, `must start with /`},
		"source without a namespace": {`{
    type       = "bucket"
    source     = "data"
    mount_path = "/data"
  }`, `must be namespace/name`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      testAccSpaceVolumesConfig(h, tc.volumes),
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
