// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"testing"
	"time"
)

const collectionSlug = "alice/my-models-6b1407bd1caa2fabe345c93c"

const collectionJSON = `{
	"slug": "alice/my-models-6b1407bd1caa2fabe345c93c", "title": "My models", "description": "The best ones",
	"private": true, "theme": "green", "position": 0, "upvotes": 0,
	"items": [
		{"_id": "6b1407d176e0e7b4ae8510d8", "type": "model", "id": "alice/bert", "position": 0,
		 "note": {"html": "the <b>one</b>", "text": "the *one*"}},
		{"_id": "6b1407d233d79537dca85886", "type": "dataset", "id": "alice/bert", "position": 1}
	]
}`

func TestCollectionSlug(t *testing.T) {
	if got := CollectionID(collectionSlug); got != "6b1407bd1caa2fabe345c93c" {
		t.Errorf("id: got %q", got)
	}
	if got := CollectionNamespace(collectionSlug); got != "alice" {
		t.Errorf("namespace: got %q", got)
	}
	c, _ := record(t, http.StatusOK, "")
	if got, want := c.CollectionURL(collectionSlug), c.Endpoint()+"/collections/"+collectionSlug; got != want {
		t.Errorf("url: got %q, want %q", got, want)
	}
}

func TestCreateCollection(t *testing.T) {
	c, calls := record(t, http.StatusOK, collectionJSON)
	got, err := c.CreateCollection(context.Background(), CreateCollectionOptions{
		Namespace: "alice", Title: "My models", Description: "The best ones", Private: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != collectionSlug || got.Title != "My models" || got.Description != "The best ones" || !got.Private || got.Theme != "green" {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodPost, "/api/collections", map[string]any{
		"title": "My models", "namespace": "alice", "description": "The best ones", "private": true,
	})
}

func TestGetCollection(t *testing.T) {
	c, calls := record(t, http.StatusOK, collectionJSON)
	got, err := c.GetCollection(context.Background(), collectionSlug)
	if err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodGet, "/api/collections/"+collectionSlug, nil)
	if len(got.Items) != 2 {
		t.Fatalf("items: got %+v", got.Items)
	}
	// The kind tells a model from the dataset of the same name.
	model, dataset := got.Item("model", "alice/bert"), got.Item("dataset", "alice/bert")
	if model == nil || model.ObjectID != "6b1407d176e0e7b4ae8510d8" || model.Note.Text != "the *one*" || model.Position != 0 {
		t.Errorf("model: got %+v", model)
	}
	if dataset == nil || dataset.ObjectID != "6b1407d233d79537dca85886" || dataset.Note.Text != "" || dataset.Position != 1 {
		t.Errorf("dataset: got %+v", dataset)
	}
	if got.Item("space", "alice/bert") != nil {
		t.Error("found a space the collection does not hold")
	}
}

// Only what changes is sent, an empty description included.
func TestUpdateCollection(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"success": true, "data": `+collectionJSON+`}`)
	title, description, private := "My models", "", false
	got, err := c.UpdateCollection(context.Background(), "alice/old-title-6b1407bd1caa2fabe345c93c", UpdateCollectionOptions{
		Title: &title, Description: &description, Private: &private,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != collectionSlug {
		t.Errorf("slug: got %q", got.Slug)
	}
	expectCall(t, calls, http.MethodPatch, "/api/collections/alice/old-title-6b1407bd1caa2fabe345c93c", map[string]any{
		"title": "My models", "description": "", "private": false,
	})
}

func TestDeleteCollection(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"success": true}`)
	if err := c.DeleteCollection(context.Background(), collectionSlug); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/collections/"+collectionSlug, nil)
}

func TestAddCollectionItem(t *testing.T) {
	c, calls := record(t, http.StatusOK, collectionJSON)
	got, err := c.AddCollectionItem(context.Background(), collectionSlug, "model", "alice/bert", "the *one*")
	if err != nil {
		t.Fatal(err)
	}
	if got.ObjectID != "6b1407d176e0e7b4ae8510d8" {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodPost, "/api/collections/"+collectionSlug+"/items", map[string]any{
		"item": map[string]string{"type": "model", "id": "alice/bert"}, "note": "the *one*",
	})

	c, calls = record(t, http.StatusOK, collectionJSON)
	if _, err := c.AddCollectionItem(context.Background(), collectionSlug, "dataset", "alice/bert", ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/collections/"+collectionSlug+"/items", map[string]any{
		"item": map[string]string{"type": "dataset", "id": "alice/bert"},
	})

	// The answer of the Hub must hold what was added.
	c, _ = record(t, http.StatusOK, collectionJSON)
	if _, err := c.AddCollectionItem(context.Background(), collectionSlug, "space", "alice/demo", ""); err == nil {
		t.Error("no error")
	}
}

func TestSetCollectionItemNote(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"success": true}`)
	if err := c.SetCollectionItemNote(context.Background(), collectionSlug, "6b1407d176e0e7b4ae8510d8", ""); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPatch, "/api/collections/"+collectionSlug+"/items/6b1407d176e0e7b4ae8510d8", map[string]any{"note": ""})
}

func TestRemoveCollectionItem(t *testing.T) {
	c, calls := record(t, http.StatusNotFound, `{"error": "Item not found"}`)
	if err := c.RemoveCollectionItem(context.Background(), collectionSlug, "6b1407d176e0e7b4ae8510d8"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/collections/"+collectionSlug+"/items/6b1407d176e0e7b4ae8510d8", nil)
}

// A change the Hub refuses because another one is in progress is tried
// again; another conflict is not.
func TestCollectionChangeIsRetried(t *testing.T) {
	delay := collectionRetryDelay
	collectionRetryDelay = time.Millisecond
	t.Cleanup(func() { collectionRetryDelay = delay })

	requests := 0
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests < 3 {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error": "Cannot update the collection: a conflicting operation is in progress. Please retry again in a moment."}`))
			return
		}
		_, _ = w.Write([]byte(collectionJSON))
	})
	if _, err := c.AddCollectionItem(context.Background(), collectionSlug, "model", "alice/bert", ""); err != nil {
		t.Fatal(err)
	}
	if requests != 3 {
		t.Errorf("got %d requests, want 3", requests)
	}

	requests = 0
	c = serve(t, func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error": "Item already exists in collection"}`))
	})
	if _, err := c.AddCollectionItem(context.Background(), collectionSlug, "model", "alice/bert", ""); err == nil {
		t.Error("no error")
	}
	if requests != 1 {
		t.Errorf("got %d requests, want 1", requests)
	}

	// The Hub stays busy: the last refusal is the error.
	requests = 0
	c = serve(t, func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error": "a conflicting operation is in progress"}`))
	})
	if err := c.RemoveCollectionItem(context.Background(), collectionSlug, "1"); !isCollectionBusy(err) {
		t.Errorf("got %v", err)
	}
	if requests != collectionRetries {
		t.Errorf("got %d requests, want %d", requests, collectionRetries)
	}
}
