// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// ServiceAccount is a service account of an organization: a user that is
// not a person, with its own access tokens.
type ServiceAccount struct {
	ID string `json:"_id"`
	// User is the name of the account on the Hub.
	User        string                `json:"user"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Tokens      []ServiceAccountToken `json:"accessTokens"`
}

// ServiceAccountToken is an access token of a service account, without its
// secret.
type ServiceAccountToken struct {
	ID          string   `json:"_id"`
	DisplayName string   `json:"displayName"`
	Permissions []string `json:"permissions"`
}

// Token returns a token of the account, or nil.
func (a *ServiceAccount) Token(id string) *ServiceAccountToken {
	for i := range a.Tokens {
		if a.Tokens[i].ID == id {
			return &a.Tokens[i]
		}
	}
	return nil
}

func serviceAccountPath(org, id string) string {
	return orgPath(org) + "/service-accounts/" + url.PathEscape(id)
}

// CreateServiceAccount creates a service account in an organization.
func (c *Client) CreateServiceAccount(ctx context.Context, org, name, description string) (*ServiceAccount, error) {
	body := map[string]string{"name": name}
	if description != "" {
		body["description"] = description
	}
	// The answer names the account fullname, where the other calls say name.
	var created struct {
		ServiceAccount
		Fullname string `json:"fullname"`
	}
	if err := c.do(ctx, http.MethodPost, orgPath(org)+"/service-accounts", body, &created); err != nil {
		return nil, err
	}
	if created.Name == "" {
		created.Name = created.Fullname
	}
	return &created.ServiceAccount, nil
}

// GetServiceAccount reads a service account and its tokens.
func (c *Client) GetServiceAccount(ctx context.Context, org, id string) (*ServiceAccount, error) {
	var account ServiceAccount
	if err := c.do(ctx, http.MethodGet, serviceAccountPath(org, id), nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// DeleteServiceAccount deletes a service account and its tokens.
func (c *Client) DeleteServiceAccount(ctx context.Context, org, id string) error {
	_, err := c.send(ctx, http.MethodDelete, serviceAccountPath(org, id), "", nil)
	return err
}

// CreateServiceAccountToken creates an access token of a service account
// and returns its secret, which the Hub never tells again.
func (c *Client) CreateServiceAccountToken(ctx context.Context, org, account, displayName string, permissions []string) (string, *ServiceAccountToken, error) {
	var created struct {
		Token     string              `json:"token"`
		TokenInfo ServiceAccountToken `json:"tokenInfo"`
	}
	err := c.do(ctx, http.MethodPost, serviceAccountPath(org, account)+"/tokens",
		map[string]any{"displayName": displayName, "permissions": permissions}, &created)
	if err != nil {
		return "", nil, err
	}
	return created.Token, &created.TokenInfo, nil
}

// UpdateServiceAccountToken changes the name and the permissions of a
// token of a service account.
func (c *Client) UpdateServiceAccountToken(ctx context.Context, org, account, id, displayName string, permissions []string) error {
	return c.do(ctx, http.MethodPatch, serviceAccountPath(org, account)+"/tokens/"+url.PathEscape(id),
		map[string]any{"displayName": displayName, "permissions": permissions}, nil)
}

// DeleteServiceAccountToken deletes a token of a service account.
func (c *Client) DeleteServiceAccountToken(ctx context.Context, org, account, id string) error {
	_, err := c.send(ctx, http.MethodDelete, serviceAccountPath(org, account)+"/tokens/"+url.PathEscape(id), "", nil)
	return err
}
