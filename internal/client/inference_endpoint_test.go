// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// inferenceEndpointAnswer is an endpoint as the API describes it, with what
// the client does not read.
const inferenceEndpointAnswer = `{
	"name": "my-endpoint", "type": "authenticated",
	"provider": {"vendor": "aws", "region": "us-east-1"},
	"compute": {"id": "aws-us-east-1-intel-spr-x1", "accelerator": "cpu", "instanceType": "intel-spr",
		"instanceSize": "x1", "geoRegion": null,
		"scaling": {"minReplica": 0, "maxReplica": 1, "scaleToZeroTimeout": 15, "measure": null}},
	"model": {"repository": "acme/tiny", "revision": "6c0e6080953db56375760c0471a8c5f2929baf11",
		"framework": "pytorch", "task": "text-classification", "image": {"huggingface": {}},
		"env": {}, "secrets": {}},
	"experimentalFeatures": {}, "notifications": {"email": false, "push": false},
	"healthRoute": "/health", "tags": [],
	"status": {"createdAt": "2026-12-05T22:02:11.398Z", "updatedAt": "2026-12-05T22:02:11.398Z",
		"createdBy": {"id": "42", "name": "alice"}, "updatedBy": {"id": "42", "name": "alice"},
		"state": "failed", "message": "Endpoint failed to start", "errorMessage": "out of memory",
		"url": "https://abc.endpoints.huggingface.cloud", "readyReplica": 0, "targetReplica": 1}
}`

func inferenceEndpoint() *InferenceEndpoint {
	timeout := int64(15)
	return &InferenceEndpoint{
		Name: "my-endpoint", Type: "authenticated",
		Provider: &InferenceEndpointProvider{Vendor: "aws", Region: "us-east-1"},
		Compute: InferenceEndpointCompute{
			Accelerator: "cpu", InstanceType: "intel-spr", InstanceSize: "x1",
			Scaling: InferenceEndpointScaling{MinReplica: 0, MaxReplica: 1, ScaleToZeroTimeout: &timeout},
		},
		Model: InferenceEndpointModel{
			Repository: "acme/tiny", Revision: "6c0e6080953db56375760c0471a8c5f2929baf11",
			Framework: "pytorch", Task: "text-classification", Image: InferenceEndpointImage{Kind: "huggingface"},
		},
		Status: InferenceEndpointStatus{
			State: "failed", Message: "Endpoint failed to start", ErrorMessage: "out of memory",
			URL: "https://abc.endpoints.huggingface.cloud",
		},
	}
}

// recordInferenceEndpoints is record with the server as the Inference
// Endpoints API of the client: a call to the Hub fails the test.
func recordInferenceEndpoints(t *testing.T, status int, response string) (*Client, *[]call) {
	t.Helper()
	c, calls := record(t, status, response)
	api := c.Endpoint()
	hub := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("request to the Hub: %s %s", r.Method, r.URL.Path)
	}))
	t.Cleanup(hub.Close)
	c.endpoint = hub.URL
	if err := c.SetInferenceEndpointsEndpoint(api); err != nil {
		t.Fatal(err)
	}
	return c, calls
}

// What is not set is not sent, but no replica at least is: it is how an
// endpoint scales to zero.
func TestCreateInferenceEndpoint(t *testing.T) {
	c, calls := recordInferenceEndpoints(t, http.StatusOK, inferenceEndpointAnswer)
	wanted := InferenceEndpoint{
		Name: "my-endpoint", Type: "authenticated",
		Compute: InferenceEndpointCompute{
			Accelerator: "cpu", InstanceType: "intel-spr", InstanceSize: "x1", GeoRegion: "us",
			Scaling: InferenceEndpointScaling{MinReplica: 0, MaxReplica: 1},
		},
		Model: InferenceEndpointModel{
			Repository: "acme/tiny", Framework: "pytorch", Image: InferenceEndpointImage{Kind: "huggingface"},
		},
	}
	got, err := c.CreateInferenceEndpoint(context.Background(), "alice", wanted)
	if err != nil {
		t.Fatal(err)
	}
	if want := inferenceEndpoint(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodPost, "/v2/endpoint/alice", map[string]any{
		"name": "my-endpoint", "type": "authenticated",
		"compute": map[string]any{
			"accelerator": "cpu", "instanceType": "intel-spr", "instanceSize": "x1", "geoRegion": "us",
			"scaling": map[string]any{"minReplica": 0, "maxReplica": 1},
		},
		"model": map[string]any{
			"repository": "acme/tiny", "framework": "pytorch", "image": map[string]any{"huggingface": map[string]any{}},
		},
	})
}

