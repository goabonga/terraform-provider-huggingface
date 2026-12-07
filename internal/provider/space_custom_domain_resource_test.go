// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testAccSpaceCustomDomainConfig(h *fakeHub, domain string) string {
	return h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}

resource "huggingface_space_custom_domain" "test" {
  repo_id = huggingface_repo.space.repo_id
  domain  = "` + domain + `"
}
`
}

func TestAccSpaceCustomDomainResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_space_custom_domain.test"
	onHub := func(domain string) resource.TestCheckFunc {
		return testAccCheckRepo(h, "space/alice/demo", fakeRepo{Type: "space", ID: "alice/demo", SDK: "docker", Domain: domain})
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
				Config: testAccSpaceCustomDomainConfig(h, "demo.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "domain", "demo.example.com"),
					resource.TestCheckResourceAttr(name, "status", "PENDING"),
					onHub("demo.example.com"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           testAccSpaceCustomDomainConfig(h, "app.example.org"),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "domain", "app.example.org"),
					onHub("app.example.org"),
				),
			},
			{
				// Someone changed the domain outside the configuration.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["space/alice/demo"].Domain = "other.example.net"
				},
				Config:           testAccSpaceCustomDomainConfig(h, "app.example.org"),
				ConfigPlanChecks: update,
				Check:            onHub("app.example.org"),
			},
			{
				// Without the resource, the Space only has its hf.space domain.
				Config: h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`,
				Check: onHub(""),
			},
		},
	})
}

// The domain removed outside the configuration is set again.
func TestAccSpaceCustomDomainResource_goneFromTheHub(t *testing.T) {
	h := newFakeHub(t)
	config := testAccSpaceCustomDomainConfig(h, "demo.example.com")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["space/alice/demo"].Domain = ""
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("huggingface_space_custom_domain.test", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccSpaceCustomDomainResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	for _, domain := range []string{"Demo.Example.com", "localhost", "https://demo.example.com", ""} {
		t.Run(domain, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      testAccSpaceCustomDomainConfig(h, domain),
					ExpectError: regexp.MustCompile(`must be a domain name in lowercase`),
				}},
			})
		})
	}
}
