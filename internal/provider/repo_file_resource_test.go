// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestParseRepoFileID(t *testing.T) {
	valid := map[string][3]string{
		"model/alice/bert/main:README.md":            {"model/alice/bert", "main", "README.md"},
		"space/acme/app/feature/one:src/app.py":      {"space/acme/app", "feature/one", "src/app.py"},
		"dataset/acme/reviews/main:data/a:b/c.jsonl": {"dataset/acme/reviews", "main", "data/a:b/c.jsonl"},
	}
	for id, want := range valid {
		repo, branch, file, ok := parseRepoFileID(id)
		if !ok || repo.Type+"/"+repo.ID() != want[0] || branch != want[1] || file != want[2] {
			t.Errorf("%q: got %+v %q %q %v", id, repo, branch, file, ok)
		}
		if got := repoFileID(repo, branch, file); got != id {
			t.Errorf("%q: written back as %q", id, got)
		}
	}
	for _, id := range []string{
		"", "model/alice/bert/main", "model/alice/bert/main:", "model/alice/bert:README.md", "alice/bert/main:README.md",
		"model/alice/bert/main:/README.md", "model/alice/bert/main:docs//notes.md", "model/alice/bert/main:../notes.md",
		"model/alice/bert/main:docs/",
	} {
		if _, _, _, ok := parseRepoFileID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}

// testAccCheckFile compares a file of the default branch of the model
// alice/bert with the wanted content; nil is no file.
func testAccCheckFile(h *fakeHub, path string, want *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, ok := h.file(path)
		switch {
		case want == nil && ok:
			return fmt.Errorf("%s is on the hub: %q", path, got)
		case want != nil && (!ok || got != *want):
			return fmt.Errorf("%s: got %q (%v), want %q", path, got, ok, *want)
		}
		return nil
	}
}

func TestAccRepoFileResource_basic(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_file.test"
	config := func(attributes string) string {
		return h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_file" "test" {
  repo_id = huggingface_repo.model.repo_id
  ` + attributes + `
}
`
	}
	first, second, pushed := "# Bert\n", "# Bert\n\nA model.\n", "# Pushed\n"
	// The commits of the default branch, to tell when one was made.
	var before string
	committed := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			after := h.gitRefs().Branches["main"]
			if (after != before) != want {
				return fmt.Errorf("main went from %s to %s", before, after)
			}
			return nil
		}
	}
	remember := func() { before = h.gitRefs().Branches["main"] }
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
				Config: config(`path    = "README.md"
  content = "# Bert\n"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/main:README.md"),
					resource.TestCheckResourceAttr(name, "repo_type", "model"),
					resource.TestCheckResourceAttr(name, "branch", "main"),
					resource.TestCheckResourceAttr(name, "blob_id", "7d1aa50f7809dfbe8e6c4ced07d7d9de5abcae97"),
					testAccCheckFile(h, "README.md", &first),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Another content is a commit, in place.
				PreConfig: remember,
				Config: config(`path    = "README.md"
  content = "# Bert\n\nA model.\n"`),
				ConfigPlanChecks: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckFile(h, "README.md", &second),
					committed(true),
				),
			},
			{
				// Another message alone commits nothing.
				PreConfig: remember,
				Config: config(`path           = "README.md"
  content        = "# Bert\n\nA model.\n"
  commit_message = "Describe the model"`),
				ConfigPlanChecks: update,
				Check:            committed(false),
			},
			{
				// Changed by a push: the content of the configuration is
				// committed again.
				PreConfig: func() { h.putFile("README.md", pushed) },
				Config: config(`path           = "README.md"
  content        = "# Bert\n\nA model.\n"
  commit_message = "Describe the model"`),
				ConfigPlanChecks: update,
				Check:            testAccCheckFile(h, "README.md", &second),
			},
			{
				// Another path is another file: the first one is deleted.
				Config: config(`path    = "docs/notes.md"
  content = "# Bert\n"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "model/alice/bert/main:docs/notes.md"),
					testAccCheckFile(h, "docs/notes.md", &first),
					testAccCheckFile(h, "README.md", nil),
				),
			},
			{
				// Deleted by a push: committed again.
				PreConfig: func() {
					h.mu.Lock()
					defer h.mu.Unlock()
					delete(h.files[fakeRefsRepo+"@main"], "docs/notes.md")
				},
				Config: config(`path    = "docs/notes.md"
  content = "# Bert\n"`),
				Check: testAccCheckFile(h, "docs/notes.md", &first),
			},
			{
				// Without the resource, the file is deleted.
				Config: h.providerConfig() + testAccRefModel,
				Check:  testAccCheckFile(h, "docs/notes.md", nil),
			},
		},
	})
}

// A file of another branch, which the configuration creates.
func TestAccRepoFileResource_ofABranch(t *testing.T) {
	h := newFakeHub(t)
	const name = "huggingface_repo_file.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckReposDestroyed(h),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + testAccRefModel + `
resource "huggingface_repo_branch" "dev" {
  repo_id = huggingface_repo.model.repo_id
  name    = "dev"
}

resource "huggingface_repo_file" "test" {
  repo_id = huggingface_repo_branch.dev.repo_id
  branch  = huggingface_repo_branch.dev.name
  path    = "config.json"
  content = jsonencode({ hidden_size = 768 })
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "id", "model/alice/bert/dev:config.json"),
				resource.TestCheckResourceAttr(name, "content", `{"hidden_size":768}`),
				testAccCheckFile(h, "config.json", nil),
				func(*terraform.State) error {
					h.mu.Lock()
					defer h.mu.Unlock()
					if got := h.files[fakeRefsRepo+"@dev"]["config.json"]; got != `{"hidden_size":768}` {
						return fmt.Errorf("config.json of dev: got %q", got)
					}
					return nil
				},
			),
		}},
	})
}

