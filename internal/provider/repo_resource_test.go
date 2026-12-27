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

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

func TestParseRepoImportID(t *testing.T) {
	ref, err := parseRepoImportID("space/alice/demo")
	if err != nil {
		t.Fatal(err)
	}
	if ref != (client.RepoRef{Type: "space", Namespace: "alice", Name: "demo"}) {
		t.Errorf("got %+v", ref)
	}
	if got := repoImportID(ref); got != "space/alice/demo" {
		t.Errorf("round trip: got %q", got)
	}
	for _, id := range []string{"", "alice/demo", "spaces/alice/demo", "space/alice/", "space//demo", "space/alice/demo/x"} {
		if _, err := parseRepoImportID(id); err == nil {
			t.Errorf("parseRepoImportID(%q): no error", id)
		}
	}
}

// testAccCheckReposDestroyed checks that the test left no repository.
func testAccCheckReposDestroyed(h *fakeHub) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if n := h.count(); n != 0 {
			return errors.New("repositories are left on the hub")
		}
		return nil
	}
}

// testAccCheckRepo checks a repository of the fake Hub.
func testAccCheckRepo(h *fakeHub, key string, want fakeRepo) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := h.repo(key)
		if got == nil {
			return errors.New(key + " is not on the hub")
		}
		if *got != want {
			return errors.New(key + " is not what the configuration describes")
		}
		return nil
	}
}

func TestAccRepoResource_model(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  name = "bert"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert"),
					resource.TestCheckResourceAttr(name, "type", "model"),
					resource.TestCheckResourceAttr(name, "namespace", "alice"),
					resource.TestCheckResourceAttr(name, "name", "bert"),
					resource.TestCheckResourceAttr(name, "private", "false"),
					resource.TestCheckNoResourceAttr(name, "sdk"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/bert"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/alice/bert"),
					testAccCheckRepo(h, "model/alice/bert", fakeRepo{Type: "model", ID: "alice/bert"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The visibility changes in place.
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  name    = "bert"
  private = true
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "private", "true"),
					testAccCheckRepo(h, "model/alice/bert", fakeRepo{Type: "model", ID: "alice/bert", Private: true}),
				),
			},
			{
				// A new name and a new namespace move the repository.
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  namespace = "acme"
  name      = "roberta"
  private   = true
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/acme/roberta"),
					resource.TestCheckResourceAttr(name, "repo_id", "acme/roberta"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/acme/roberta"),
					testAccCheckRepo(h, "model/acme/roberta", fakeRepo{Type: "model", ID: "acme/roberta", Private: true}),
				),
			},
			{
				// Another kind is another repository.
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  type      = "dataset"
  namespace = "acme"
  name      = "roberta"
  private   = true
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "url", h.URL+"/datasets/acme/roberta"),
					testAccCheckRepo(h, "dataset/acme/roberta", fakeRepo{Type: "dataset", ID: "acme/roberta", Private: true}),
				),
			},
		},
	})
}

func TestAccRepoResource_gated(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	config := func(attributes string) string {
		return h.providerConfig() + `
resource "huggingface_repo" "test" {
  name = "bert"
  ` + attributes + `
}
`
	}
	onHub := func(gated string) resource.TestCheckFunc {
		return testAccCheckRepo(h, "model/alice/bert", fakeRepo{Type: "model", ID: "alice/bert", Gated: gated})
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
				Config: config(`gated = "auto"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "gated", "auto"),
					onHub("auto"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           config(`gated = "manual"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "gated", "manual"),
					onHub("manual"),
				),
			},
			{
				// Someone opened the repository outside the configuration.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["model/alice/bert"].Gated = ""
				},
				Config:           config(`gated = "manual"`),
				ConfigPlanChecks: update,
				Check:            onHub("manual"),
			},
			{
				// The gating stays when the configuration stops managing it.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "gated", "manual"),
					onHub("manual"),
				),
			},
			{
				Config:           config(`gated = "none"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "gated", "none"),
					onHub(""),
				),
			},
		},
	})
}

func TestAccRepoResource_discussionsDisabled(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	config := func(attributes string) string {
		return h.providerConfig() + `
resource "huggingface_repo" "test" {
  type = "dataset"
  name = "reviews"
  ` + attributes + `
}
`
	}
	onHub := func(disabled bool) resource.TestCheckFunc {
		return testAccCheckRepo(h, "dataset/alice/reviews", fakeRepo{
			Type: "dataset", ID: "alice/reviews", DiscussionsDisabled: disabled,
		})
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
				Config: config(`discussions_disabled = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "discussions_disabled", "true"),
					onHub(true),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Someone enabled the discussions outside the configuration.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["dataset/alice/reviews"].DiscussionsDisabled = false
				},
				Config:           config(`discussions_disabled = true`),
				ConfigPlanChecks: update,
				Check:            onHub(true),
			},
			{
				// The discussions stay disabled when the configuration stops
				// managing them, even when something else changes.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: onHub(true),
			},
			{
				Config:           config("private = true"),
				ConfigPlanChecks: update,
				Check: testAccCheckRepo(h, "dataset/alice/reviews", fakeRepo{
					Type: "dataset", ID: "alice/reviews", Private: true, DiscussionsDisabled: true,
				}),
			},
			{
				Config:           config("discussions_disabled = false"),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "discussions_disabled", "false"),
					onHub(false),
				),
			},
		},
	})
}

