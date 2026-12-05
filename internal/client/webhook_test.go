// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

const webhookJSON = `{"webhook": {
	"id": "6b1406578684776bc5891028",
	"watched": [{"type": "user", "name": "alice", "avatarUrl": "https://cdn/a.png"}, {"type": "model", "name": "alice/bert"}],
	"url": "https://example.com/hook", "hasSecret": true, "domains": ["repo"], "disabled": false
}}`

var webhookWatched = []WebhookWatched{{Type: "user", Name: "alice"}, {Type: "model", Name: "alice/bert"}}

func TestCreateWebhook(t *testing.T) {
	c, calls := record(t, http.StatusOK, webhookJSON)
	secret := "s3cr3t"
	got, err := c.CreateWebhook(context.Background(), WebhookOptions{
		URL: "https://example.com/hook", Watched: webhookWatched, Domains: []string{"repo"}, Secret: &secret,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &Webhook{
		ID: "6b1406578684776bc5891028", URL: "https://example.com/hook", Watched: webhookWatched,
		Domains: []string{"repo"}, HasSecret: true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodPost, "/api/settings/webhooks", map[string]any{
		"watched": []map[string]string{{"type": "user", "name": "alice"}, {"type": "model", "name": "alice/bert"}},
		"url":     "https://example.com/hook",
		"domains": []string{"repo"},
		"secret":  "s3cr3t",
	})
}

func TestGetWebhook(t *testing.T) {
	c, calls := record(t, http.StatusOK, webhookJSON)
	got, err := c.GetWebhook(context.Background(), "6b1406578684776bc5891028")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "6b1406578684776bc5891028" || got.Disabled {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodGet, "/api/settings/webhooks/6b1406578684776bc5891028", nil)
}

// The Hub gives the reason it disabled a webhook for in place of true.
func TestWebhookDisabled(t *testing.T) {
	for value, want := range map[string]bool{`false`: false, `true`: true, `"suspended"`: true, `null`: false} {
		c, _ := record(t, http.StatusOK, `{"webhook": {"id": "1", "disabled": `+value+`}}`)
		got, err := c.GetWebhook(context.Background(), "1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Disabled != want {
			t.Errorf("disabled %s: got %v", value, got.Disabled)
		}
	}
}

// An update without a secret keeps the one of the webhook; an empty one
// removes it.
func TestUpdateWebhook(t *testing.T) {
	watched := []map[string]string{{"type": "user", "name": "alice"}, {"type": "model", "name": "alice/bert"}}
	opts := WebhookOptions{URL: "https://example.com/hook", Watched: webhookWatched, Domains: []string{"repo", "discussion"}}

	c, calls := record(t, http.StatusOK, webhookJSON)
	if _, err := c.UpdateWebhook(context.Background(), "1", opts); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/settings/webhooks/1", map[string]any{
		"watched": watched, "url": "https://example.com/hook", "domains": []string{"repo", "discussion"},
	})

	c, calls = record(t, http.StatusOK, webhookJSON)
	none := ""
	opts.Secret = &none
	if _, err := c.UpdateWebhook(context.Background(), "1", opts); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/settings/webhooks/1", map[string]any{
		"watched": watched, "url": "https://example.com/hook", "domains": []string{"repo", "discussion"}, "secret": "",
	})
}

func TestSetWebhookDisabled(t *testing.T) {
	for disabled, action := range map[bool]string{true: "disable", false: "enable"} {
		c, calls := record(t, http.StatusOK, webhookJSON)
		if _, err := c.SetWebhookDisabled(context.Background(), "1", disabled); err != nil {
			t.Fatal(err)
		}
		expectCall(t, calls, http.MethodPost, "/api/settings/webhooks/1/"+action, nil)
	}
}

func TestDeleteWebhook(t *testing.T) {
	c, calls := record(t, http.StatusNotFound, `{"error": "No webhook found for id '1'"}`)
	if err := c.DeleteWebhook(context.Background(), "1"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/settings/webhooks/1", nil)
}
