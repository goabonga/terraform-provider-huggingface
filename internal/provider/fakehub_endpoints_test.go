// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"slices"
	"sort"
	"strings"
)

// The fake Hub also serves the Inference Endpoints API, which is another
// service than the Hub: /v2/endpoint/{namespace}[/{name}], as its OpenAPI
// description tells it. What that description does not tell is made up: the
// statuses of the errors, the address of an endpoint that has none yet, and
// the models below.
const (
	// fakeEndpointRevision is the commit the API gives an endpoint that
	// asks for none.
	fakeEndpointRevision = "6c0e6080953db56375760c0471a8c5f2929baf11"
	// fakeBrokenModel is a model no endpoint manages to serve.
	fakeBrokenModel = "acme/broken"
	// fakeSlowModel is a model an endpoint never finishes loading.
	fakeSlowModel = "acme/slow"
)

// fakeGeoRegions is where the API runs the endpoints of a broad region.
var fakeGeoRegions = map[string]string{"us": "us-east-1", "eu": "eu-west-1"}

// fakeEndpoint is an endpoint of the fake Inference Endpoints API.
type fakeEndpoint struct {
	Namespace    string
	Name         string
	Type         string
	Vendor       string
	Region       string
	GeoRegion    string
	Accelerator  string
	InstanceType string
	InstanceSize string
	MinReplica   int64
	MaxReplica   int64
	// ScaleToZeroTimeout is zero for an endpoint that keeps a replica.
	ScaleToZeroTimeout int64
	Repository         string
	Revision           string
	Framework          string
	Task               string
	// Image is the container as it was sent: an object named after its
	// kind.
	Image map[string]map[string]any
	// State moves on every time the endpoint is read, like the one of an
	// endpoint that starts.
	State string
	// Created and Updated are the body of the request that created the
	// endpoint and the one of its last change; Updates counts the changes.
	Created string
	Updated string
	Updates int
}

// fakeEndpointRequest is what a creation and a change send: a change only
// sends what it changes.
type fakeEndpointRequest struct {
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	Provider *struct {
		Vendor string `json:"vendor"`
		Region string `json:"region"`
	} `json:"provider"`
	Compute struct {
		Accelerator  *string `json:"accelerator"`
		InstanceType *string `json:"instanceType"`
		InstanceSize *string `json:"instanceSize"`
		GeoRegion    *string `json:"geoRegion"`
		Scaling      struct {
			MinReplica         *int64 `json:"minReplica"`
			MaxReplica         *int64 `json:"maxReplica"`
			ScaleToZeroTimeout *int64 `json:"scaleToZeroTimeout"`
		} `json:"scaling"`
	} `json:"compute"`
	Model struct {
		Repository *string                   `json:"repository"`
		Revision   *string                   `json:"revision"`
		Framework  *string                   `json:"framework"`
		Task       *string                   `json:"task"`
		Image      map[string]map[string]any `json:"image"`
	} `json:"model"`
}

