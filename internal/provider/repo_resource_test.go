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

// A kernel is a repository like the others: it has branches, tags and
// files.
func TestAccRepoResource_kernel(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{
			{
				Config: h.providerConfig() + `
resource "huggingface_repo" "test" {
  type    = "kernel"
  name    = "attention"
  private = true
}

resource "huggingface_repo_branch" "dev" {
  repo_type = huggingface_repo.test.type
  repo_id   = huggingface_repo.test.repo_id
  name      = "dev"
}

resource "huggingface_repo_file" "readme" {
  repo_type = huggingface_repo.test.type
  repo_id   = huggingface_repo.test.repo_id
  path      = "README.md"
  content   = "# attention"
}

data "huggingface_repo" "test" {
  type      = "kernel"
  namespace = huggingface_repo.test.namespace
  name      = huggingface_repo.test.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "kernel/alice/attention"),
					resource.TestCheckResourceAttr(name, "repo_id", "alice/attention"),
					resource.TestCheckResourceAttr(name, "url", h.URL+"/kernels/alice/attention"),
					resource.TestCheckNoResourceAttr(name, "sdk"),
					resource.TestCheckResourceAttr("data.huggingface_repo.test", "id", "kernel/alice/attention"),
					resource.TestCheckResourceAttr("data.huggingface_repo.test", "private", "true"),
					testAccCheckRepo(h, "kernel/alice/attention", fakeRepo{Type: "kernel", ID: "alice/attention", Private: true}),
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
		"kernel with sdk": {`type = "kernel"
  name = "attention"
  sdk  = "docker"`, `Unexpected SDK`},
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
