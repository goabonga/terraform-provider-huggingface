// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"strconv"
)

// MaxInferenceSpendingLimit is the highest monthly spending limit of the
// inference providers the Hub accepts, in cents.
const MaxInferenceSpendingLimit = 200000

// SetInferenceSpendingLimit sets the monthly spending limit of the
// inference providers for the owner of the token, in cents. The Hub has no
// call to read it back.
func (c *Client) SetInferenceSpendingLimit(ctx context.Context, cents int64) error {
	_, err := c.send(ctx, http.MethodPut, "/api/settings/inference-providers/usage-limits",
		"application/json", []byte(`{"spendingLimitCents":`+strconv.FormatInt(cents, 10)+`}`))
	return err
}
