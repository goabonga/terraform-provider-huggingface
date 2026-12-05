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

func TestParseSpaceKeyID(t *testing.T) {
	repoID, key, err := parseSpaceKeyID("alice/demo/MODEL_ID")
	if err != nil {
		t.Fatal(err)
	}
	if repoID != "alice/demo" || key != "MODEL_ID" {
		t.Errorf("got %q and %q", repoID, key)
	}
	for _, id := range []string{"", "MODEL_ID", "alice/MODEL_ID", "alice/demo/", "alice/demo/1X", "a/b/c/KEY", "alice/de mo/KEY"} {
		if _, _, err := parseSpaceKeyID(id); err == nil {
			t.Errorf("parseSpaceKeyID(%q): no error", id)
		}
	}
}

// testAccCheckSpaceVariable checks a variable of the Space alice/demo of the fake
// Hub; nil means it must not exist.
func testAccCheckSpaceVariable(h *fakeHub, key string, want *fakeKey) resource.TestCheckFunc {
	return func(*terraform.State) error {
		const repoID = "alice/demo"
		got := h.key(repoID, "variables", key)
		switch {
		case want == nil && got != nil:
			return errors.New("the variable " + key + " is left on " + repoID)
		case want != nil && got == nil:
			return errors.New("the variable " + key + " is not on " + repoID)
		case want != nil && *got != *want:
			return errors.New("the variable " + key + " is not what the configuration describes")
		}
		return nil
	}
}

func testAccSpaceVariableConfig(h *fakeHub, attributes string) string {
	return h.providerConfig() + `
resource "huggingface_space_variable" "test" {
  repo_id = "alice/demo"
  ` + attributes + `
}
`
}

func TestAccSpaceVariableResource_basic(t *testing.T) {
	h := newFakeHub(t)
	h.addSpace("alice/demo")
	const name = "huggingface_space_variable.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSpaceVariable(h, "MODEL_ID", nil),
		Steps: []resource.TestStep{
			{
				Config: testAccSpaceVariableConfig(h, `key   = "MODEL_ID"
  value = "bert"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "alice/demo/MODEL_ID"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/demo"),
					resource.TestCheckResourceAttr(name, "key", "MODEL_ID"),
					resource.TestCheckResourceAttr(name, "value", "bert"),
					resource.TestCheckResourceAttr(name, "description", ""),
					testAccCheckSpaceVariable(h, "MODEL_ID", &fakeKey{Value: "bert"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The value and the description change in place.
				Config: testAccSpaceVariableConfig(h, `key         = "MODEL_ID"
  value       = "roberta"
  description = "what it is for"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "value", "roberta"),
					resource.TestCheckResourceAttr(name, "description", "what it is for"),
					testAccCheckSpaceVariable(h, "MODEL_ID", &fakeKey{Value: "roberta", Description: "what it is for"}),
				),
			},
			{
				// Another key is another variable: the old one is deleted.
				Config: testAccSpaceVariableConfig(h, `key   = "OTHER"
  value = "roberta"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSpaceVariable(h, "MODEL_ID", nil),
					testAccCheckSpaceVariable(h, "OTHER", &fakeKey{Value: "roberta"}),
				),
			},
			{
				// Deleted outside of the configuration: it is created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.keys["alice/demo/variables"], "OTHER")
				},
				Config: testAccSpaceVariableConfig(h, `key   = "OTHER"
  value = "roberta"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
				},
				Check: testAccCheckSpaceVariable(h, "OTHER", &fakeKey{Value: "roberta"}),
			},
		},
	})
}

// A variable follows the Space of a huggingface_repo.
func TestAccSpaceVariableResource_ofARepo(t *testing.T) {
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

resource "huggingface_space_variable" "test" {
  repo_id = huggingface_repo.space.repo_id
  key     = "MODEL_ID"
  value   = "bert"
}
`,
			Check: testAccCheckSpaceVariable(h, "MODEL_ID", &fakeKey{Value: "bert"}),
		}},
	})
}

func TestAccSpaceVariableResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	h.addSpace("alice/demo")
	cases := map[string]struct {
		config string
		want   string
	}{
		"key starting with a digit": {`repo_id = "alice/demo"
  key     = "1ST"
  value   = "x"`, `Invalid Attribute Value Match`},
		"space without a namespace": {`repo_id = "demo"
  key     = "MODEL_ID"
  value   = "x"`, `Invalid Attribute Value Match`},
		"space that does not exist": {`repo_id = "alice/nope"
  key     = "MODEL_ID"
  value   = "x"`, `Unable to set the variable MODEL_ID`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_space_variable" "test" {
  ` + tc.config + `
}
`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