func TestAccRepoFileResource_invalid(t *testing.T) {
	h := newFakeHub(t)
	cases := map[string]struct {
		attributes string
		want       string
	}{
		"absolute path": {`repo_id = huggingface_repo.model.repo_id
  path    = "/README.md"
  content = "x"`, `Invalid Attribute Value`},
		"path out of the repository": {`repo_id = huggingface_repo.model.repo_id
  path    = "../README.md"
  content = "x"`, `Invalid Attribute Value`},
		"branch with a colon": {`repo_id = huggingface_repo.model.repo_id
  branch  = "a:b"
  path    = "README.md"
  content = "x"`, `Invalid Attribute Value Match`},
		"unknown branch": {`repo_id = huggingface_repo.model.repo_id
  branch  = "nope"
  path    = "README.md"
  content = "x"`, `Unable to commit README.md to the branch nope of the model alice/bert`},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      h.providerConfig() + testAccRefModel + "\nresource \"huggingface_repo_file\" \"test\" {\n  " + tc.attributes + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

// A file stored with Git LFS cannot be imported: its content is not text.
func TestAccRepoFileResource_lfs(t *testing.T) {
	h := newFakeHub(t)
	h.repos[fakeRefsRepo] = &fakeRepo{Type: "model", ID: "alice/bert"}
	h.putFile("model.bin", fakeLFS)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + `
resource "huggingface_repo_file" "test" {
  repo_id = "alice/bert"
  path    = "model.bin"
  content = "x"
}
`,
			ResourceName:  "huggingface_repo_file.test",
			ImportState:   true,
			ImportStateId: "model/alice/bert/main:model.bin",
			ExpectError:   regexp.MustCompile(`Unable to read model.bin on the branch main of the model alice/bert`),
		}},
	})
}

// The CLI creates the files of a repository at the same time: their
// commits must reach the Hub one after the other.
func TestAccRepoFileResource_severalFiles(t *testing.T) {
	h := newFakeHub(t)
	files := []string{"README.md", "app.py", "requirements.txt", "text.py"}
	committed := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			for _, path := range files {
				if _, ok := h.file(path); ok != want {
					return fmt.Errorf("%s: committed is %t, want %t", path, ok, want)
				}
			}
			return nil
		}
	}
	// One resource per file: the testing framework has no for_each.
	var config strings.Builder
	for i, path := range files {
		fmt.Fprintf(&config, `
resource "huggingface_repo_file" "file%d" {
  repo_id = huggingface_repo.model.repo_id
  path    = %q
  content = "content of %s"
}
`, i, path, path)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             committed(false),
		Steps: []resource.TestStep{{
			Config: h.providerConfig() + testAccRefModel + config.String(),
			Check:  committed(true),
		}},
	})
}