// apply writes what a request sends into the endpoint and gives it what
// the API chooses when nobody does. It returns why the API refuses the
// result, or nothing.
func (e *fakeEndpoint) apply(req fakeEndpointRequest) string {
	for to, from := range map[*string]*string{
		&e.Type: req.Type, &e.Accelerator: req.Compute.Accelerator, &e.InstanceType: req.Compute.InstanceType,
		&e.InstanceSize: req.Compute.InstanceSize, &e.Repository: req.Model.Repository, &e.Revision: req.Model.Revision,
		&e.Framework: req.Model.Framework, &e.Task: req.Model.Task,
	} {
		if from != nil {
			*to = *from
		}
	}
	if req.Provider != nil {
		e.Vendor, e.Region, e.GeoRegion = req.Provider.Vendor, req.Provider.Region, ""
	}
	if geo := req.Compute.GeoRegion; geo != nil {
		region, known := fakeGeoRegions[*geo]
		if !known {
			return "No compute in the geo region " + *geo
		}
		e.Vendor, e.Region, e.GeoRegion = "aws", region, *geo
	}
	if e.Vendor == "" {
		e.Vendor, e.Region = "aws", "us-east-1"
	}
	if e.Revision == "" {
		e.Revision = fakeEndpointRevision
	}
	if req.Model.Image != nil {
		e.Image = req.Model.Image
	}
	if len(e.Image) != 1 {
		return "Invalid image"
	}
	for kind, container := range e.Image {
		if url, _ := container["url"].(string); url == "" && kind != "huggingface" && kind != "huggingfaceNeuron" {
			return "The " + kind + " image needs a url"
		}
	}
	if !slices.Contains([]string{"public", "authenticated", "private"}, e.Type) {
		return "Invalid endpoint type"
	}
	scaling := req.Compute.Scaling
	if scaling.MinReplica != nil {
		e.MinReplica = *scaling.MinReplica
	}
	if scaling.MaxReplica != nil {
		e.MaxReplica = *scaling.MaxReplica
	}
	if scaling.ScaleToZeroTimeout != nil {
		e.ScaleToZeroTimeout = *scaling.ScaleToZeroTimeout
	}
	switch {
	case e.MaxReplica < e.MinReplica:
		return "maxReplica is lower than minReplica"
	case e.MinReplica > 0 && scaling.ScaleToZeroTimeout != nil:
		return "scaleToZeroTimeout requires minReplica=0"
	case e.MinReplica > 0:
		e.ScaleToZeroTimeout = 0
	case e.ScaleToZeroTimeout == 0:
		e.ScaleToZeroTimeout = 15
	}
	return ""
}

// advance moves the endpoint one step towards what it becomes.
func (e *fakeEndpoint) advance() {
	switch {
	case e.State == "pending":
		e.State = "initializing"
	case e.State == "initializing" && e.Repository == fakeBrokenModel:
		e.State = "failed"
	case e.State == "initializing" && e.Repository != fakeSlowModel:
		e.State = "running"
	case e.State == "updating" && e.Repository == fakeBrokenModel:
		e.State = "updateFailed"
	case e.State == "updating":
		e.State = "running"
	}
}

// describe is an endpoint as the API describes it, with what the provider
// does not read.
func (e *fakeEndpoint) describe() map[string]any {
	nullable := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	scaling := map[string]any{"minReplica": e.MinReplica, "maxReplica": e.MaxReplica, "scaleToZeroTimeout": nil, "measure": nil}
	if e.ScaleToZeroTimeout > 0 {
		scaling["scaleToZeroTimeout"] = e.ScaleToZeroTimeout
	}
	account := map[string]string{"id": "42", "name": fakeHubUser}
	status := map[string]any{
		"createdAt": "2026-12-05T22:02:11.398Z", "updatedAt": "2026-12-05T22:02:11.398Z",
		"createdBy": account, "updatedBy": account,
		"state": e.State, "message": "Endpoint is " + e.State, "errorMessage": nil,
		"url": "", "readyReplica": 0, "targetReplica": e.MinReplica,
	}
	if e.State != "pending" {
		status["url"] = "https://" + e.Name + ".endpoints.example"
	}
	if e.State == "failed" || e.State == "updateFailed" {
		status["errorMessage"] = "The model cannot be loaded"
	}
	return map[string]any{
		"name": e.Name, "type": e.Type,
		"provider": map[string]string{"vendor": e.Vendor, "region": e.Region},
		"compute": map[string]any{
			"id":          strings.Join([]string{e.Vendor, e.Region, e.InstanceType, e.InstanceSize}, "-"),
			"accelerator": e.Accelerator, "instanceType": e.InstanceType, "instanceSize": e.InstanceSize,
			"geoRegion": nullable(e.GeoRegion), "scaling": scaling,
		},
		"model": map[string]any{
			"repository": e.Repository, "revision": e.Revision, "framework": e.Framework, "task": nullable(e.Task),
			"image": e.Image, "env": map[string]string{}, "secrets": map[string]string{},
		},
		"experimentalFeatures": map[string]any{}, "notifications": map[string]bool{"email": false, "push": false},
		"healthRoute": "/health", "tags": []string{}, "status": status,
	}
}

