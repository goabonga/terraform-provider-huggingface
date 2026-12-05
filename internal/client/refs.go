// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// DefaultBranch is the branch every repository has, and that cannot be
// deleted.
const DefaultBranch = "main"

// GitRef is a branch or a tag of a repository.
type GitRef struct {
	Name string `json:"name"`
	// TargetCommit is the commit a branch is at. For a tag, it is the commit
	// it marks, or the tag object itself when the tag has a message.
	TargetCommit string `json:"targetCommit"`
}

// RepoRefs lists the branches and the tags of a repository.
type RepoRefs struct {
	Branches []GitRef `json:"branches"`
	Tags     []GitRef `json:"tags"`
}

func findRef(refs []GitRef, name string) *GitRef {
	for i := range refs {
		if refs[i].Name == name {
			return &refs[i]
		}
	}
	return nil
}

// GetRepoRefs lists the branches and the tags of a repository.
func (c *Client) GetRepoRefs(ctx context.Context, ref RepoRef) (*RepoRefs, error) {
	var refs RepoRefs
	if err := c.do(ctx, http.MethodGet, ref.apiPath()+"/refs", nil, &refs); err != nil {
		return nil, err
	}
	return &refs, nil
}

// GetBranch reads a branch of a repository: a missing one is a not-found
// error, like a missing repository.
func (c *Client) GetBranch(ctx context.Context, ref RepoRef, name string) (*GitRef, error) {
	refs, err := c.GetRepoRefs(ctx, ref)
	if err != nil {
		return nil, err
	}
	if found := findRef(refs.Branches, name); found != nil {
		return found, nil
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no branch " + name + " in " + ref.ID()}
}

// GetTag reads a tag of a repository: a missing one is a not-found error,
// like a missing repository.
func (c *Client) GetTag(ctx context.Context, ref RepoRef, name string) (*GitRef, error) {
	refs, err := c.GetRepoRefs(ctx, ref)
	if err != nil {
		return nil, err
	}
	if found := findRef(refs.Tags, name); found != nil {
		return found, nil
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no tag " + name + " in " + ref.ID()}
}

// CreateBranch creates a branch from a revision (a branch, a tag or a
// commit), or from the default branch when startingPoint is empty.
func (c *Client) CreateBranch(ctx context.Context, ref RepoRef, name, startingPoint string) error {
	request := map[string]string{}
	if startingPoint != "" {
		request["startingPoint"] = startingPoint
	}
	return c.do(ctx, http.MethodPost, ref.apiPath()+"/branch/"+url.PathEscape(name), request, nil)
}

// DeleteBranch deletes a branch. The Hub refuses to delete the default one.
func (c *Client) DeleteBranch(ctx context.Context, ref RepoRef, name string) error {
	return c.do(ctx, http.MethodDelete, ref.apiPath()+"/branch/"+url.PathEscape(name), nil, nil)
}

// CreateTag marks a revision (a branch, a tag or a commit) with a tag. A
// message makes it an annotated tag.
func (c *Client) CreateTag(ctx context.Context, ref RepoRef, name, revision, message string) error {
	request := map[string]string{"tag": name}
	if message != "" {
		request["message"] = message
	}
	return c.do(ctx, http.MethodPost, ref.apiPath()+"/tag/"+url.PathEscape(revision), request, nil)
}

// DeleteTag deletes a tag.
func (c *Client) DeleteTag(ctx context.Context, ref RepoRef, name string) error {
	return c.do(ctx, http.MethodDelete, ref.apiPath()+"/tag/"+url.PathEscape(name), nil, nil)
}
