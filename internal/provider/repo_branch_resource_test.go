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

func TestParseGitRefID(t *testing.T) {
	valid := map[string][2]string{
		"model/alice/bert/dev":            {"model/alice/bert", "dev"},
		"space/acme/app/feature/one":      {"space/acme/app", "feature/one"},
		"dataset/acme/reviews/release/v1": {"dataset/acme/reviews", "release/v1"},
	}
	for id, want := range valid {
		repo, name, ok := parseGitRefID(id)
		if !ok || repo.Type+"/"+repo.ID() != want[0] || name != want[1] {
			t.Errorf("%q: got %+v %q %v", id, repo, name, ok)
		}
		if got := gitRefID(repo, name); got != id {
			t.Errorf("%q: written back as %q", id, got)
		}
	}
	for _, id := range []string{"", "alice/bert/dev", "model/alice/bert", "model/alice/bert/", "repo/alice/bert/dev", "model//bert/dev"} {
		if _, _, ok := parseGitRefID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckBranches compares the branches of the model alice/bert, the
// default one aside, with what is wanted: each name with the branch or the
// tag it is at.
func testAccCheckBranches(h *fakeHub, want map[string]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		refs := h.gitRefs()
		if len(refs.Branches) != len(want)+1 {
			return fmt.Errorf("branches: got %v, want main and %v", refs.Branches, want)
		}
		for name, at := range want {
			commit, known := refs.Branches[at]
			if !known {
				commit = refs.Tags[at]
			}
			if refs.Branches[name] == "" || refs.Branches[name] != commit {
				return fmt.Errorf("branch %s: got %q, want %q, where %s is", name, refs.Branches[name], commit, at)
			}
		}
		return nil
	}
}

const testAccRefModel = `
resource "huggingface_repo" "model" {
  name = "bert"
}
`

func TestAccRepoBranchResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_branch.test"
	config := func(attributes string) string {
		return h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_branch" "test" {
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
	var pushed string
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: config(`name    = "dev"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/dev"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "starting_point", "main"),
					resource.TestCheckResourceAttrWith(name, "target_commit", func(commit string) error {
						if main := h.gitRefs().Branches["main"]; commit != main {
							return fmt.Errorf("got %q, want the commit of main %q", commit, main)
						}
						return nil
					}),
					testAccCheckBranches(h, map[string]string{"dev": "main"}),
				),
			},
			{
				// The Hub does not keep what the branch was made from.
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"starting_point"},
			},
			{
				// A push moves the branch: it is read, nothing is to change.
				PreConfig: func() { pushed = h.pushTo("dev") },
				Config:    config(`name    = "dev"`),
				Check: resource.TestCheckResourceAttrWith(name, "target_commit", func(commit string) error {
					if commit != pushed {
						return fmt.Errorf("got %q, want the pushed commit %q", commit, pushed)
					}
					return nil
				}),
			},
			{
				// Another name, with a slash, is another branch.
				Config: config(`name           = "feature/one"
  starting_point = "main"`),
				ConfigPlanChecks: replace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/feature/one"),
					testAccCheckBranches(h, map[string]string{"feature/one": "main"}),
				),
			},
			{
				// Deleted outside of the configuration: created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.refs[fakeRefsRepo].Branches, "feature/one")
				},
				Config: config(`name           = "feature/one"
  starting_point = "main"`),
				Check: testAccCheckBranches(h, map[string]string{"feature/one": "main"}),
			},
			{
				// Without the resource, only the default branch is left.
				Config: h.providerConfig() + testAccRefModel,
				Check:  testAccCheckBranches(h, nil),
			},
		},
	})
}

// After an import the state does not know where the branch started from:
// the configuration says it without replacing the branch.
func TestAccRepoBranchResource_imported(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_branch.test"
	h.repos[fakeRefsRepo] = &fakeRepo{Type: "model", ID: "alice/bert"}
	h.pushTo("dev")
	config := h.providerConfig() + `
resource "huggingface_repo_branch" "test" {
  repo_id        = "alice/bert"
  name           = "dev"
  starting_point = "v0"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "model/alice/bert/dev",
				ImportStatePersist: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(name, "starting_point", "v0"),
			},
		},
	})
}

func TestAccRepoBranchResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"not a repository": {`repo_id = "bert"
  name    = "dev"`, `Invalid Attribute Value Match`},
		"unknown kind": {`repo_id   = huggingface_repo.model.repo_id
  repo_type = "repo"
  name      = "dev"`, `Invalid Attribute Value Match`},
		"unknown starting point": {`repo_id        = huggingface_repo.model.repo_id
  name           = "dev"
  starting_point = "nope"`, `Unable to create the branch dev of the model alice/bert`},
		"the default branch": {`repo_id = huggingface_repo.model.repo_id
  name    = "main"`, `Unable to create the branch main of the model alice/bert`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + testAccRefModel + "\nresource \"huggingface_repo_branch\" \"test\" {\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
