// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckSpaceSecret checks a secret of the Space alice/demo of the fake
// Hub; nil means it must not exist.
func testAccCheckSpaceSecret(h *fakeHub, key string, want *fakeKey) resource.TestCheckFunc {
	return func(*terraform.State) error {
		const repoID = "alice/demo"
		got := h.key(repoID, "secrets", key)
		switch {
		case want == nil && got != nil:
			return errors.New("the secret " + key + " is left on " + repoID)
		case want != nil && got == nil:
			return errors.New("the secret " + key + " is not on " + repoID)
		case want != nil && *got != *want:
			return errors.New("the secret " + key + " is not what the configuration describes")
		}
		return nil
	}
}

func testAccSpaceSecretConfig(h *fakeHub, attributes string) string {
	return h.providerConfig() + `
resource "huggingface_space_secret" "test" {
  repo_id = "alice/demo"
  ` + attributes + `
}
`
}

func TestAccSpaceSecretResource_basic(t *testing.T) {
	h := newFakeHub(t)
	h.addSpace("alice/demo")
	const name = "huggingface_space_secret.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSpaceSecret(h, "API_KEY", nil),
		Steps: []resource.TestStep{
			{
				Config: testAccSpaceSecretConfig(h, `key   = "API_KEY"
  value = "s3cret"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo/API_KEY"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "key", "API_KEY"),
					resource.TestCheckResourceAttr(name, "value", "s3cret"),
					resource.TestCheckResourceAttr(name, "description", ""),
					testAccCheckSpaceSecret(h, "API_KEY", &fakeKey{Value: "s3cret"}),
				),
			},
			{
				// The Hub never gives the value of a secret back.
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"},
			},
			{
				// The value and the description change in place.
				Config: testAccSpaceSecretConfig(h, `key         = "API_KEY"
  value       = "0ther"
  description = "what it is for"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "value", "0ther"),
					resource.TestCheckResourceAttr(name, "description", "what it is for"),
					testAccCheckSpaceSecret(h, "API_KEY", &fakeKey{Value: "0ther", Description: "what it is for"}),
				),
			},
			{
				// Another key is another secret: the old one is deleted.
				Config: testAccSpaceSecretConfig(h, `key   = "OTHER"
  value = "0ther"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSpaceSecret(h, "API_KEY", nil),
					testAccCheckSpaceSecret(h, "OTHER", &fakeKey{Value: "0ther"}),
				),
			},
			{
				// Deleted outside of the configuration: it is created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.keys["alice/demo/secrets"], "OTHER")
				},
				Config: testAccSpaceSecretConfig(h, `key   = "OTHER"
  value = "0ther"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
				},
				Check: testAccCheckSpaceSecret(h, "OTHER", &fakeKey{Value: "0ther"}),
			},
		},
	})
}

// A secret follows the Space of a huggingface_repo.
func TestAccSpaceSecretResource_ofARepo(t *testing.T) {
	h := newFakeHub(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_repo" "space" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}

resource "huggingface_space_secret" "test" {
  repo_id = huggingface_repo.space.repo_id
  key     = "API_KEY"
  value   = "s3cret"
}
`,
			Check: testAccCheckSpaceSecret(h, "API_KEY", &fakeKey{Value: "s3cret"}),
		}},
	})
}

func TestAccSpaceSecretResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	h.addSpace("acme/app")
	cases := map[string]struct {
		config string
		want   string
	}{
		"key starting with a digit": {`repo_id = "acme/app"
  key     = "1ST"
  value   = "x"`, `Invalid Attribute Value Match`},
		"space without a namespace": {`repo_id = "demo"
  key     = "API_KEY"
  value   = "x"`, `Invalid Attribute Value Match`},
		"space that does not exist": {`repo_id = "acme/nope"
  key     = "API_KEY"
  value   = "x"`, `Unable to set the secret API_KEY`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_space_secret" "test" {
  ` + tc.config + `
}
`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
