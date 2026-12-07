// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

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

// inferenceEndpointsAPI is the client with the Inference Endpoints API as
// the address of its calls: same token, same user agent, same HTTP client.
func (c *Client) inferenceEndpointsAPI() *Client {
	api := *c
	api.endpoint = c.inferenceEndpoints
	return &api
}

// InferenceEndpoint is a model deployed on dedicated hardware, as the
// Inference Endpoints API takes it and describes it.
type InferenceEndpoint struct {
	Name string `json:"name"`
	// Type is who may call the endpoint: public, authenticated or private.
	Type string `json:"type"`
	// Provider is where the endpoint runs. The API deprecates sending it for
	// Compute.GeoRegion, and always answers it.
	Provider *InferenceEndpointProvider `json:"provider,omitempty"`
	Compute  InferenceEndpointCompute   `json:"compute"`
	Model    InferenceEndpointModel     `json:"model"`
	// Status is only answered.
	Status InferenceEndpointStatus `json:"status,omitzero"`
}

// InferenceEndpointProvider is a region of a cloud vendor.
type InferenceEndpointProvider struct {
	Vendor string `json:"vendor"`
	Region string `json:"region"`
}

// InferenceEndpointCompute is the hardware of every replica of an endpoint
// and how many of them run.
type InferenceEndpointCompute struct {
	Accelerator  string `json:"accelerator"`
	InstanceType string `json:"instanceType"`
	InstanceSize string `json:"instanceSize"`
	// GeoRegion is the broad region the endpoint runs in, such as us; empty
	// leaves the choice to Provider or to the API.
	GeoRegion string                   `json:"geoRegion,omitempty"`
	Scaling   InferenceEndpointScaling `json:"scaling"`
}

// InferenceEndpointScaling is the number of replicas of an endpoint. With
// no replica at least, the endpoint scales to zero.
type InferenceEndpointScaling struct {
	MinReplica int64 `json:"minReplica"`
	MaxReplica int64 `json:"maxReplica"`
	// ScaleToZeroTimeout is the minutes without a request after which the
	// endpoint scales to zero; nil is the default of the API.
	ScaleToZeroTimeout *int64 `json:"scaleToZeroTimeout,omitempty"`
}

// InferenceEndpointModel is what an endpoint serves and the container that
// serves it.
type InferenceEndpointModel struct {
	Repository string `json:"repository"`
	// Revision is a commit of the repository; empty is the latest one.
	Revision  string                 `json:"revision,omitempty"`
	Framework string                 `json:"framework"`
	Task      string                 `json:"task,omitempty"`
	Image     InferenceEndpointImage `json:"image"`
}

// InferenceEndpointImage is the container of an endpoint. The API writes it
// as an object named after its kind, such as {"huggingface": {}} or
// {"custom": {"url": "..."}}.
type InferenceEndpointImage struct {
	// Kind is the name of the object: huggingface, tgi, tei, custom...
	Kind string
	// URL, HealthRoute and Port are those of the kinds that run an image
	// the endpoint names; zero values are left out.
	URL         string
	HealthRoute string
	Port        int64
}

// inferenceEndpointContainer is what the object of an image holds.
type inferenceEndpointContainer struct {
	URL         string `json:"url,omitempty"`
	HealthRoute string `json:"healthRoute,omitempty"`
	Port        int64  `json:"port,omitempty"`
}

// MarshalJSON writes the image as the API takes it.
func (i InferenceEndpointImage) MarshalJSON() ([]byte, error) {
	if i.Kind == "" {
		return nil, errors.New("inference endpoint image: no kind")
	}
	return json.Marshal(map[string]inferenceEndpointContainer{
		i.Kind: {URL: i.URL, HealthRoute: i.HealthRoute, Port: i.Port},
	})
}

// UnmarshalJSON reads the image as the API describes it.
func (i *InferenceEndpointImage) UnmarshalJSON(data []byte) error {
	var kinds map[string]*inferenceEndpointContainer
	if err := json.Unmarshal(data, &kinds); err != nil {
		return err
	}
	if len(kinds) != 1 {
		return fmt.Errorf("inference endpoint image: %d kinds, want 1", len(kinds))
	}
	for kind, container := range kinds {
		*i = InferenceEndpointImage{Kind: kind}
		if container != nil {
			i.URL, i.HealthRoute, i.Port = container.URL, container.HealthRoute, container.Port
		}
	}
	return nil
}

