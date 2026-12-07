// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

var bucket = BucketRef{Namespace: "alice", Name: "data"}

func TestBucketRef(t *testing.T) {
	c, _ := record(t, http.StatusOK, "")
	if got := bucket.ID(); got != "alice/data" {
		t.Errorf("id: got %q", got)
	}
	if got, want := c.BucketURL(bucket), c.Endpoint()+"/buckets/alice/data"; got != want {
		t.Errorf("url: got %q, want %q", got, want)
	}
}

func TestCreateBucket(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"url": "https://hub/buckets/alice/data", "name": "alice/data", "id": "1"}`)
	err := c.CreateBucket(context.Background(), bucket, BucketSettings{Private: true, Description: "Raw data"})
	if err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/buckets/alice/data", map[string]any{"private": true, "description": "Raw data"})

	// No description is not an empty one.
	c, calls = record(t, http.StatusOK, `{}`)
	if err := c.CreateBucket(context.Background(), bucket, BucketSettings{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/buckets/alice/data", map[string]any{"private": false})
}

func TestGetBucket(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"_id": "1", "id": "alice/data", "author": "alice", "private": true,
		"description": "Raw data", "size": 0, "totalFiles": 0, "repoType": "bucket", "cdnRegions": []}`)
	got, err := c.GetBucket(context.Background(), bucket)
	if err != nil {
		t.Fatal(err)
	}
	want := &Bucket{ID: "alice/data", Private: true, Description: "Raw data", CDNRegions: []CDNRegion{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/buckets/alice/data", nil)

	c, _ = record(t, http.StatusNotFound, `{"error": "Repository not found"}`)
	if _, err := c.GetBucket(context.Background(), bucket); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

// An empty description is sent: it removes the one of the bucket.
func TestUpdateBucket(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"private": false}`)
	if err := c.UpdateBucket(context.Background(), bucket, BucketSettings{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/buckets/alice/data/settings", map[string]any{
		"private": false, "description": "", "cdnRegions": []any{},
	})
}

// The Hub answers a deletion without a body.
func TestDeleteBucket(t *testing.T) {
	c, calls := record(t, http.StatusNoContent, "")
	if err := c.DeleteBucket(context.Background(), bucket); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/buckets/alice/data", nil)
}
