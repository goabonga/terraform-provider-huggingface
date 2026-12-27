// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// The kinds of repository of the Hub.
const (
	RepoTypeModel   = "model"
	RepoTypeDataset = "dataset"
	RepoTypeSpace   = "space"
)

// RepoTypes lists the kinds of repository.
var RepoTypes = []string{RepoTypeModel, RepoTypeDataset, RepoTypeSpace}

// RepoRef names a repository: its kind, its owner and its name.
type RepoRef struct {
	Type      string
	Namespace string
	Name      string
}

// ID is the identifier of the repository on the Hub: namespace/name.
func (r RepoRef) ID() string {
	return r.Namespace + "/" + r.Name
}

// apiPath is the path of the API of the repository.
func (r RepoRef) apiPath() string {
	return "/api/" + r.Type + "s/" + url.PathEscape(r.Namespace) + "/" + url.PathEscape(r.Name)
}

// RepoURL is the address of the page of a repository on the Hub of the
// client.
func (c *Client) RepoURL(ref RepoRef) string {
	prefix := "/"
	if ref.Type != RepoTypeModel {
		prefix = "/" + ref.Type + "s/"
	}
	return c.endpoint + prefix + ref.ID()
}

// Repo is a repository as the Hub describes it.
type Repo struct {
	// ID is namespace/name: it tells when the repository was renamed.
	ID      string `json:"id"`
	Private bool   `json:"private"`
	// SDK is only set for a Space.
	SDK string `json:"sdk"`
	// Gated is how the access to the repository is granted: RepoGatedAuto,
	// RepoGatedManual, or empty when everyone who sees it has access.
	Gated Gated `json:"gated"`
}

// How the requests for access to a gated repository are answered.
const (
	RepoGatedAuto   = "auto"
	RepoGatedManual = "manual"
)

// RepoGatedModes lists the ways to gate a repository.
var RepoGatedModes = []string{RepoGatedAuto, RepoGatedManual}

// Gated is the gating of a repository as the Hub writes it: false, or the
// way the requests for access are answered.
type Gated string

// UnmarshalJSON reads false as no gating.
func (g *Gated) UnmarshalJSON(raw []byte) error {
	var mode string
	if err := json.Unmarshal(raw, &mode); err == nil {
		*g = Gated(mode)
		return nil
	}
	var gated bool
	if err := json.Unmarshal(raw, &gated); err != nil || gated {
		return fmt.Errorf("gated: %s is neither false nor a mode", raw)
	}
	*g = ""
	return nil
}

// MarshalJSON writes no gating as false.
func (g Gated) MarshalJSON() ([]byte, error) {
	if g == "" {
		return []byte("false"), nil
	}
	return json.Marshal(string(g))
}

// CreateRepoOptions is what a new repository is made of.
type CreateRepoOptions struct {
	Private bool
	// SDK is required for a Space: gradio, docker or static.
	SDK string
}

type createRepoRequest struct {
	Type         string `json:"type"`
	Name         string `json:"name"`
	Organization string `json:"organization"`
	Private      bool   `json:"private"`
	SDK          string `json:"sdk,omitempty"`
}

// CreateRepo creates a repository.
func (c *Client) CreateRepo(ctx context.Context, ref RepoRef, opts CreateRepoOptions) error {
	return c.do(ctx, http.MethodPost, "/api/repos/create", createRepoRequest{
		Type:         ref.Type,
		Name:         ref.Name,
		Organization: ref.Namespace,
		Private:      opts.Private,
		SDK:          opts.SDK,
	}, nil)
}

// GetRepo reads a repository.
func (c *Client) GetRepo(ctx context.Context, ref RepoRef) (*Repo, error) {
	var repo Repo
	if err := c.do(ctx, http.MethodGet, ref.apiPath(), nil, &repo); err != nil {
		return nil, err
	}
	if repo.ID == "" {
		return nil, fmt.Errorf("hub: GET %s: no repository id in the response", ref.apiPath())
	}
	return &repo, nil
}

// SetRepoPrivate makes a repository private or public.
func (c *Client) SetRepoPrivate(ctx context.Context, ref RepoRef, private bool) error {
	return c.do(ctx, http.MethodPut, ref.apiPath()+"/settings", map[string]bool{"private": private}, nil)
}

// SetRepoGated gates the access to a repository: its users ask for it and
// get it at once (RepoGatedAuto) or when an owner accepts
// (RepoGatedManual). An empty mode opens the repository again.
func (c *Client) SetRepoGated(ctx context.Context, ref RepoRef, mode string) error {
	return c.do(ctx, http.MethodPut, ref.apiPath()+"/settings", map[string]Gated{"gated": Gated(mode)}, nil)
}

// discussionsDisabled is in what the Hub answers to someone who lists the
// discussions of a repository that has none.
const discussionsDisabled = "Discussions are disabled"

// ErrDiscussionsRefused is returned when the token may not list the
// discussions of a repository: whether they are disabled is unknown.
var ErrDiscussionsRefused = errors.New("the token may not read the discussions")

// GetRepoDiscussionsDisabled tells whether the discussions and the pull
// requests of a repository are disabled. The Hub does not say it with the
// repository: listing its discussions is forbidden when they are.
func (c *Client) GetRepoDiscussionsDisabled(ctx context.Context, ref RepoRef) (bool, error) {
	err := c.do(ctx, http.MethodGet, ref.apiPath()+"/discussions", nil, nil)
	var failure *Error
	if errors.As(err, &failure) && failure.StatusCode == http.StatusForbidden {
		if strings.Contains(failure.Message, discussionsDisabled) {
			return true, nil
		}
		return false, fmt.Errorf("%w: %w", ErrDiscussionsRefused, err)
	}
	return false, err
}

// SetRepoDiscussionsDisabled disables or enables the discussions and the
// pull requests of a repository.
func (c *Client) SetRepoDiscussionsDisabled(ctx context.Context, ref RepoRef, disabled bool) error {
	return c.do(ctx, http.MethodPut, ref.apiPath()+"/settings", map[string]bool{"discussionsDisabled": disabled}, nil)
}

// MoveRepo renames a repository or transfers it to another namespace. The
// kind of a repository cannot change.
func (c *Client) MoveRepo(ctx context.Context, from, to RepoRef) error {
	return c.do(ctx, http.MethodPost, "/api/repos/move", map[string]string{
		"fromRepo": from.ID(),
		"toRepo":   to.ID(),
		"type":     from.Type,
	}, nil)
}

// DeleteRepo deletes a repository and everything it holds.
func (c *Client) DeleteRepo(ctx context.Context, ref RepoRef) error {
	return c.do(ctx, http.MethodDelete, "/api/repos/delete", map[string]string{
		"type":         ref.Type,
		"name":         ref.Name,
		"organization": ref.Namespace,
	}, nil)
}
