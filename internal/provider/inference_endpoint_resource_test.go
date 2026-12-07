// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestParseInferenceEndpointID(t *testing.T) {
	namespace, name, ok := parseInferenceEndpointID("alice/my-endpoint")
	if !ok || namespace != "alice" || name != "my-endpoint" {
		t.Errorf("got %q %q %v", namespace, name, ok)
	}
	if got := inferenceEndpointID(namespace, name); got != "alice/my-endpoint" {
		t.Errorf("written back as %q", got)
	}
	for _, id := range []string{"", "alice", "/my-endpoint", "alice/", "alice/my/endpoint"} {
		if _, _, ok := parseInferenceEndpointID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// awaitEndpointsFast makes the resource read an endpoint it waits for
// without pausing between two reads.
func awaitEndpointsFast(t *testing.T) {
	t.Helper()
	interval := inferenceEndpointPollInterval
	inferenceEndpointPollInterval = time.Millisecond
	t.Cleanup(func() { inferenceEndpointPollInterval = interval })
}

// testAccCheckEndpoint checks an endpoint of the fake API: id is
// namespace/name.
func testAccCheckEndpoint(h *fakeHub, id string, check func(fakeEndpoint) error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		e := h.endpoint(id)
		if e == nil {
			return fmt.Errorf("no endpoint %s: got %v", id, h.endpointIDs())
		}
		return check(*e)
	}
}

// testAccCheckEndpointsDestroyed checks that the test left no endpoint.
func testAccCheckEndpointsDestroyed(h *fakeHub) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if ids := h.endpointIDs(); len(ids) != 0 {
			return fmt.Errorf("endpoints are left on the API: %v", ids)
		}
		return nil
	}
}

// testAccEndpointConfig is an endpoint on the smallest hardware, with the
// given other attributes.
func testAccEndpointConfig(h *fakeHub, attributes string) string {
	return h.providerConfig() + `
resource "huggingface_inference_endpoint" "test" {
  framework     = "pytorch"
  accelerator   = "cpu"
  instance_type = "intel-spr"
  ` + attributes + `
}
`
}

func TestAccInferenceEndpointResource_basic(t *testing.T) {
	h := newFakeHub(t)
	awaitEndpointsFast(t)
	const name = "huggingface_inference_endpoint.test"
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	const scalesToZero = `name          = "tf-test"
  repository    = "acme/tiny"
  instance_size = "x1"
  min_replicas  = 0
  max_replicas  = 1`
	const public = `name         = "tf-test"
  repository    = "acme/tiny"
  type          = "public"
  task          = "text-classification"
  instance_size = "x2"
  min_replicas  = 0
  max_replicas  = 2
  scale_to_zero_timeout_minutes = 30`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckEndpointsDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The resource waits for the endpoint, which scales to zero:
				// the API is sent no replica at least, and nothing of what
				// it chooses.
				Config: testAccEndpointConfig(h, scalesToZero),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/tf-test"),
					resource.TestCheckResourceAttr(name, "namespace", "alice"),
					resource.TestCheckResourceAttr(name, "type", "authenticated"),
					resource.TestCheckResourceAttr(name, "revision", fakeEndpointRevision),
					resource.TestCheckNoResourceAttr(name, "task"),
					resource.TestCheckResourceAttr(name, "image", "huggingface"),
					resource.TestCheckNoResourceAttr(name, "image_url"),
					resource.TestCheckNoResourceAttr(name, "image_health_route"),
					resource.TestCheckNoResourceAttr(name, "image_port"),
					resource.TestCheckResourceAttr(name, "vendor", "aws"),
					resource.TestCheckResourceAttr(name, "region", "us-east-1"),
					resource.TestCheckNoResourceAttr(name, "geo_region"),
					resource.TestCheckResourceAttr(name, "min_replicas", "0"),
					resource.TestCheckResourceAttr(name, "scale_to_zero_timeout_minutes", "15"),
					resource.TestCheckResourceAttr(name, "wait_timeout_seconds", "1800"),
					resource.TestCheckResourceAttr(name, "status", "running"),
					resource.TestCheckResourceAttr(name, "url", "https://tf-test.endpoints.example"),
					testAccCheckEndpoint(h, "alice/tf-test", func(e fakeEndpoint) error {
						const want = `{"name":"tf-test","type":"authenticated","compute":{"accelerator":"cpu",` +
							`"instanceType":"intel-spr","instanceSize":"x1","scaling":{"minReplica":0,"maxReplica":1}},` +
							`"model":{"repository":"acme/tiny","framework":"pytorch","image":{"huggingface":{}}}}`
						if e.Created != want {
							return fmt.Errorf("created with %s, want %s", e.Created, want)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Everything but the name changes in place, and only what
				// changes is sent.
				Config:           testAccEndpointConfig(h, public),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "type", "public"),
					resource.TestCheckResourceAttr(name, "task", "text-classification"),
					resource.TestCheckResourceAttr(name, "scale_to_zero_timeout_minutes", "30"),
					resource.TestCheckResourceAttr(name, "status", "running"),
					testAccCheckEndpoint(h, "alice/tf-test", func(e fakeEndpoint) error {
						const want = `{"type":"public","compute":{"instanceSize":"x2","scaling":{"maxReplica":2,` +
							`"scaleToZeroTimeout":30}},"model":{"task":"text-classification"}}`
						if e.Updates != 1 || e.Updated != want {
							return fmt.Errorf("update %d with %s, want %s", e.Updates, e.Updated, want)
						}
						return nil
					}),
				),
			},
			{
				// Nobody calls the endpoint: it scales to zero, which is not
				// a change of what the configuration asks for.
				PreConfig: func() {
					h.changeEndpoint("alice/tf-test", func(e *fakeEndpoint) { e.State = "scaledToZero" })
				},
				Config: testAccEndpointConfig(h, public),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr(name, "status", "scaledToZero"),
			},
			{
				// Changed outside of the configuration: put back.
				PreConfig: func() {
					h.changeEndpoint("alice/tf-test", func(e *fakeEndpoint) { e.Type, e.MaxReplica, e.InstanceSize = "authenticated", 5, "x8" })
				},
				Config:           testAccEndpointConfig(h, public),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: testAccCheckEndpoint(h, "alice/tf-test", func(e fakeEndpoint) error {
					if e.Type != "public" || e.MaxReplica != 2 || e.InstanceSize != "x2" || e.Updates != 2 {
						return fmt.Errorf("got %+v", e)
					}
					return nil
				}),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig:        func() { h.changeEndpoint("alice/tf-test", nil) },
				Config:           testAccEndpointConfig(h, public),
				ConfigPlanChecks: action(plancheck.ResourceActionCreate),
				Check: testAccCheckEndpoint(h, "alice/tf-test", func(e fakeEndpoint) error {
					if e.Updates != 0 || e.Type != "public" {
						return fmt.Errorf("got %+v", e)
					}
					return nil
				}),
			},
			{
				// The API cannot rename an endpoint: it is replaced.
				Config: testAccEndpointConfig(h, `name          = "tf-test-2"
  repository    = "acme/tiny"
  instance_size = "x1"
  min_replicas  = 1
  max_replicas  = 1`),
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/tf-test-2"),
					resource.TestCheckNoResourceAttr(name, "scale_to_zero_timeout_minutes"),
					func(*terraform.State) error {
						if ids := h.endpointIDs(); len(ids) != 1 {
							return fmt.Errorf("got the endpoints %v, want 1", ids)
						}
						return nil
					},
				),
			},
		},
	})
}

