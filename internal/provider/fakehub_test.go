// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// fakeHub is an in-memory Hub for the acceptance tests: they need neither
// the real Hub nor an account. It knows one user, alice, whose token is
// hf_alice and who may write to the acme organization.
type fakeHub struct {
	*httptest.Server
	mu sync.Mutex
	// committing holds the repositories that are receiving a commit, by
	// the path of their API.
	committing sync.Map
	repos      map[string]*fakeRepo
	// keys holds the variables and the secrets of the Spaces, by
	// namespace/name/setting, then by key.
	keys map[string]map[string]fakeKey
	// webhooks holds the webhooks of alice, by identifier.
	webhooks map[string]*fakeWebhook
	// lastWebhook numbers the webhooks.
	lastWebhook int
	// collections holds the collections, by identifier.
	collections map[string]*fakeCollection
	// lastObject numbers the collections and their items.
	lastObject int
	// refs holds the branches and the tags of the repositories that have
	// some, by type/namespace/name.
	refs map[string]*fakeRefs
	// files holds the files of the branches that have some, by
	// type/namespace/name@branch, then by path.
	files map[string]map[string]string
	// publishers holds the trusted publishers of the repositories that have
	// some, by type/namespace/name.
	publishers map[string][]client.TrustedPublisher
	// buckets holds the buckets, by namespace/name.
	buckets map[string]client.Bucket
	// containers holds the container repositories, by namespace/name.
	containers map[string]client.Container
	// volumes holds the volumes of the Spaces that have some, by
	// namespace/name.
	volumes map[string][]client.SpaceVolume
	// jobs holds the scheduled jobs, deleted ones included.
	jobs []*fakeJob
}

// fakeKey is a variable or a secret of a Space of the fake Hub.
type fakeKey struct {
	Value       string
	Description string
}

// fakeRepo is a repository of the fake Hub.
type fakeRepo struct {
	Type    string
	ID      string
	Private bool
	SDK     string
	// Gated is how the access is gated: auto, manual, or empty.
	Gated string
	// DiscussionsDisabled is whether nobody can open a discussion.
	DiscussionsDisabled bool
	// DiscussionsRefused is whether the token may not list them.
	DiscussionsRefused bool
	// Domain is the custom domain of a Space, or empty.
	Domain string
	// Hardware is the flavor a Space asked for; empty is the free one.
	Hardware string
	// SleepTime is the sleep time of a Space on paid hardware; zero is
	// never. The free hardware always sleeps after 48 hours.
	SleepTime int64
}

const (
	fakeHubToken = "hf_alice"
	fakeHubUser  = "alice"
	fakeHubOrg   = "acme"
)

func newFakeHub(t *testing.T) *fakeHub {
	t.Helper()
	h := &fakeHub{repos: map[string]*fakeRepo{}, keys: map[string]map[string]fakeKey{}, webhooks: map[string]*fakeWebhook{},
		collections: map[string]*fakeCollection{}, refs: map[string]*fakeRefs{},
		files: map[string]map[string]string{}, publishers: map[string][]client.TrustedPublisher{},
		buckets: map[string]client.Bucket{}, containers: map[string]client.Container{},
		volumes: map[string][]client.SpaceVolume{}}
	h.Server = httptest.NewServer(http.HandlerFunc(h.serveOneCommit))
	t.Cleanup(h.Close)
	return h
}

// providerConfig is the provider block that points at the fake Hub.
func (h *fakeHub) providerConfig() string {
	return fmt.Sprintf(`
provider "huggingface" {
  endpoint = %q
  token    = %q
}
`, h.URL, fakeHubToken)
}

// repo returns a copy of a repository, or nil: key is type/namespace/name.
func (h *fakeHub) repo(key string) *fakeRepo {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r, ok := h.repos[key]; ok {
		found := *r
		return &found
	}
	return nil
}

// addSpace puts a Space on the Hub, as if it was created before the test.
func (h *fakeHub) addSpace(repoID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.repos["space/"+repoID] = &fakeRepo{Type: "space", ID: repoID, SDK: "gradio"}
}

// key returns a variable or a secret of a Space, or nil: setting is
// variables or secrets.
func (h *fakeHub) key(repoID, setting, key string) *fakeKey {
	h.mu.Lock()
	defer h.mu.Unlock()
	if k, ok := h.keys[repoID+"/"+setting][key]; ok {
		return &k
	}
	return nil
}

// count is the number of repositories.
func (h *fakeHub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.repos)
}

