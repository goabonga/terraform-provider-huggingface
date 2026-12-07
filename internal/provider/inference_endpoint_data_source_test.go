// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInferenceEndpointDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	awaitEndpointsFast(t)
	const name = "data.huggingface_inference_endpoint.test"
	endpoint := h.providerConfig() + `
resource "huggingface_inference_endpoint" "server" {
  namespace          = "acme"
  name               = "tf-test"
  type               = "public"
  repository         = "acme/tiny"
  framework          = "custom"
  task               = "custom"
  image              = "custom"
  image_url          = "ghcr.io/acme/server:1"
  image_health_route = "/ready"
  image_port         = 8080
  geo_region         = "eu"
  accelerator        = "cpu"
  instance_type      = "intel-spr"
  instance_size      = "x2"
  min_replicas       = 0
  max_replicas       = 3
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckEndpointsDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: endpoint + `
data "huggingface_inference_endpoint" "test" {
  namespace = huggingface_inference_endpoint.server.namespace
  name      = huggingface_inference_endpoint.server.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_inference_endpoint.server", "id"),
					resource.TestCheckResourceAttr(name, "type", "public"),
					resource.TestCheckResourceAttr(name, "repository", "acme/tiny"),
					resource.TestCheckResourceAttr(name, "revision", fakeEndpointRevision),
					resource.TestCheckResourceAttr(name, "framework", "custom"),
					resource.TestCheckResourceAttr(name, "task", "custom"),
					resource.TestCheckResourceAttr(name, "image", "custom"),
					resource.TestCheckResourceAttr(name, "image_url", "ghcr.io/acme/server:1"),
					resource.TestCheckResourceAttr(name, "image_health_route", "/ready"),
					resource.TestCheckResourceAttr(name, "image_port", "8080"),
					resource.TestCheckResourceAttr(name, "vendor", "aws"),
					resource.TestCheckResourceAttr(name, "region", "eu-west-1"),
					resource.TestCheckResourceAttr(name, "geo_region", "eu"),
					resource.TestCheckResourceAttr(name, "accelerator", "cpu"),
					resource.TestCheckResourceAttr(name, "instance_type", "intel-spr"),
					resource.TestCheckResourceAttr(name, "instance_size", "x2"),
					resource.TestCheckResourceAttr(name, "min_replicas", "0"),
					resource.TestCheckResourceAttr(name, "max_replicas", "3"),
					resource.TestCheckResourceAttr(name, "scale_to_zero_timeout_minutes", "15"),
					resource.TestCheckResourceAttr(name, "status", "running"),
					resource.TestCheckResourceAttr(name, "url", "https://tf-test.endpoints.example"),
				),
			},
			{
				Config: endpoint + `
data "huggingface_inference_endpoint" "test" {
  namespace = "acme"
  name      = "missing"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the inference endpoint acme/missing`),
			},
		},
	})
}