// The image is an object named after its kind.
func TestCreateInferenceEndpointWithACustomImage(t *testing.T) {
	c, calls := recordInferenceEndpoints(t, http.StatusOK, inferenceEndpointAnswer)
	timeout := int64(30)
	wanted := InferenceEndpoint{
		Name: "my-endpoint", Type: "public",
		Provider: &InferenceEndpointProvider{Vendor: "aws", Region: "us-east-1"},
		Compute: InferenceEndpointCompute{
			Accelerator: "gpu", InstanceType: "nvidia-t4", InstanceSize: "x1",
			Scaling: InferenceEndpointScaling{MinReplica: 0, MaxReplica: 2, ScaleToZeroTimeout: &timeout},
		},
		Model: InferenceEndpointModel{
			Repository: "acme/tiny", Revision: "6c0e6080953db56375760c0471a8c5f2929baf11",
			Framework: "custom", Task: "custom",
			Image: InferenceEndpointImage{Kind: "custom", URL: "ghcr.io/acme/server:1", HealthRoute: "/health", Port: 8080},
		},
	}
	if _, err := c.CreateInferenceEndpoint(context.Background(), "acme", wanted); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/v2/endpoint/acme", map[string]any{
		"name": "my-endpoint", "type": "public",
		"provider": map[string]any{"vendor": "aws", "region": "us-east-1"},
		"compute": map[string]any{
			"accelerator": "gpu", "instanceType": "nvidia-t4", "instanceSize": "x1",
			"scaling": map[string]any{"minReplica": 0, "maxReplica": 2, "scaleToZeroTimeout": 30},
		},
		"model": map[string]any{
			"repository": "acme/tiny", "revision": "6c0e6080953db56375760c0471a8c5f2929baf11",
			"framework": "custom", "task": "custom",
			"image": map[string]any{"custom": map[string]any{"url": "ghcr.io/acme/server:1", "healthRoute": "/health", "port": 8080}},
		},
	})
}

func TestInferenceEndpointImage(t *testing.T) {
	var image InferenceEndpointImage
	if err := json.Unmarshal([]byte(`{"tgi": {"url": "ghcr.io/huggingface/text-generation-inference:3", "healthRoute": null, "port": 80}}`), &image); err != nil {
		t.Fatal(err)
	}
	if want := (InferenceEndpointImage{Kind: "tgi", URL: "ghcr.io/huggingface/text-generation-inference:3", Port: 80}); image != want {
		t.Errorf("got %+v, want %+v", image, want)
	}
	for _, answer := range []string{`{}`, `{"tgi": {"url": "a"}, "custom": {"url": "b"}}`, `"huggingface"`} {
		if err := json.Unmarshal([]byte(answer), &image); err == nil {
			t.Errorf("%s: no error", answer)
		}
	}
	if _, err := json.Marshal(InferenceEndpointImage{}); err == nil {
		t.Error("an image without a kind: no error")
	}
}

func TestGetInferenceEndpoint(t *testing.T) {
	c, calls := recordInferenceEndpoints(t, http.StatusOK, inferenceEndpointAnswer)
	got, err := c.GetInferenceEndpoint(context.Background(), "alice", "my-endpoint")
	if err != nil {
		t.Fatal(err)
	}
	if want := inferenceEndpoint(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodGet, "/v2/endpoint/alice/my-endpoint", nil)

	c, _ = recordInferenceEndpoints(t, http.StatusNotFound, `{"error": "Endpoint not found"}`)
	if _, err := c.GetInferenceEndpoint(context.Background(), "alice", "my-endpoint"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

// Only what changes is sent, and no replica at least is a change.
func TestUpdateInferenceEndpoint(t *testing.T) {
	c, calls := recordInferenceEndpoints(t, http.StatusOK, inferenceEndpointAnswer)
	if _, err := c.UpdateInferenceEndpoint(context.Background(), "alice", "my-endpoint", InferenceEndpointUpdate{}); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/v2/endpoint/alice/my-endpoint", map[string]any{})

	c, calls = recordInferenceEndpoints(t, http.StatusOK, inferenceEndpointAnswer)
	zero := int64(0)
	got, err := c.UpdateInferenceEndpoint(context.Background(), "alice", "my-endpoint", InferenceEndpointUpdate{
		Type: "public",
		Compute: InferenceEndpointComputeUpdate{
			InstanceSize: "x2", Scaling: InferenceEndpointScalingUpdate{MinReplica: &zero},
		},
		Model: InferenceEndpointModelUpdate{Repository: "acme/small", Image: &InferenceEndpointImage{Kind: "huggingface"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := inferenceEndpoint(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodPut, "/v2/endpoint/alice/my-endpoint", map[string]any{
		"type":    "public",
		"compute": map[string]any{"instanceSize": "x2", "scaling": map[string]any{"minReplica": 0}},
		"model":   map[string]any{"repository": "acme/small", "image": map[string]any{"huggingface": map[string]any{}}},
	})
}

func TestDeleteInferenceEndpoint(t *testing.T) {
	c, calls := recordInferenceEndpoints(t, http.StatusOK, `{}`)
	if err := c.DeleteInferenceEndpoint(context.Background(), "alice", "my-endpoint"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/v2/endpoint/alice/my-endpoint", nil)
}

func TestInferenceEndpointsEndpoint(t *testing.T) {
	c, err := New(DefaultEndpoint, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.InferenceEndpointsEndpoint(); got != DefaultInferenceEndpointsEndpoint {
		t.Errorf("default: got %q, want %q", got, DefaultInferenceEndpointsEndpoint)
	}
	if err := c.SetInferenceEndpointsEndpoint("http://127.0.0.1:8080/"); err != nil {
		t.Fatal(err)
	}
	if got := c.InferenceEndpointsEndpoint(); got != "http://127.0.0.1:8080" {
		t.Errorf("got %q", got)
	}
	if got := c.Endpoint(); got != DefaultEndpoint {
		t.Errorf("the address of the Hub changed: got %q", got)
	}
	for _, endpoint := range []string{"", "api.endpoints.huggingface.cloud", "ftp://127.0.0.1", "https://"} {
		if err := c.SetInferenceEndpointsEndpoint(endpoint); err == nil {
			t.Errorf("SetInferenceEndpointsEndpoint(%q): no error", endpoint)
		}
	}
	if got := c.InferenceEndpointsEndpoint(); got != "http://127.0.0.1:8080" {
		t.Errorf("a rejected address replaced the one of the client: got %q", got)
	}
}