func (h *fakeHub) fail(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *fakeHub) serve(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.Header.Get("Authorization") != "Bearer "+fakeHubToken {
		h.fail(w, http.StatusUnauthorized, "Invalid username or password.")
		return
	}
	// A commit is JSON lines: the routes that take one read the raw body.
	var raw []byte
	if r.Body != nil {
		raw, _ = io.ReadAll(r.Body)
	}
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	text := func(key string) string {
		s, _ := body[key].(string)
		return s
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, "/api/settings/webhooks"); ok {
		h.serveWebhooks(w, r.Method, strings.Trim(rest, "/"), body)
		return
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, "/api/collections"); ok {
		h.serveCollections(w, r.Method, strings.Trim(rest, "/"), body)
		return
	}
	route := r.Method + " " + r.URL.Path
	switch route {
	case "GET /api/whoami-v2":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"type": "user", "id": "42", "name": fakeHubUser, "fullname": "Alice A.",
			"orgs": []map[string]string{{"name": fakeHubOrg, "fullname": "Acme Inc.", "roleInOrg": "admin"}},
			"auth": map[string]any{"accessToken": map[string]string{"displayName": "ci", "role": "write"}},
		})
		return
	case "POST /api/repos/create":
		kind, namespace := text("type"), text("organization")
		if namespace != fakeHubUser && namespace != fakeHubOrg {
			h.fail(w, http.StatusForbidden, "You don't have the rights to create a "+kind+" under the namespace \""+namespace+"\"")
			return
		}
		if kind == "space" && text("sdk") == "" {
			h.fail(w, http.StatusBadRequest, "\"sdk\" is required")
			return
		}
		key := kind + "/" + namespace + "/" + text("name")
		if _, exists := h.repos[key]; exists {
			h.fail(w, http.StatusConflict, "You already created this "+kind+" repo")
			return
		}
		private, _ := body["private"].(bool)
		h.repos[key] = &fakeRepo{Type: kind, ID: namespace + "/" + text("name"), Private: private, SDK: text("sdk")}
		_ = json.NewEncoder(w).Encode(map[string]string{"name": namespace + "/" + text("name")})
		return
	case "POST /api/repos/move":
		if text("type") == "container" {
			h.moveContainer(w, text("fromRepo"), text("toRepo"))
			return
		}
		from, to := text("type")+"/"+text("fromRepo"), text("type")+"/"+text("toRepo")
		repo, exists := h.repos[from]
		if !exists {
			h.fail(w, http.StatusNotFound, "Repository not found")
			return
		}
		if _, taken := h.repos[to]; taken {
			h.fail(w, http.StatusConflict, "A repository already has this name")
			return
		}
		delete(h.repos, from)
		repo.ID = text("toRepo")
		h.repos[to] = repo
		return
	case "DELETE /api/repos/delete":
		key := text("type") + "/" + text("organization") + "/" + text("name")
		if _, exists := h.repos[key]; !exists {
			h.fail(w, http.StatusNotFound, "Repository not found")
			return
		}
		delete(h.repos, key)
		if text("type") == "space" {
			delete(h.volumes, text("organization")+"/"+text("name"))
		}
		return
	}

	if h.serveFile(w, r) || h.serveBuckets(w, r, raw) || h.serveContainers(w, r, raw) || h.serveJobs(w, r, raw) {
		return
	}

	// /api/{type}s/{namespace}/{name}[/{action}]
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
	if !strings.HasPrefix(r.URL.Path, "/api/") || len(parts) < 3 {
		h.fail(w, http.StatusNotFound, "Not found")
		return
	}
	repo, exists := h.repos[strings.TrimSuffix(parts[0], "s")+"/"+parts[1]+"/"+parts[2]]
	if !exists {
		h.fail(w, http.StatusNotFound, "Repository not found")
		return
	}
	if len(parts) > 3 && (parts[3] == "refs" || parts[3] == "branch" || parts[3] == "tag") {
		h.serveRefs(w, r.Method, strings.TrimSuffix(parts[0], "s")+"/"+parts[1]+"/"+parts[2], parts[3], strings.Join(parts[4:], "/"), body)
		return
	}
	if len(parts) > 4 && parts[3] == "settings" && parts[4] == "trusted-publishers" {
		h.servePublishers(w, r.Method, strings.TrimSuffix(parts[0], "s")+"/"+parts[1]+"/"+parts[2], strings.Join(parts[5:], "/"), raw)
		return
	}
	if len(parts) > 3 && (parts[3] == "paths-info" || parts[3] == "commit") {
		h.serveFiles(w, strings.TrimSuffix(parts[0], "s")+"/"+parts[1]+"/"+parts[2], parts[3], strings.Join(parts[4:], "/"), raw)
		return
	}
	action := strings.Join(parts[3:], "/")
	switch r.Method + " " + action {
	case "GET ":
		answer := map[string]any{"id": repo.ID, "private": repo.Private, "gated": false}
		if repo.Gated != "" {
			answer["gated"] = repo.Gated
		}
		if repo.Type == "space" {
			answer["sdk"] = repo.SDK
			hardware, sleep := "cpu-basic", any(nil)
			if repo.Hardware == "" {
				sleep = 172800
			} else {
				hardware = repo.Hardware
			}
			if repo.SleepTime != 0 {
				sleep = repo.SleepTime
			}
			answer["runtime"] = map[string]any{
				"stage":     "RUNNING",
				"hardware":  map[string]string{"current": hardware, "requested": hardware},
				"gcTimeout": sleep,
			}
			domains := []map[string]string{{"domain": strings.ReplaceAll(repo.ID, "/", "-") + ".hf.space", "stage": "READY"}}
			if repo.Domain != "" {
				domains = append(domains, map[string]string{"domain": repo.Domain, "stage": "PENDING"})
			}
			answer["runtime"].(map[string]any)["domains"] = domains
			if volumes := h.volumes[repo.ID]; len(volumes) > 0 {
				answer["runtime"].(map[string]any)["volumes"] = volumes
			}
		}
		_ = json.NewEncoder(w).Encode(answer)
	case "GET discussions":
		// The Hub only tells that the discussions are disabled by refusing
		// to list them.
		if repo.DiscussionsRefused {
			h.fail(w, http.StatusForbidden, "Forbidden")
			return
		}
		if repo.DiscussionsDisabled {
			h.fail(w, http.StatusForbidden, "Discussions are disabled for this repo")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"discussions": []any{}, "count": 0, "start": 0})
	case "PUT settings":
		if disabled, ok := body["discussionsDisabled"].(bool); ok {
			repo.DiscussionsDisabled = disabled
		}
		if private, ok := body["private"].(bool); ok {
			repo.Private = private
		}
		switch gated := body["gated"].(type) {
		case nil:
		case bool:
			if gated {
				h.fail(w, http.StatusBadRequest, "\"gated\" must be false, auto or manual")
				return
			}
			repo.Gated = ""
		case string:
			repo.Gated = gated
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{"private": repo.Private})
	case "POST hardware", "POST sleeptime":
		if repo.Type != "space" {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		if action == "hardware" {
			repo.Hardware = text("flavor")
			if repo.Hardware == "cpu-basic" {
				repo.Hardware, repo.SleepTime = "", 0
			}
		}
		for _, field := range []string{"sleepTimeSeconds", "seconds"} {
			seconds, ok := body[field].(float64)
			switch {
			case !ok:
			case repo.Hardware == "":
				h.fail(w, http.StatusBadRequest, "Sleep time cannot be set on the free hardware")
				return
			case seconds < 0:
				repo.SleepTime = 0
			default:
				repo.SleepTime = int64(seconds)
			}
		}
		_, _ = w.Write([]byte("{}"))
	case "POST custom-domain", "DELETE custom-domain":
		if repo.Type != "space" {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		repo.Domain = text("domain")
		_, _ = w.Write([]byte("{}"))
	case "PUT volumes", "DELETE volumes":
		h.serveVolumes(w, r.Method, repo, raw)
	case "GET variables", "GET secrets":
		answer := map[string]map[string]string{}
		for key, k := range h.spaceKeys(w, repo, action) {
			answer[key] = map[string]string{"key": key, "description": k.Description}
			if action == "variables" {
				answer[key]["value"] = k.Value
			}
		}
		_ = json.NewEncoder(w).Encode(answer)
	case "POST variables", "POST secrets":
		if keys := h.spaceKeys(w, repo, action); keys != nil {
			keys[text("key")] = fakeKey{Value: text("value"), Description: text("description")}
			_, _ = w.Write([]byte("{}"))
		}
	case "DELETE variables", "DELETE secrets":
		if keys := h.spaceKeys(w, repo, action); keys != nil {
			delete(keys, text("key"))
			_, _ = w.Write([]byte("{}"))
		}
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
}

// spaceKeys returns the variables or the secrets of a Space. Only a Space
// has some: it answers not found and returns nil for another repository.
func (h *fakeHub) spaceKeys(w http.ResponseWriter, repo *fakeRepo, setting string) map[string]fakeKey {
	if repo.Type != "space" {
		h.fail(w, http.StatusNotFound, "Not found")
		return nil
	}
	id := repo.ID + "/" + setting
	if h.keys[id] == nil {
		h.keys[id] = map[string]fakeKey{}
	}
	return h.keys[id]
}