// A token that may not read the discussions still manages the rest of the
// repository, and reads it.
func TestAccRepoResource_discussionsRefused(t *testing.T) {
	h := newFakeHub(t)
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_repo\" \"test\" {\n  name = \"bert\"\n" + attributes + "}\n"
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{Config: config("")},
			{
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["model/alice/bert"].DiscussionsRefused = true
				},
				Config: config("  private = true\n") + `
data "huggingface_repo" "test" {
  namespace = huggingface_repo.test.namespace
  name      = huggingface_repo.test.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("huggingface_repo.test", "discussions_disabled", "false"),
					resource.TestCheckNoResourceAttr("data.huggingface_repo.test", "discussions_disabled"),
					testAccCheckRepo(h, "model/alice/bert", fakeRepo{
						Type: "model", ID: "alice/bert", Private: true, DiscussionsRefused: true,
					}),
				),
			},
		},
	})
}

// A repository gated on the Hub stays gated when the configuration does not
// say how it is, even when something else changes.
func TestAccRepoResource_gatedOnTheHub(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	config := func(attributes string) string {
		return h.providerConfig() + "\nresource \"huggingface_repo\" \"test\" {\n  name = \"bert\"\n" + attributes + "}\n"
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check:  resource.TestCheckResourceAttr(name, "gated", "none"),
			},
			{
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.repos["model/alice/bert"].Gated = "manual"
				},
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttr(name, "gated", "manual"),
			},
			{
				Config: config("  private = true\n"),
				Check: testAccCheckRepo(h, "model/alice/bert",
					fakeRepo{Type: "model", ID: "alice/bert", Private: true, Gated: "manual"}),
			},
		},
	})
}

func TestAccRepoResource_space(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  type = "space"
  name = "demo"
  sdk  = "gradio"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "space/alice/demo"),
					resource.TestCheckResourceAttr(name, "sdk", "gradio"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/spaces/alice/demo"),
					testAccCheckRepo(h, "space/alice/demo", fakeRepo{Type: "space", ID: "alice/demo", SDK: "gradio"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  type = "space"
  name = "demo"
  sdk  = "docker"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: testAccCheckRepo(h, "space/alice/demo", fakeRepo{Type: "space", ID: "alice/demo", SDK: "docker"}),
			},
		},
	})
}

func TestAccRepoResource_goneFromTheHub(t *testing.T) {
	h := newFakeHub(t)
	config := h.providerConfig() + `
resource "huggingface_repo" "test" {
  name = "bert"
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{Config: config},
			{
				// Deleted outside of the configuration: it is created again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.repos, "model/alice/bert")
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("huggingface_repo.test", plancheck.ResourceActionCreate),
					},
				},
				Check: testAccCheckRepo(h, "model/alice/bert", fakeRepo{Type: "model", ID: "alice/bert"}),
			},
		},
	})
}

func TestAccRepoResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		config string
		want   string
	}{
		"space without sdk": {`type = "space"
  name = "demo"`, `Missing SDK`},
		"model with sdk": {`name = "bert"
  sdk  = "gradio"`, `Unexpected SDK`},
		"unknown type": {`type = "notebook"
  name = "demo"`, `Invalid Attribute Value Match`},
		"unknown sdk": {`type = "space"
  name = "demo"
  sdk  = "streamlit"`, `Invalid Attribute Value Match`},
		"unknown gating": {`name  = "bert"
  gated = "true"`, `Invalid Attribute Value Match`},
		"foreign namespace": {`namespace = "mallory"
  name      = "bert"`, `Unable to create the model mallory/bert`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  ` + tc.config + `
}
`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
	if n := h.count(); n != 0 {
		t.Errorf("%d repositories were created", n)
	}
}
