// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// ContainerRef names a container repository: its owner and its name.
type ContainerRef struct {
	Namespace string
	Name      string
}

// ID is the identifier of the container on the Hub: namespace/name.
func (r ContainerRef) ID() string {
	return r.Namespace + "/" + r.Name
}

func (r ContainerRef) apiPath() string {
	return "/api/containers/" + url.PathEscape(r.Namespace) + "/" + url.PathEscape(r.Name)
}

// ContainerURL is the address of the page of a container on the Hub of the
// client.
func (c *Client) ContainerURL(ref ContainerRef) string {
	return c.endpoint + "/containers/" + ref.ID()
}

// Container is a container repository, which holds the tags of one image,
// as the Hub describes it.
type Container struct {
	// ID is namespace/name.
	ID      string `json:"id"`
	Private bool   `json:"private"`
	// Description is empty for a container without one.
	Description string `json:"description"`
	// CDNRegions is empty for a container the CDN is not warmed up with.
	CDNRegions []CDNRegion `json:"cdnRegions"`
}

// ContainerSettings is what can be chosen of a container.
type ContainerSettings struct {
	Private bool `json:"private"`
	// Description is sent even when it is empty: this is how an update
	// removes it.
	Description string `json:"description"`
	// CDNRegions is sent even when it is empty, for the same reason.
	CDNRegions []CDNRegion `json:"cdnRegions"`
}

// CreateContainer creates a container repository without an image.
func (c *Client) CreateContainer(ctx context.Context, ref ContainerRef, settings ContainerSettings) error {
	body := map[string]any{"private": settings.Private}
	if settings.Description != "" {
		body["description"] = settings.Description
	}
	if len(settings.CDNRegions) > 0 {
		body["cdn"] = settings.CDNRegions
	}
	return c.do(ctx, http.MethodPost, ref.apiPath(), body, nil)
}

// GetContainer reads a container.
func (c *Client) GetContainer(ctx context.Context, ref ContainerRef) (*Container, error) {
	var container Container
	if err := c.do(ctx, http.MethodGet, ref.apiPath(), nil, &container); err != nil {
		return nil, err
	}
	return &container, nil
}

// UpdateContainer changes the visibility, the description and the CDN
// regions of a container.
func (c *Client) UpdateContainer(ctx context.Context, ref ContainerRef, settings ContainerSettings) error {
	if settings.CDNRegions == nil {
		// An empty list, not null: this is what removes the regions.
		settings.CDNRegions = []CDNRegion{}
	}
	return c.do(ctx, http.MethodPut, ref.apiPath()+"/settings", settings, nil)
}

// MoveContainer renames a container or transfers it to another namespace.
func (c *Client) MoveContainer(ctx context.Context, from, to ContainerRef) error {
	return c.do(ctx, http.MethodPost, "/api/repos/move", map[string]string{
		"fromRepo": from.ID(),
		"toRepo":   to.ID(),
		"type":     "container",
	}, nil)
}

// DeleteContainer deletes a container and the images it holds. The Hub answers
// without a body.
func (c *Client) DeleteContainer(ctx context.Context, ref ContainerRef) error {
	_, err := c.send(ctx, http.MethodDelete, ref.apiPath(), "", nil)
	return err
}
