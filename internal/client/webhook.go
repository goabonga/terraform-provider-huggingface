// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// WebhookWatchedTypes lists the kinds of things a webhook watches.
var WebhookWatchedTypes = []string{"model", "dataset", "space", "bucket", "kernel", "container", "user", "org"}

// WebhookDomains lists the kinds of events a webhook receives.
var WebhookDomains = []string{"repo", "discussion"}

// WebhookWatched is something a webhook watches: a repository
// (namespace/name), or everything a user or an organization owns.
type WebhookWatched struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// Webhook is a webhook of the owner of the token, as the Hub describes it.
type Webhook struct {
	ID      string
	URL     string
	Watched []WebhookWatched
	Domains []string
	// HasSecret tells that the Hub sends a secret with every call; it never
	// gives the secret back.
	HasSecret bool
	// Disabled is set by its owner, or by the Hub after too many failures.
	Disabled bool
}

// WebhookOptions is what a webhook is made of.
type WebhookOptions struct {
	URL     string
	Watched []WebhookWatched
	Domains []string
	// Secret is sent by the Hub in the X-Webhook-Secret header. An update
	// keeps the secret when it is nil and removes it when it is empty.
	Secret *string
}

type webhookRequest struct {
	Watched []WebhookWatched `json:"watched"`
	URL     string           `json:"url"`
	Domains []string         `json:"domains"`
	Secret  *string          `json:"secret,omitempty"`
}

type webhookResponse struct {
	Webhook struct {
		ID        string           `json:"id"`
		URL       string           `json:"url"`
		Watched   []WebhookWatched `json:"watched"`
		Domains   []string         `json:"domains"`
		HasSecret bool             `json:"hasSecret"`
		// Disabled is false, true, or the reason the Hub disabled it for.
		Disabled json.RawMessage `json:"disabled"`
	} `json:"webhook"`
}

func (r webhookResponse) webhook() *Webhook {
	w := r.Webhook
	disabled := string(w.Disabled)
	return &Webhook{
		ID:        w.ID,
		URL:       w.URL,
		Watched:   w.Watched,
		Domains:   w.Domains,
		HasSecret: w.HasSecret,
		Disabled:  disabled != "" && disabled != "false" && disabled != "null",
	}
}

const webhooksPath = "/api/settings/webhooks"

func webhookPath(id string) string {
	return webhooksPath + "/" + url.PathEscape(id)
}

func (c *Client) webhook(ctx context.Context, method, path string, in any) (*Webhook, error) {
	var response webhookResponse
	if err := c.do(ctx, method, path, in, &response); err != nil {
		return nil, err
	}
	return response.webhook(), nil
}

// CreateWebhook creates a webhook, enabled.
func (c *Client) CreateWebhook(ctx context.Context, opts WebhookOptions) (*Webhook, error) {
	return c.webhook(ctx, http.MethodPost, webhooksPath, opts.request())
}

// GetWebhook reads a webhook.
func (c *Client) GetWebhook(ctx context.Context, id string) (*Webhook, error) {
	return c.webhook(ctx, http.MethodGet, webhookPath(id), nil)
}

// UpdateWebhook replaces what a webhook watches, its address and its
// domains.
func (c *Client) UpdateWebhook(ctx context.Context, id string, opts WebhookOptions) (*Webhook, error) {
	return c.webhook(ctx, http.MethodPost, webhookPath(id), opts.request())
}

// SetWebhookDisabled disables or enables a webhook.
func (c *Client) SetWebhookDisabled(ctx context.Context, id string, disabled bool) (*Webhook, error) {
	action := "enable"
	if disabled {
		action = "disable"
	}
	return c.webhook(ctx, http.MethodPost, webhookPath(id)+"/"+action, nil)
}

// DeleteWebhook deletes a webhook.
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, webhookPath(id), nil, nil)
}

func (o WebhookOptions) request() webhookRequest {
	return webhookRequest{Watched: o.Watched, URL: o.URL, Domains: o.Domains, Secret: o.Secret}
}
