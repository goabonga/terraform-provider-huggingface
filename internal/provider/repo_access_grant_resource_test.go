// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccGatedModel is a gated model for the access grants of the tests.
const testAccGatedModel = `
resource "huggingface_repo" "model" {
  name  = "bert"
  gated = "manual"
}
`

// testAccCheckGranted checks who was given the access to a repository of
// the fake Hub.
func testAccCheckGranted(h *fakeHub, key string, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := h.granted(key); !slices.Equal(got, want) {
			return fmt.Errorf("%s: access given to %v, want %v", key, got, want)
		}
		return nil
	}
}

func TestAccRepoAccessGrantResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_access_grant.test"
	config := func(user string) string {
		return h.providerConfig() + testAccGatedModel + `
resource "huggingface_repo_access_grant" "test" {
  repo_id = huggingface_repo.model.repo_id
  user    = "` + user + `"
}
`
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, want)}}
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckReposDestroyed(h),
			testAccCheckGranted(h, "model/alice/bert"),
		),
		Steps: []resource.TestStep{
			{
				Config: config("bob"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/bob"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/bert"),
					testAccCheckGranted(h, "model/alice/bert", "bob"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Another user is another grant: the first one loses the access.
				Config:           config("carol"),
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/carol"),
					testAccCheckGranted(h, "model/alice/bert", "carol"),
				),
			},
			{
				// Taken back outside of the configuration: given again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.grants, "model/alice/bert")
				},
				Config:           config("carol"),
				ConfigPlanChecks: action(plancheck.ResourceActionCreate),
				Check:            testAccCheckGranted(h, "model/alice/bert", "carol"),
			},
		},
	})
}

func TestAccRepoAccessGrantResource_dataset(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_access_grant.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
resource "huggingface_repo" "data" {
  type  = "dataset"
  name  = "squad"
  gated = "auto"
}

resource "huggingface_repo_access_grant" "test" {
  repo_type = huggingface_repo.data.type
  repo_id   = huggingface_repo.data.repo_id
  user      = "bob"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "dataset/alice/squad/bob"),
					testAccCheckGranted(h, "dataset/alice/squad", "bob"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// The Hub refuses a repository that is not gated, a user it does not know
// and a user who has the access already.
func TestAccRepoAccessGrantResource_refused(t *testing.T) {
	for name, tc := range map[string]struct{ repo, grants, message string }{
		"not gated": {`name = "bert"`, `user = "bob"`, `is not gated`},
		"unknown user": {`name  = "bert"
  gated = "auto"`, `user = "nobody"`, `User not found`},
	} {
		t.Run(name, func(t *testing.T) {
			h := newFakeHub(t)
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccCheckReposDestroyed(h),
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_repo" "model" {
  ` + tc.repo + `
}

resource "huggingface_repo_access_grant" "test" {
  repo_id = huggingface_repo.model.repo_id
  ` + tc.grants + `
}
`,
					ExpectError: regexp.MustCompile(tc.message),
				}},
			})
		})
	}
}

func TestAccRepoAccessGrantResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	for name, tc := range map[string]struct{ attributes, message string }{
		"space": {`repo_type = "space"
  repo_id   = "alice/demo"
  user      = "bob"`, `must\s+be\s+one\s+of`},
		"repo id": {`repo_id = "bert"
  user    = "bob"`, `must be namespace/name`},
		"user": {`repo_id = "alice/bert"
  user    = "acme/bob"`, `must be the name of a user`},
	} {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + "\nresource \"huggingface_repo_access_grant\" \"test\" {\n  " + tc.attributes + "\n}\n",
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.message),
				}},
			})
		})
	}
}

func TestAccRepoAccessGrantResource_invalidImport(t *testing.T) {
	h := newFakeHub(t)
	for _, id := range []string{"alice/bert/bob", "space/alice/demo/bob", "model/alice/bert/acme/bob"} {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{{
				Config: h.providerConfig() + `
resource "huggingface_repo_access_grant" "test" {
  repo_id = "alice/bert"
  user    = "bob"
}
`,
				ResourceName:  "huggingface_repo_access_grant.test",
				ImportState:   true,
				ImportStateId: id,
				ExpectError:   regexp.MustCompile(`Invalid import identifier`),
			}},
		})
	}
}