// InferenceEndpointStatus is what the API tells of the life of an endpoint.
type InferenceEndpointStatus struct {
	// State is pending, initializing, updating, updateFailed, running,
	// paused, failed or scaledToZero.
	State        string `json:"state"`
	Message      string `json:"message"`
	ErrorMessage string `json:"errorMessage"`
	// URL is the address the endpoint is called at.
	URL string `json:"url"`
}

// InferenceEndpointUpdate is a change of an endpoint: what is left to its
// zero value stays as it is.
type InferenceEndpointUpdate struct {
	Type     string                         `json:"type,omitempty"`
	Provider *InferenceEndpointProvider     `json:"provider,omitempty"`
	Compute  InferenceEndpointComputeUpdate `json:"compute,omitzero"`
	Model    InferenceEndpointModelUpdate   `json:"model,omitzero"`
}

// InferenceEndpointComputeUpdate is a change of the hardware of an endpoint.
type InferenceEndpointComputeUpdate struct {
	Accelerator  string                         `json:"accelerator,omitempty"`
	InstanceType string                         `json:"instanceType,omitempty"`
	InstanceSize string                         `json:"instanceSize,omitempty"`
	GeoRegion    string                         `json:"geoRegion,omitempty"`
	Scaling      InferenceEndpointScalingUpdate `json:"scaling,omitzero"`
}

// InferenceEndpointScalingUpdate is a change of the number of replicas of an
// endpoint. Zero is a number of replicas: what stays is nil.
type InferenceEndpointScalingUpdate struct {
	MinReplica         *int64 `json:"minReplica,omitempty"`
	MaxReplica         *int64 `json:"maxReplica,omitempty"`
	ScaleToZeroTimeout *int64 `json:"scaleToZeroTimeout,omitempty"`
}

// InferenceEndpointModelUpdate is a change of what an endpoint serves.
type InferenceEndpointModelUpdate struct {
	Repository string                  `json:"repository,omitempty"`
	Revision   string                  `json:"revision,omitempty"`
	Framework  string                  `json:"framework,omitempty"`
	Task       string                  `json:"task,omitempty"`
	Image      *InferenceEndpointImage `json:"image,omitempty"`
}

func inferenceEndpointsPath(namespace string) string {
	return "/v2/endpoint/" + url.PathEscape(namespace)
}

func inferenceEndpointPath(namespace, name string) string {
	return inferenceEndpointsPath(namespace) + "/" + url.PathEscape(name)
}

// CreateInferenceEndpoint deploys an endpoint in a namespace. The API
// answers as soon as it took the request: the endpoint starts afterwards.
func (c *Client) CreateInferenceEndpoint(ctx context.Context, namespace string, endpoint InferenceEndpoint) (*InferenceEndpoint, error) {
	var created InferenceEndpoint
	if err := c.inferenceEndpointsAPI().do(ctx, http.MethodPost, inferenceEndpointsPath(namespace), endpoint, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// GetInferenceEndpoint reads an endpoint of a namespace.
func (c *Client) GetInferenceEndpoint(ctx context.Context, namespace, name string) (*InferenceEndpoint, error) {
	var endpoint InferenceEndpoint
	if err := c.inferenceEndpointsAPI().do(ctx, http.MethodGet, inferenceEndpointPath(namespace, name), nil, &endpoint); err != nil {
		return nil, err
	}
	return &endpoint, nil
}

// UpdateInferenceEndpoint changes an endpoint. The API answers as soon as
// it took the request: the endpoint is updated afterwards.
func (c *Client) UpdateInferenceEndpoint(ctx context.Context, namespace, name string, update InferenceEndpointUpdate) (*InferenceEndpoint, error) {
	var updated InferenceEndpoint
	if err := c.inferenceEndpointsAPI().do(ctx, http.MethodPut, inferenceEndpointPath(namespace, name), update, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteInferenceEndpoint deletes an endpoint.
func (c *Client) DeleteInferenceEndpoint(ctx context.Context, namespace, name string) error {
	_, err := c.inferenceEndpointsAPI().send(ctx, http.MethodDelete, inferenceEndpointPath(namespace, name), "", nil)
	return err
}
