// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// hubClient returns the client of the Hub the provider gave to a resource
// or a data source. It is nil, without an error, before the provider is
// configured.
func hubClient(data any, diags *diag.Diagnostics) *client.Client {
	if data == nil {
		return nil
	}
	hub, ok := data.(*client.Client)
	if !ok {
		diags.AddError("Unexpected provider data",
			fmt.Sprintf("Got %T instead of the client of the Hub. This is a bug of the provider: "+
				"please report it.", data))
		return nil
	}
	return hub
}

// addHubError reports a failed call to the Hub: what failed, why, and what
// to do when the cause is the token.
func addHubError(diags *diag.Diagnostics, summary string, err error) {
	var failure *client.Error
	detail := err.Error()
	switch {
	case errors.Is(err, client.ErrNoToken):
		detail = "The provider has no access token. " +
			"Set the token attribute of the provider or the HF_TOKEN environment variable."
	case errors.As(err, &failure) && failure.StatusCode == http.StatusUnauthorized:
		detail += ". The Hub rejected the access token of the provider: " +
			"check the token attribute of the provider or the HF_TOKEN environment variable."
	case errors.As(err, &failure) && failure.StatusCode == http.StatusForbidden:
		detail += ". The access token of the provider is not allowed to do this: " +
			"it needs the write role, or the matching fine-grained permission, on the namespace."
	}
	diags.AddError(summary, detail)
}
