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

// testAccCheckTags compares the tags of the model alice/bert with the
// wanted names.
func testAccCheckTags(h *fakeHub, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		tags := h.gitRefs().Tags
		if len(tags) != len(want) {
			return fmt.Errorf("tags: got %v, want %v", tags, want)
		}
		for _, name := range want {
			if tags[name] == "" {
				return fmt.Errorf("tags: got %v, want %v", tags, want)
			}
		}
		return nil
	}
}

func TestAccRepoTagResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_tag.test"
	config := func(attributes string) string {
		return h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_tag" "test" {
  repo_id = huggingface_repo.model.repo_id
  ` + attributes + `
}
`
	}
	replace := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
		},
	}
	atMain := func(want bool) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrWith(name, "target_commit", func(commit string) error {
			if main := h.gitRefs().Branches["main"]; (commit == main) != want {
				return fmt.Errorf("got %q, main is at %q", commit, main)
			}
			return nil
		})
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				// Without a revision, the tag marks the default branch.
				Config: config(`name    = "v1.0"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/v1.0"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "revision", "main"),
					atMain(true),
					testAccCheckTags(h, "v1.0"),
				),
			},
			{
				// The Hub does not keep what the tag was made from.
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"revision", "message"},
			},
			{
				// The default branch moves: the tag does not.
				PreConfig: func() { h.pushTo("main") },
				Config:    config(`name    = "v1.0"`),
				Check:     atMain(false),
			},
			{
				// A message makes another tag, an object of its own.
				Config: config(`name     = "v1.0"
  revision = "main"
  message  = "First release"`),
				ConfigPlanChecks: replace,
				Check: resource.ComposeAggregateTestCheckFunc(
					atMain(false),
					testAccCheckTags(h, "v1.0"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"revision", "message"},
			},
			{
				// Another name is another tag.
				Config: config(`name     = "release/v2"
  revision = "main"`),
				ConfigPlanChecks: replace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/release/v2"),
					atMain(true),
					testAccCheckTags(h, "release/v2"),
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.refs[fakeRefsRepo].Tags, "release/v2")
				},
				Config: config(`name     = "release/v2"
  revision = "main"`),
				Check: testAccCheckTags(h, "release/v2"),
			},
			{
				Config: h.providerConfig() + testAccRefModel,
				Check:  testAccCheckTags(h),
			},
		},
	})
}

// After an import the state knows neither the revision nor the message:
// the configuration says them without replacing the tag.
func TestAccRepoTagResource_imported(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_tag.test"
	h.repos[fakeRefsRepo] = &fakeRepo{Type: "model", ID: "alice/bert"}
	h.refsOf(fakeRefsRepo).Tags["v1.0"] = "00000000000000000000000000000000000000aa"
	config := h.providerConfig() + `
resource "huggingface_repo_tag" "test" {
  repo_id  = "alice/bert"
  name     = "v1.0"
  revision = "main"
  message  = "First release"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "model/alice/bert/v1.0",
				ImportStatePersist: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "message", "First release"),
					resource.TestCheckResourceAttr(name, "target_commit", "00000000000000000000000000000000000000aa"),
				),
			},
		},
	})
}

func TestAccRepoTagResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"not a repository": {`repo_id = "bert"
  name    = "v1.0"`, `Invalid Attribute Value Match`},
		"unknown revision": {`repo_id  = huggingface_repo.model.repo_id
  name     = "v1.0"
  revision = "nope"`, `Unable to create the tag v1.0 of the model alice/bert`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + testAccRefModel + "\nresource \"huggingface_repo_tag\" \"test\" {\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