// An endpoint that runs an image, in an organization, at a vendor; the
// resource does not wait for it.
func TestAccInferenceEndpointResource_image(t *testing.T) {
	h := newFakeHub(t)
	awaitEndpointsFast(t)
	const name = "huggingface_inference_endpoint.test"
	const custom = `namespace     = "acme"
  name          = "tf-test"
  repository    = "acme/tiny"
  revision      = "0123456789abcdef0123456789abcdef01234567"
  task          = "custom"
  image         = "custom"
  image_url     = "ghcr.io/acme/server:1"
  image_health_route = "/ready"
  image_port    = 8080
  vendor        = "gcp"
  region        = "us-east4"
  instance_size = "x1"
  min_replicas  = 1
  max_replicas  = 2
  `
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckEndpointsDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: testAccEndpointConfig(h, custom+`wait_timeout_seconds = 0`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "acme/tf-test"),
					resource.TestCheckResourceAttr(name, "image_url", "ghcr.io/acme/server:1"),
					resource.TestCheckResourceAttr(name, "image_port", "8080"),
					resource.TestCheckResourceAttr(name, "vendor", "gcp"),
					resource.TestCheckNoResourceAttr(name, "scale_to_zero_timeout_minutes"),
					resource.TestCheckResourceAttr(name, "status", "pending"),
					resource.TestCheckNoResourceAttr(name, "url"),
					testAccCheckEndpoint(h, "acme/tf-test", func(e fakeEndpoint) error {
						image := e.Image["custom"]
						if e.Vendor != "gcp" || e.Region != "us-east4" || e.Revision != "0123456789abcdef0123456789abcdef01234567" ||
							image["url"] != "ghcr.io/acme/server:1" || image["healthRoute"] != "/ready" || image["port"] != float64(8080) {
							return fmt.Errorf("got %+v", e)
						}
						return nil
					}),
				),
			},
			{
				// How long to wait is not something the API knows: it is
				// not asked for anything, and the endpoint is awaited.
				Config: testAccEndpointConfig(h, custom+`wait_timeout_seconds = 60`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "status", "running"),
					resource.TestCheckResourceAttr(name, "url", "https://tf-test.endpoints.example"),
					testAccCheckEndpoint(h, "acme/tf-test", func(e fakeEndpoint) error {
						if e.Updates != 0 {
							return fmt.Errorf("%d updates, want none", e.Updates)
						}
						return nil
					}),
				),
			},
			{
				// The container of Hugging Face takes no image, and a broad
				// region replaces the vendor.
				Config: testAccEndpointConfig(h, `namespace     = "acme"
  name          = "tf-test"
  repository    = "acme/tiny"
  geo_region    = "eu"
  instance_size = "x1"
  min_replicas  = 1
  max_replicas  = 2`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "image", "huggingface"),
					resource.TestCheckNoResourceAttr(name, "image_url"),
					resource.TestCheckNoResourceAttr(name, "image_health_route"),
					resource.TestCheckNoResourceAttr(name, "image_port"),
					resource.TestCheckResourceAttr(name, "geo_region", "eu"),
					resource.TestCheckResourceAttr(name, "vendor", "aws"),
					resource.TestCheckResourceAttr(name, "region", "eu-west-1"),
					resource.TestCheckResourceAttr(name, "task", "custom"),
					testAccCheckEndpoint(h, "acme/tf-test", func(e fakeEndpoint) error {
						const want = `{"compute":{"geoRegion":"eu"},"model":{"image":{"huggingface":{}}}}`
						if e.Updated != want {
							return fmt.Errorf("updated with %s, want %s", e.Updated, want)
						}
						return nil
					}),
				),
			},
		},
	})
}

