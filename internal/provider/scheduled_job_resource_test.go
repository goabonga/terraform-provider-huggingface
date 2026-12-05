// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestParseScheduledJobID(t *testing.T) {
	namespace, job, ok := parseScheduledJobID("alice/6b1489e35f905d98005d0042")
	if !ok || namespace != "alice" || job != "6b1489e35f905d98005d0042" {
		t.Errorf("got %q %q %v", namespace, job, ok)
	}
	if got := scheduledJobID(namespace, job); got != "alice/6b1489e35f905d98005d0042" {
		t.Errorf("written back as %q", got)
	}
	for _, id := range []string{"", "alice", "/1", "alice/", "alice/1/2"} {
		if _, _, ok := parseScheduledJobID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckJob checks the only scheduled job of the fake Hub.
func testAccCheckJob(h *fakeHub, check func(fakeJob) error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		jobs := h.liveJobs()
		if len(jobs) != 1 {
			return fmt.Errorf("got %d scheduled jobs, want 1", len(jobs))
		}
		return check(jobs[0])
	}
}

// testAccCheckJobsDestroyed checks that the test left no scheduled job.
func testAccCheckJobsDestroyed(h *fakeHub) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if jobs := h.liveJobs(); len(jobs) != 0 {
			return fmt.Errorf("scheduled jobs are left on the hub: %+v", jobs)
		}
		return nil
	}
}

func TestAccScheduledJobResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_scheduled_job.test"
	config := func(attributes string) string {
		return h.providerConfig() + `
resource "huggingface_scheduled_job" "test" {
  docker_image = "python:3.12"
  flavor       = "cpu-basic"
  ` + attributes + `
}
`
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	const full = `schedule        = "0 9 * * 1"
  suspended       = true
  command         = ["python", "-c"]
  arguments       = ["print('hello')"]
  environment     = { MODE = "fast" }
  secrets         = { TOKEN = "s3cret" }
  timeout_seconds = 600
  labels          = { team = "ml" }`
	var first string
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckJobsDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: config(full),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^alice/[0-9a-f]{24}$`)),
					resource.TestCheckResourceAttr(name, "namespace", "alice"),
					resource.TestCheckResourceAttr(name, "concurrency", "false"),
					resource.TestCheckResourceAttr(name, "command.#", "2"),
					resource.TestCheckResourceAttr(name, "secrets.TOKEN", "s3cret"),
					resource.TestCheckNoResourceAttr(name, "space_id"),
					testAccCheckJob(h, func(job fakeJob) error {
						first = job.ID
						if job.Schedule != "0 9 * * 1" || !job.Suspend || job.Spec.Secrets["TOKEN"] != "s3cret" ||
							job.Spec.TimeoutSeconds != 600 || job.Spec.Labels["team"] != "ml" || job.Spec.Environment["MODE"] != "fast" {
							return fmt.Errorf("got %+v", job)
						}
						return nil
					}),
				),
			},
			{
				// The Hub never tells the values of the secrets.
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secrets"},
			},
			{
				// The schedule, the labels and the suspension change in place.
				Config: config(`schedule        = "@daily"
  command         = ["python", "-c"]
  arguments       = ["print('hello')"]
  environment     = { MODE = "fast" }
  secrets         = { TOKEN = "s3cret" }
  timeout_seconds = 600`),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "suspended", "false"),
					resource.TestCheckNoResourceAttr(name, "labels.%"),
					testAccCheckJob(h, func(job fakeJob) error {
						if job.ID != first || job.Schedule != "@daily" || job.Suspend || len(job.Spec.Labels) != 0 {
							return fmt.Errorf("got %+v", job)
						}
						return nil
					}),
				),
			},
			{
				// Suspended outside of the configuration, as the Hub does for a
				// job that fails: resumed.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.jobs[len(h.jobs)-1].Suspend = true
				},
				Config: config(`schedule        = "@daily"
  command         = ["python", "-c"]
  arguments       = ["print('hello')"]
  environment     = { MODE = "fast" }
  secrets         = { TOKEN = "s3cret" }
  timeout_seconds = 600`),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: testAccCheckJob(h, func(job fakeJob) error {
					if job.Suspend {
						return fmt.Errorf("still suspended")
					}
					return nil
				}),
			},
			{
				// The Hub cannot change what a job runs: it is replaced.
				Config:           config(`schedule = "@daily"`),
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "command.#"),
					resource.TestCheckNoResourceAttr(name, "secrets.%"),
					resource.TestCheckNoResourceAttr(name, "timeout_seconds"),
					testAccCheckJob(h, func(job fakeJob) error {
						if job.ID == first || len(job.Spec.Command) != 0 || len(job.Spec.Secrets) != 0 {
							return fmt.Errorf("got %+v", job)
						}
						return nil
					}),
				),
			},
			{
				// Deleted outside of the configuration: scheduled again, even
				// though the Hub still describes the deleted job.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.jobs[len(h.jobs)-1].Deleted = true
				},
				Config: config(`schedule = "@daily"`),
				Check:  testAccCheckJob(h, func(fakeJob) error { return nil }),
			},
		},
	})
}

// A job that runs the image of a Space.
func TestAccScheduledJobResource_ofASpace(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_scheduled_job.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckJobsDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_scheduled_job" "test" {
  namespace   = "acme"
  space_id    = "acme/app"
  flavor      = "cpu-upgrade"
  schedule    = "@weekly"
  concurrency = true
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^acme/[0-9a-f]{24}$`)),
				resource.TestCheckResourceAttr(name, "space_id", "acme/app"),
				resource.TestCheckNoResourceAttr(name, "docker_image"),
				testAccCheckJob(h, func(job fakeJob) error {
					if job.Namespace != "acme" || job.Spec.SpaceID != "acme/app" || !job.Concurrency || job.Suspend {
						return fmt.Errorf("got %+v", job)
					}
					return nil
				}),
			),
		}},
	})
}

func TestAccScheduledJobResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"an image and a space": {"docker_image = \"python:3.12\"\n  space_id = \"acme/app\"\n  schedule = \"@daily\"", `Invalid Attribute Combination`},
		"nothing to run":       {`schedule = "@daily"`, `Invalid Attribute Combination`},
		"short variable name":  {"docker_image = \"python:3.12\"\n  schedule = \"@daily\"\n  environment = { A = \"1\" }", `Invalid Attribute Value Match`},
		"label with a space":   {"docker_image = \"python:3.12\"\n  schedule = \"@daily\"\n  labels = { team = \"ml ops\" }", `Invalid Attribute Value Match`},
		"invalid schedule":     {"docker_image = \"python:3.12\"\n  schedule = \"nope\"", `Unable to schedule the job in alice`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + "\nresource \"huggingface_scheduled_job\" \"test\" {\n  flavor = \"cpu-basic\"\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
