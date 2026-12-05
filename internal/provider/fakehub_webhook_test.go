// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// fakeWebhook is a webhook of the fake Hub.
type fakeWebhook struct {
	URL      string
	Watched  []map[string]string
	Domains  []string
	Secret   string
	Disabled bool
}

// webhook returns a copy of a webhook, or nil.
func (h *fakeHub) webhook(id string) *fakeWebhook {
	h.mu.Lock()
	defer h.mu.Unlock()
	if found, ok := h.webhooks[id]; ok {
		webhook := *found
		return &webhook
	}
	return nil
}

// webhookCount is the number of webhooks.
func (h *fakeHub) webhookCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.webhooks)
}

// serveWebhooks answers /api/settings/webhooks[/{id}[/{action}]] like the
// Hub: an update keeps the secret unless it gives one, and an empty one
// removes it.
func (h *fakeHub) serveWebhooks(w http.ResponseWriter, method, rest string, body map[string]any) {
	id, action, _ := strings.Cut(rest, "/")
	write := func(webhook *fakeWebhook) bool {
		webhook.Watched, webhook.Domains = nil, nil
		list, _ := body["watched"].([]any)
		for _, each := range list {
			watched, _ := each.(map[string]any)
			kind, _ := watched["type"].(string)
			name, _ := watched["name"].(string)
			webhook.Watched = append(webhook.Watched, map[string]string{"type": kind, "name": name})
		}
		domains, _ := body["domains"].([]any)
		for _, each := range domains {
			domain, _ := each.(string)
			webhook.Domains = append(webhook.Domains, domain)
		}
		webhook.URL, _ = body["url"].(string)
		if secret, given := body["secret"].(string); given {
			webhook.Secret = secret
		}
		if len(webhook.Watched) == 0 || len(webhook.Domains) == 0 || !strings.HasPrefix(webhook.URL, "https://") {
			h.fail(w, http.StatusBadRequest, "Invalid webhook")
			return false
		}
		return true
	}
	answer := func(id string, webhook *fakeWebhook) {
		_ = json.NewEncoder(w).Encode(map[string]any{"webhook": map[string]any{
			"id": id, "url": webhook.URL, "watched": webhook.Watched, "domains": webhook.Domains,
			"hasSecret": webhook.Secret != "", "disabled": webhook.Disabled,
		}})
	}
	if id == "" {
		if method != http.MethodPost {
			h.fail(w, http.StatusNotFound, "Not found")
			return
		}
		webhook := &fakeWebhook{}
		if !write(webhook) {
			return
		}
		h.lastWebhook++
		id = fmt.Sprintf("%024x", h.lastWebhook)
		h.webhooks[id] = webhook
		answer(id, webhook)
		return
	}
	webhook, exists := h.webhooks[id]
	if !exists {
		h.fail(w, http.StatusNotFound, "No webhook found for id '"+id+"'")
		return
	}
	switch method + " " + action {
	case "GET ":
	case "POST ":
		if !write(webhook) {
			return
		}
	case "POST enable", "POST disable":
		webhook.Disabled = action == "disable"
	case "DELETE ":
		delete(h.webhooks, id)
		_, _ = w.Write([]byte("{}"))
		return
	default:
		h.fail(w, http.StatusNotFound, "Not found")
		return
	}
	answer(id, webhook)
}
