// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// CollectionThemes lists the colors of a collection.
var CollectionThemes = []string{"orange", "blue", "green", "purple", "pink", "indigo"}

// CollectionItemTypes lists the kinds of things a collection holds.
var CollectionItemTypes = []string{"model", "dataset", "space", "paper", "collection", "bucket"}

// Collection is a collection as the Hub describes it.
type Collection struct {
	// Slug is namespace/title-id. Its title part follows the title of the
	// collection; its id, after the last dash, never changes, and the Hub
	// redirects an older slug to the current one.
	Slug        string           `json:"slug"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Private     bool             `json:"private"`
	Theme       string           `json:"theme"`
	Items       []CollectionItem `json:"items"`
}

// CollectionItem is something a collection holds.
type CollectionItem struct {
	// ObjectID identifies the item in its collection.
	ObjectID string `json:"_id"`
	Type     string `json:"type"`
	// ID is what the item is: namespace/name for a repository, the arXiv
	// identifier of a paper, the slug of a collection.
	ID       string `json:"id"`
	Position int64  `json:"position"`
	Note     struct {
		Text string `json:"text"`
	} `json:"note"`
}

// CollectionID is the part of a slug that never changes: what follows its
// last dash.
func CollectionID(slug string) string {
	return slug[strings.LastIndex(slug, "-")+1:]
}

// CollectionNamespace is the owner of the collection of a slug.
func CollectionNamespace(slug string) string {
	namespace, _, _ := strings.Cut(slug, "/")
	return namespace
}

// CollectionURL is the address of the page of a collection on the Hub of
// the client.
func (c *Client) CollectionURL(slug string) string {
	return c.endpoint + "/collections/" + slug
}

func collectionPath(slug string) string {
	return "/api/collections/" + slug
}

// The Hub refuses to change a collection while another change of it is in
// progress: such a change is tried again a few times.
var (
	collectionRetries    = 5
	collectionRetryDelay = time.Second
)

// isCollectionBusy tells the refusal of a change made while another one is
// in progress from the other conflicts, such as a title or an item the
// collection has already.
func isCollectionBusy(err error) bool {
	var failure *Error
	return errors.As(err, &failure) && failure.StatusCode == http.StatusConflict &&
		strings.Contains(failure.Message, "conflicting operation")
}

// change sends a change of a collection until the Hub is done with the
// previous one.
func (c *Client) change(ctx context.Context, method, path string, in, out any) error {
	for attempt := 1; ; attempt++ {
		err := c.do(ctx, method, path, in, out)
		if !isCollectionBusy(err) || attempt >= collectionRetries {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(collectionRetryDelay):
		}
	}
}

// CreateCollectionOptions is what a new collection is made of.
type CreateCollectionOptions struct {
	Namespace   string
	Title       string
	Description string
	Private     bool
}

type createCollectionRequest struct {
	Title       string `json:"title"`
	Namespace   string `json:"namespace"`
	Description string `json:"description,omitempty"`
	Private     bool   `json:"private"`
}

// CreateCollection creates an empty collection. The Hub refuses a second
// collection of the same title in a namespace.
func (c *Client) CreateCollection(ctx context.Context, opts CreateCollectionOptions) (*Collection, error) {
	var collection Collection
	err := c.do(ctx, http.MethodPost, "/api/collections", createCollectionRequest{
		Title:       opts.Title,
		Namespace:   opts.Namespace,
		Description: opts.Description,
		Private:     opts.Private,
	}, &collection)
	if err != nil {
		return nil, err
	}
	return &collection, nil
}

// GetCollection reads a collection and its items.
func (c *Client) GetCollection(ctx context.Context, slug string) (*Collection, error) {
	var collection Collection
	if err := c.do(ctx, http.MethodGet, collectionPath(slug), nil, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}

// UpdateCollectionOptions is what changes in a collection: a nil field is
// left as it is.
type UpdateCollectionOptions struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Private     *bool   `json:"private,omitempty"`
	Theme       *string `json:"theme,omitempty"`
}

// UpdateCollection changes a collection. A new title changes its slug: the
// collection returned has the current one.
func (c *Client) UpdateCollection(ctx context.Context, slug string, opts UpdateCollectionOptions) (*Collection, error) {
	var response struct {
		Data Collection `json:"data"`
	}
	if err := c.change(ctx, http.MethodPatch, collectionPath(slug), opts, &response); err != nil {
		return nil, err
	}
	return &response.Data, nil
}

// DeleteCollection deletes a collection; what it holds is not deleted.
func (c *Client) DeleteCollection(ctx context.Context, slug string) error {
	return c.change(ctx, http.MethodDelete, collectionPath(slug), nil, nil)
}

// AddCollectionItem adds something to a collection, with a note unless it
// is empty, and returns the new item. The Hub refuses what the collection
// holds already.
func (c *Client) AddCollectionItem(ctx context.Context, slug, itemType, itemID, note string) (*CollectionItem, error) {
	request := map[string]any{"item": map[string]string{"type": itemType, "id": itemID}}
	if note != "" {
		request["note"] = note
	}
	var collection Collection
	if err := c.change(ctx, http.MethodPost, collectionPath(slug)+"/items", request, &collection); err != nil {
		return nil, err
	}
	if item := collection.Item(itemType, itemID); item != nil {
		return item, nil
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "the collection " + slug + " does not hold the " + itemType + " " + itemID + " it just added"}
}

// Item finds what a collection holds by its kind and its identifier, or
// returns nil.
func (c *Collection) Item(itemType, itemID string) *CollectionItem {
	for i := range c.Items {
		if c.Items[i].Type == itemType && c.Items[i].ID == itemID {
			return &c.Items[i]
		}
	}
	return nil
}

// SetCollectionItemNote changes the note of an item; an empty note removes
// it.
func (c *Client) SetCollectionItemNote(ctx context.Context, slug, objectID, note string) error {
	return c.change(ctx, http.MethodPatch, collectionPath(slug)+"/items/"+objectID, map[string]string{"note": note}, nil)
}

// RemoveCollectionItem takes an item out of a collection.
func (c *Client) RemoveCollectionItem(ctx context.Context, slug, objectID string) error {
	return c.change(ctx, http.MethodDelete, collectionPath(slug)+"/items/"+objectID, nil, nil)
}
