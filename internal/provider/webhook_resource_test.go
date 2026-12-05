// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccCheckWebhooksDestroyed(h *fakeHub) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if n := h.webhookCount(); n != 0 {
			return fmt.Errorf("%d webhooks left on the hub", n)
		}
		return nil
	}
}

// testAccCheckWebhook compares the webhook of the resource of a test with
// what the Hub holds; the order of what it watches and of its domains is not checked.
func testAccCheckWebhook(h *fakeHub, want fakeWebhook) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		const name = "huggingface_webhook.test"
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s is not in the state", name)
		}
		got := h.webhook(rs.Primary.ID)
		if got == nil {
			return fmt.Errorf("the webhook %s is not on the hub", rs.Primary.ID)
		}
		if len(got.Watched) != len(want.Watched) || len(got.Domains) != len(want.Domains) {
			return fmt.Errorf("webhook: got %+v, want %+v", *got, want)
		}
		got.Watched, got.Domains = want.Watched, want.Domains
		if !reflect.DeepEqual(*got, want) {
			return fmt.Errorf("webhook: got %+v, want %+v", *got, want)
		}
		return nil
	}
}

func TestAccWebhookResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_webhook.test"
	watched := []map[string]string{{"type": "user", "name": "alice"}}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckWebhooksDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url     = "https://example.com/hook"
  watched = [{ type = "user", name = "alice" }]
  domains = ["repo"]
  secret  = "first"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "000000000000000000000001"),
					resource.TestCheckResourceAttr(name, "url", "https://example.com/hook"),
					resource.TestCheckResourceAttr(name, "watched.#", "1"),
					resource.TestCheckResourceAttr(name, "domains.#", "1"),
					resource.TestCheckResourceAttr(name, "disabled", "false"),
					testAccCheckWebhook(h, fakeWebhook{
						URL: "https://example.com/hook", Watched: watched, Domains: []string{"repo"}, Secret: "first",
					}),
				),
			},
			{
				// The Hub does not give the secret back.
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret"},
			},
			{
				// Everything changes in place, the secret included.
				Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url = "https://example.com/other"
  watched = [
    { type = "user", name = "alice" },
    { type = "model", name = "alice/bert" },
  ]
  domains  = ["discussion", "repo"]
  secret   = "second"
  disabled = true
}
`,
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "watched.#", "2"),
					resource.TestCheckResourceAttr(name, "disabled", "true"),
					testAccCheckWebhook(h, fakeWebhook{
						URL:      "https://example.com/other",
						Watched:  []map[string]string{{"type": "user", "name": "alice"}, {"type": "model", "name": "alice/bert"}},
						Domains:  []string{"discussion", "repo"},
						Secret:   "second",
						Disabled: true,
					}),
				),
			},
			{
				// Without a secret in the configuration, the webhook has none,
				// and it is enabled again.
				Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url     = "https://example.com/other"
  watched = [{ type = "user", name = "alice" }]
  domains = ["repo"]
}
`,
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "secret"),
					testAccCheckWebhook(h, fakeWebhook{
						URL: "https://example.com/other", Watched: watched, Domains: []string{"repo"},
					}),
				),
			},
			{
				// Disabled outside of the configuration, as the Hub does when
				// the address keeps failing: the next apply enables it.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.webhooks["000000000000000000000001"].Disabled = true
				},
				Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url     = "https://example.com/other"
  watched = [{ type = "user", name = "alice" }]
  domains = ["repo"]
}
`,
				ConfigPlanChecks: update,
				Check: testAccCheckWebhook(h, fakeWebhook{
					URL: "https://example.com/other", Watched: watched, Domains: []string{"repo"},
				}),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.webhooks, "000000000000000000000001")
				},
				Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url     = "https://example.com/other"
  watched = [{ type = "user", name = "alice" }]
  domains = ["repo"]
}
`,
				Check: resource.TestCheckResourceAttr(name, "id", "000000000000000000000002"),
			},
		},
	})
}

// A webhook created disabled is disabled right after its creation.
func TestAccWebhookResource_disabled(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckWebhooksDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_webhook" "test" {
  url      = "https://example.com/hook"
  watched  = [{ type = "org", name = "acme" }]
  domains  = ["discussion"]
  disabled = true
}
`,
			Check: testAccCheckWebhook(h, fakeWebhook{
				URL: "https://example.com/hook", Watched: []map[string]string{{"type": "org", "name": "acme"}},
				Domains: []string{"discussion"}, Disabled: true,
			}),
		}},
	})
}

func TestAccWebhookResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"nothing watched": {`url     = "https://example.com/hook"
  watched = []
  domains = ["repo"]`, `Invalid Attribute Value`},
		"unknown kind": {`url     = "https://example.com/hook"
  watched = [{ type = "repo", name = "alice/bert" }]
  domains = ["repo"]`, `Invalid Attribute Value Match`},
		"unknown domain": {`url     = "https://example.com/hook"
  watched = [{ type = "user", name = "alice" }]
  domains = ["commit"]`, `Invalid Attribute Value Match`},
		"refused by the hub": {`url     = "http://example.com/hook"
  watched = [{ type = "user", name = "alice" }]
  domains = ["repo"]`, `Unable to create the webhook to http://example.com/hook`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + "\nresource \"huggingface_webhook\" \"test\" {\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
