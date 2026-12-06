// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestCreateServiceAccount(t *testing.T) {
	c, calls := record(t, http.StatusCreated, `{"_id": "1", "user": "acme-ci", "fullname": "ci", "description": "Pipelines", "createdAt": "2026-12-05T22:02:11.398Z"}`)
	account, err := c.CreateServiceAccount(context.Background(), "acme", "ci", "Pipelines")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(account, &ServiceAccount{ID: "1", User: "acme-ci", Name: "ci", Description: "Pipelines"}) {
		t.Errorf("got %+v", account)
	}
	expectCall(t, calls, http.MethodPost, "/api/organizations/acme/service-accounts", map[string]any{"name": "ci", "description": "Pipelines"})
}

func TestGetAndDeleteServiceAccount(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"_id": "1", "user": "acme-ci", "name": "ci", "email": "x", "createdAt": "2026-12-05T22:02:11.398Z",
		"accessTokens": [{"_id": "2", "displayName": "deploy", "role": "fineGrained", "permissions": ["repo.write"]}]}`)
	account, err := c.GetServiceAccount(context.Background(), "acme", "1")
	if err != nil {
		t.Fatal(err)
	}
	if token := account.Token("2"); token == nil || token.DisplayName != "deploy" || !reflect.DeepEqual(token.Permissions, []string{"repo.write"}) {
		t.Errorf("token: got %+v", token)
	}
	if account.Token("3") != nil || account.Name != "ci" || account.User != "acme-ci" {
		t.Errorf("got %+v", account)
	}
	expectCall(t, calls, http.MethodGet, "/api/organizations/acme/service-accounts/1", nil)

	c, calls = record(t, http.StatusOK, ``)
	if err := c.DeleteServiceAccount(context.Background(), "acme", "1"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/organizations/acme/service-accounts/1", nil)
}

func TestServiceAccountTokens(t *testing.T) {
	c, calls := record(t, http.StatusCreated, `{"token": "hf_secret", "tokenInfo": {"_id": "2", "displayName": "deploy", "permissions": ["repo.write"]}}`)
	secret, token, err := c.CreateServiceAccountToken(context.Background(), "acme", "1", "deploy", []string{"repo.write"})
	if err != nil {
		t.Fatal(err)
	}
	if secret != "hf_secret" || token.ID != "2" || token.DisplayName != "deploy" {
		t.Errorf("got %q %+v", secret, token)
	}
	body := map[string]any{"displayName": "deploy", "permissions": []string{"repo.write"}}
	expectCall(t, calls, http.MethodPost, "/api/organizations/acme/service-accounts/1/tokens", body)

	c, calls = record(t, http.StatusOK, `{"_id": "2"}`)
	if err := c.UpdateServiceAccountToken(context.Background(), "acme", "1", "2", "deploy", []string{"repo.write"}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPatch, "/api/organizations/acme/service-accounts/1/tokens/2", body)

	c, calls = record(t, http.StatusOK, ``)
	if err := c.DeleteServiceAccountToken(context.Background(), "acme", "1", "2"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/organizations/acme/service-accounts/1/tokens/2", nil)
}