// endpoint returns a copy of an endpoint, or nil: id is namespace/name.
func (h *fakeHub) endpoint(id string) *fakeEndpoint {
	h.mu.Lock()
	defer h.mu.Unlock()
	if e, ok := h.endpoints[id]; ok {
		found := *e
		return &found
	}
	return nil
}

// endpointIDs lists the endpoints: namespace/name.
func (h *fakeHub) endpointIDs() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]string, 0, len(h.endpoints))
	for id := range h.endpoints {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// changeEndpoint changes an endpoint outside of the configuration; without
// a change, it deletes it.
func (h *fakeHub) changeEndpoint(id string, change func(*fakeEndpoint)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if change == nil {
		delete(h.endpoints, id)
		return
	}
	change(h.endpoints[id])
}

// serveEndpoints answers /v2/endpoint/{namespace}[/{name}] like the
// Inference Endpoints API, and returns false for another address. The API
// takes a creation and a change at once: the endpoint is pending or
// updating in its answer, and gets further every time it is read.
func (h *fakeHub) serveEndpoints(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/v2/endpoint/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	namespace := parts[0]
	if namespace != fakeHubUser && namespace != fakeHubOrg {
		h.fail(w, http.StatusForbidden, "Forbidden")
		return true
	}
	var req fakeEndpointRequest
	if len(raw) > 0 && json.Unmarshal(raw, &req) != nil {
		h.fail(w, http.StatusBadRequest, "Invalid input")
		return true
	}
	if len(parts) == 1 {
		if r.Method != http.MethodPost {
			h.fail(w, http.StatusNotFound, "Not found")
			return true
		}
		compute, model := req.Compute, req.Model
		if req.Name == nil || req.Type == nil || compute.Accelerator == nil || compute.InstanceType == nil ||
			compute.InstanceSize == nil || compute.Scaling.MinReplica == nil || compute.Scaling.MaxReplica == nil ||
			model.Repository == nil || model.Framework == nil || model.Image == nil {
			h.fail(w, http.StatusBadRequest, "Invalid input")
			return true
		}
		if !inferenceEndpointName.MatchString(*req.Name) {
			h.fail(w, http.StatusBadRequest, "Invalid endpoint name")
			return true
		}
		id := namespace + "/" + *req.Name
		if _, exists := h.endpoints[id]; exists {
			h.fail(w, http.StatusConflict, "An endpoint already has this name")
			return true
		}
		e := &fakeEndpoint{Namespace: namespace, Name: *req.Name, State: "pending", Created: string(raw)}
		if refusal := e.apply(req); refusal != "" {
			h.fail(w, http.StatusBadRequest, refusal)
			return true
		}
		h.endpoints[id] = e
		_ = json.NewEncoder(w).Encode(e.describe())
		return true
	}
	e, exists := h.endpoints[namespace+"/"+parts[1]]
	if !exists || len(parts) > 2 {
		h.fail(w, http.StatusNotFound, "Endpoint not found")
		return true
	}
	switch r.Method {
	case http.MethodGet:
		e.advance()
		_ = json.NewEncoder(w).Encode(e.describe())
	case http.MethodPut:
		updated := *e
		if refusal := updated.apply(req); refusal != "" {
			h.fail(w, http.StatusBadRequest, refusal)
			return true
		}
		updated.State, updated.Updated, updated.Updates = "updating", string(raw), e.Updates+1
		*e = updated
		_ = json.NewEncoder(w).Encode(e.describe())
	case http.MethodDelete:
		delete(h.endpoints, namespace+"/"+parts[1])
		_, _ = w.Write([]byte("{}"))
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
	return true
}