// An endpoint that fails is an error of the apply; it exists, and is
// destroyed with the rest.
func TestAccInferenceEndpointResource_failed(t *testing.T) {
	h := newFakeHub(t)
	awaitEndpointsFast(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckEndpointsDestroyed(h),
		Steps: []resource.TestStep{{
			Config: testAccEndpointConfig(h, `name          = "tf-test"
  repository    = "`+fakeBrokenModel+`"
  instance_size = "x1"
  min_replicas  = 0
  max_replicas  = 1`),
			ExpectError: regexp.MustCompile(`The inference endpoint alice/tf-test is failed`),
		}},
	})
}

// An endpoint that is still starting when the time is over is not an
// error: its status is the one of an endpoint that starts.
func TestAccInferenceEndpointResource_notReady(t *testing.T) {
	h := newFakeHub(t)
	awaitEndpointsFast(t)
	const name = "huggingface_inference_endpoint.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckEndpointsDestroyed(h),
		Steps: []resource.TestStep{{
			Config: testAccEndpointConfig(h, `name          = "tf-test"
  repository    = "`+fakeSlowModel+`"
  instance_size = "x1"
  min_replicas  = 0
  max_replicas  = 1
  wait_timeout_seconds = 1`),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "status", "initializing"),
				resource.TestCheckResourceAttr(name, "url", "https://tf-test.endpoints.example"),
			),
		}},
	})
}

func TestAccInferenceEndpointResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	const valid = "repository = \"acme/tiny\"\n  instance_size = \"x1\"\n  "
	const replicas = "min_replicas = 0\n  max_replicas = 1\n  "
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"name in capitals":         {"name = \"TF-Test\"\n  " + valid + replicas, `Invalid Attribute Value Match`},
		"revision of a branch":     {"name = \"tf-test\"\n  " + valid + replicas + `revision = "main"`, `Invalid Attribute Value Match`},
		"unknown type":             {"name = \"tf-test\"\n  " + valid + replicas + `type = "protected"`, `Invalid Attribute Value Match`},
		"image that needs a file":  {"name = \"tf-test\"\n  " + valid + replicas + `image = "llamacpp"`, `Invalid Attribute Value Match`},
		"image without a url":      {"name = \"tf-test\"\n  " + valid + replicas + `image = "tgi"`, `Missing image`},
		"url without an image":     {"name = \"tf-test\"\n  " + valid + replicas + `image_url = "ghcr.io/acme/server:1"`, `Unexpected image setting`},
		"port without an image":    {"name = \"tf-test\"\n  " + valid + replicas + `image_port = 80`, `Unexpected image setting`},
		"vendor without a region":  {"name = \"tf-test\"\n  " + valid + replicas + `vendor = "aws"`, `Invalid Attribute Combination`},
		"vendor and broad region":  {"name = \"tf-test\"\n  " + valid + replicas + "vendor = \"aws\"\n  region = \"us-east-1\"\n  geo_region = \"us\"", `Invalid Attribute Combination`},
		"fewer replicas at most":   {"name = \"tf-test\"\n  " + valid + "min_replicas = 2\n  max_replicas = 1", `Invalid number of replicas`},
		"scale to zero of replica": {"name = \"tf-test\"\n  " + valid + "min_replicas = 1\n  max_replicas = 1\n  scale_to_zero_timeout_minutes = 15", `Unexpected scale to zero timeout`},
		"namespace of another":     {"name = \"tf-test\"\n  namespace = \"bob\"\n  " + valid + replicas, `Unable to create the inference endpoint bob/tf-test`},
		"no compute there":         {"name = \"tf-test\"\n  " + valid + replicas + `geo_region = "asia"`, `Unable to create the inference endpoint alice/tf-test`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      testAccEndpointConfig(h, tc.attributes),
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
