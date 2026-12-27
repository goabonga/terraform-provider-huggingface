// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

var container = ContainerRef{Namespace: "alice", Name: "data"}

func TestContainerRef(t *testing.T) {
	c, _ := record(t, http.StatusOK, "")
	if got := container.ID(); got != "alice/data" {
		t.Errorf("id: got %q", got)
	}
	if got, want := c.ContainerURL(container), c.Endpoint()+"/containers/alice/data"; got != want {
		t.Errorf("url: got %q, want %q", got, want)
	}
}

func TestCreateContainer(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"url": "https://hub/containers/alice/data", "name": "alice/data", "id": "1"}`)
	err := c.CreateContainer(context.Background(), container, ContainerSettings{Private: true, Description: "Raw data"})
	if err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/containers/alice/data", map[string]any{"private": true, "description": "Raw data"})

	// No description is not an empty one.
	c, calls = record(t, http.StatusOK, `{}`)
	if err := c.CreateContainer(context.Background(), container, ContainerSettings{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/containers/alice/data", map[string]any{"private": false})
}

func TestGetContainer(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"_id": "1", "id": "alice/data", "author": "alice", "private": true,
		"description": "Raw data", "size": 0, "totalFiles": 0, "repoType": "container", "cdnRegions": []}`)
	got, err := c.GetContainer(context.Background(), container)
	if err != nil {
		t.Fatal(err)
	}
	want := &Container{ID: "alice/data", Private: true, Description: "Raw data", CDNRegions: []CDNRegion{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/containers/alice/data", nil)

	c, _ = record(t, http.StatusNotFound, `{"error": "Repository not found"}`)
	if _, err := c.GetContainer(context.Background(), container); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

// An empty description is sent: it removes the one of the container.
func TestUpdateContainer(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"private": false}`)
	if err := c.UpdateContainer(context.Background(), container, ContainerSettings{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/containers/alice/data/settings", map[string]any{
		"private": false, "description": "",
	})
}

// The Hub answers a move with a body that is not JSON.
func TestMoveContainer(t *testing.T) {
	c, calls := record(t, http.StatusOK, "OK")
	to := ContainerRef{Namespace: "acme", Name: "app"}
	if err := c.MoveContainer(context.Background(), container, to); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/repos/move", map[string]any{
		"fromRepo": "alice/data", "toRepo": "acme/app", "type": "container",
	})
}

// The Hub answers a deletion without a body.
func TestDeleteContainer(t *testing.T) {
	c, calls := record(t, http.StatusNoContent, "")
	if err := c.DeleteContainer(context.Background(), container); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/containers/alice/data", nil)
}

// The regions are named cdn at the creation and cdnRegions afterwards.
func TestContainerCDNRegions(t *testing.T) {
	regions := []CDNRegion{{Provider: "aws", Region: "eu"}, {Provider: "gcp", Region: "us"}}
	sent := []any{
		map[string]any{"provider": "aws", "region": "eu"},
		map[string]any{"provider": "gcp", "region": "us"},
	}
	c, calls := record(t, http.StatusOK, `{}`)
	if err := c.CreateContainer(context.Background(), container, ContainerSettings{CDNRegions: regions}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/containers/alice/data", map[string]any{"private": false, "cdn": sent})

	c, calls = record(t, http.StatusOK, `{}`)
	if err := c.UpdateContainer(context.Background(), container, ContainerSettings{CDNRegions: regions}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/containers/alice/data/settings", map[string]any{
		"private": false, "description": "", "cdnRegions": sent,
	})

	// An empty list removes the regions.
	c, calls = record(t, http.StatusOK, `{}`)
	if err := c.UpdateContainer(context.Background(), container, ContainerSettings{CDNRegions: []CDNRegion{}}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/containers/alice/data/settings", map[string]any{
		"private": false, "description": "", "cdnRegions": []any{},
	})

	c, _ = record(t, http.StatusOK, `{"id": "alice/data", "cdnRegions": [
		{"provider": "aws", "region": "eu"}, {"provider": "gcp", "region": "us"}]}`)
	got, err := c.GetContainer(context.Background(), container)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.CDNRegions, regions) {
		t.Errorf("got %+v", got.CDNRegions)
	}
}
