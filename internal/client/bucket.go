// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// BucketRef names a bucket: its owner and its name.
type BucketRef struct {
	Namespace string
	Name      string
}

// ID is the identifier of the bucket on the Hub: namespace/name.
func (r BucketRef) ID() string {
	return r.Namespace + "/" + r.Name
}

func (r BucketRef) apiPath() string {
	return "/api/buckets/" + url.PathEscape(r.Namespace) + "/" + url.PathEscape(r.Name)
}

// BucketURL is the address of the page of a bucket on the Hub of the
// client.
func (c *Client) BucketURL(ref BucketRef) string {
	return c.endpoint + "/buckets/" + ref.ID()
}

// Bucket is a bucket as the Hub describes it.
type Bucket struct {
	// ID is namespace/name.
	ID      string `json:"id"`
	Private bool   `json:"private"`
	// Description is empty for a bucket without one.
	Description string `json:"description"`
}

// BucketSettings is what can be chosen of a bucket.
type BucketSettings struct {
	Private bool `json:"private"`
	// Description is sent even when it is empty: this is how an update
	// removes it.
	Description string `json:"description"`
}

// CreateBucket creates an empty bucket.
func (c *Client) CreateBucket(ctx context.Context, ref BucketRef, settings BucketSettings) error {
	body := map[string]any{"private": settings.Private}
	if settings.Description != "" {
		body["description"] = settings.Description
	}
	return c.do(ctx, http.MethodPost, ref.apiPath(), body, nil)
}

// GetBucket reads a bucket.
func (c *Client) GetBucket(ctx context.Context, ref BucketRef) (*Bucket, error) {
	var bucket Bucket
	if err := c.do(ctx, http.MethodGet, ref.apiPath(), nil, &bucket); err != nil {
		return nil, err
	}
	return &bucket, nil
}

// UpdateBucket changes the visibility and the description of a bucket.
func (c *Client) UpdateBucket(ctx context.Context, ref BucketRef, settings BucketSettings) error {
	return c.do(ctx, http.MethodPut, ref.apiPath()+"/settings", settings, nil)
}

// DeleteBucket deletes a bucket and the files it holds. The Hub answers
// without a body.
func (c *Client) DeleteBucket(ctx context.Context, ref BucketRef) error {
	_, err := c.send(ctx, http.MethodDelete, ref.apiPath(), "", nil)
	return err
}
