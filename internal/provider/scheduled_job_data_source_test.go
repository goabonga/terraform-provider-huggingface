// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccScheduledJobDataSource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "data.huggingface_scheduled_job.test"
	job := h.providerConfig() + `
resource "huggingface_scheduled_job" "report" {
  docker_image    = "python:3.12"
  flavor          = "cpu-basic"
  schedule        = "0 9 * * 1"
  suspended       = true
  command         = ["python", "-c"]
  arguments       = ["print('hello')"]
  environment     = { MODE = "fast" }
  secrets         = { TOKEN = "s3cret" }
  timeout_seconds = 600
  labels          = { team = "ml" }
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckJobsDestroyed(h),
		Steps: []resource.TestStep{
			{
				// The data source reads what the resource manages.
				Config: job + `
data "huggingface_scheduled_job" "test" {
  namespace = huggingface_scheduled_job.report.namespace
  job_id    = huggingface_scheduled_job.report.job_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(name, "id", "huggingface_scheduled_job.report", "id"),
					resource.TestCheckResourceAttr(name, "schedule", "0 9 * * 1"),
					resource.TestCheckResourceAttr(name, "suspended", "true"),
					resource.TestCheckResourceAttr(name, "concurrency", "false"),
					resource.TestCheckResourceAttr(name, "docker_image", "python:3.12"),
					resource.TestCheckNoResourceAttr(name, "space_id"),
					resource.TestCheckResourceAttr(name, "command.1", "-c"),
					resource.TestCheckResourceAttr(name, "arguments.#", "1"),
					resource.TestCheckResourceAttr(name, "environment.MODE", "fast"),
					resource.TestCheckResourceAttr(name, "secret_names.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "secret_names.*", "TOKEN"),
					resource.TestCheckResourceAttr(name, "flavor", "cpu-basic"),
					resource.TestCheckResourceAttr(name, "timeout_seconds", "600"),
					resource.TestCheckResourceAttr(name, "labels.team", "ml"),
				),
			},
			{
				Config: job + `
data "huggingface_scheduled_job" "test" {
  namespace = "alice"
  job_id    = "000000000000000000000000"
}
`,
				ExpectError: regexp.MustCompile(`Unable to read the scheduled job alice/000000000000000000000000`),
			},
		},
	})
}
