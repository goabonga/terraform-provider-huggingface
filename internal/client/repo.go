// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// The kinds of repository of the Hub.
const (
	RepoTypeModel   = "model"
	RepoTypeDataset = "dataset"
	RepoTypeSpace   = "space"
	// RepoTypeKernel is a repository of compute kernels. The Hub only lets
	// the accounts it gave access to create one.
	RepoTypeKernel = "kernel"
)

// RepoTypes lists the kinds of repository.
var RepoTypes = []string{RepoTypeModel, RepoTypeDataset, RepoTypeSpace, RepoTypeKernel}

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
