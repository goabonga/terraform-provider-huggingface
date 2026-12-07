// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

// DefaultInferenceEndpointsEndpoint is the address of the Inference
// Endpoints API. It is not part of the Hub: it has its own address and takes
// the same access tokens.
const DefaultInferenceEndpointsEndpoint = "https://api.endpoints.huggingface.cloud"

// SetInferenceEndpointsEndpoint makes the client call the Inference
// Endpoints API at endpoint, an absolute http or https URL, in place of
// DefaultInferenceEndpointsEndpoint.
func (c *Client) SetInferenceEndpointsEndpoint(endpoint string) error {
	api, err := New(endpoint, c.token, c.userAgent)
	if err != nil {
		return err
	}
	c.inferenceEndpoints = api.endpoint
	return nil
}

// InferenceEndpointsEndpoint is the address of the Inference Endpoints API
// of the client, without a trailing slash.
func (c *Client) InferenceEndpointsEndpoint() string {
	return c.inferenceEndpoints
}
