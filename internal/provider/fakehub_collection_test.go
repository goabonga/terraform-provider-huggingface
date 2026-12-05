// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// fakeCollection is a collection of the fake Hub.
type fakeCollection struct {
	Namespace   string
	Title       string
	Description string
	Private     bool
	Theme       string
	Items       []fakeCollectionItem
}

// fakeCollectionItem is something a collection of the fake Hub holds.
type fakeCollectionItem struct {
	ObjectID string
	Type     string
	ID       string
	Note     string
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slug is the slug of a collection: it follows its title.
func (c *fakeCollection) slug(id string) string {
	return c.Namespace + "/" + strings.Trim(notSlug.ReplaceAllString(strings.ToLower(c.Title), "-"), "-") + "-" + id
}

// collection returns a copy of a collection by its identifier, or nil.
func (h *fakeHub) collection(id string) *fakeCollection {
	h.mu.Lock()
	defer h.mu.Unlock()
	if found, ok := h.collections[id]; ok {
		collection := *found
		collection.Items = append([]fakeCollectionItem(nil), found.Items...)
		return &collection
	}
	return nil
}

// collectionCount is the number of collections.
func (h *fakeHub) collectionCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.collections)
}

// objectID returns a new identifier of a collection or of an item.
func (h *fakeHub) objectID() string {
	h.lastObject++
	return fmt.Sprintf("%024x", h.lastObject)
}

// serveCollections answers /api/collections[/{namespace}/{slug}[/items[/{id}]]]
// like the Hub: a collection is found by the identifier that ends its slug,
// whatever its title was, and a title is unique in its namespace.
func (h *fakeHub) serveCollections(w http.ResponseWriter, method, rest string, body map[string]any) {
	text := func(key string) (string, bool) {
		s, ok := body[key].(string)
		return s, ok
	}
	describe := func(id string, c *fakeCollection) map[string]any {
		items := []map[string]any{}
		for position, item := range c.Items {
			described := map[string]any{"_id": item.ObjectID, "type": item.Type, "id": item.ID, "position": position}
			if item.Note != "" {
				described["note"] = map[string]string{"text": item.Note, "html": item.Note}
			}
			items = append(items, described)
		}
		answer := map[string]any{
			"slug": c.slug(id), "title": c.Title, "private": c.Private, "theme": c.Theme, "items": items,
		}
		if c.Description != "" {
			answer["description"] = c.Description
		}
		return answer
	}
	taken := func(namespace, title, but string) bool {
		for id, c := range h.collections {
			if id != but && c.Namespace == namespace && c.Title == title {
				return true
			}
		}
		return false
	}
	if rest == "" {
		if method != http.MethodPost {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		namespace, _ := text("namespace")
		title, _ := text("title")
		if namespace != fakeHubUser && namespace != fakeHubOrg {
			h.fail(w, http.StatusForbidden, "You don't have the rights to create a collection under this namespace")
			return
		}
		if taken(namespace, title, "") {
			h.fail(w, http.StatusConflict, "Collection already exists")
			return
		}
		c := &fakeCollection{Namespace: namespace, Title: title, Theme: "indigo"}
		c.Description, _ = text("description")
		c.Private, _ = body["private"].(bool)
		id := h.objectID()
		h.collections[id] = c
		_ = json.NewEncoder(w).Encode(describe(id, c))
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 2 {
		h.fail(w, http.StatusNotFound, "Collection not found")
		return
	}
	id := parts[1][strings.LastIndex(parts[1], "-")+1:]
	c, exists := h.collections[id]
	if !exists || c.Namespace != parts[0] {
		h.fail(w, http.StatusNotFound, "Collection not found")
		return
	}
	switch method + " " + strings.Join(parts[2:], "/") {
	case "GET ":
		_ = json.NewEncoder(w).Encode(describe(id, c))
	case "PATCH ":
		if title, given := text("title"); given {
			if taken(c.Namespace, title, id) {
				h.fail(w, http.StatusConflict, "Collection already exists")
				return
			}
			c.Title = title
		}
		if description, given := text("description"); given {
			c.Description = description
		}
		if theme, given := text("theme"); given {
			c.Theme = theme
		}
		if private, given := body["private"].(bool); given {
			c.Private = private
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": describe(id, c)})
	case "DELETE ":
		delete(h.collections, id)
		_, _ = w.Write([]byte(`{"success": true}`))
	case "POST items":
		wanted, _ := body["item"].(map[string]any)
		kind, _ := wanted["type"].(string)
		itemID, _ := wanted["id"].(string)
		// Nothing of the namespace "nobody" exists.
		if strings.HasPrefix(itemID, "nobody/") {
			h.fail(w, http.StatusNotFound, "Cannot add item to collection: "+kind+" '"+itemID+"' not found")
			return
		}
		for _, item := range c.Items {
			if item.Type == kind && item.ID == itemID {
				h.fail(w, http.StatusConflict, "Item already exists in collection")
				return
			}
		}
		item := fakeCollectionItem{ObjectID: h.objectID(), Type: kind, ID: itemID}
		item.Note, _ = text("note")
		c.Items = append(c.Items, item)
		_ = json.NewEncoder(w).Encode(describe(id, c))
	default:
		if len(parts) != 4 || parts[2] != "items" {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		for i := range c.Items {
			if c.Items[i].ObjectID != parts[3] {
				continue
			}
			switch method {
			case http.MethodPatch:
				if note, given := text("note"); given {
					c.Items[i].Note = note
				}
			case http.MethodDelete:
				c.Items = append(c.Items[:i], c.Items[i+1:]...)
			}
			_, _ = w.Write([]byte(`{"success": true}`))
			return
		}
		h.fail(w, http.StatusNotFound, "Item not found")
	}
}
