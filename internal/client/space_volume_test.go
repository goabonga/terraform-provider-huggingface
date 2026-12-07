// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetSpaceVolumes(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"id": "alice/demo", "runtime": {"stage": "RUNNING", "volumes": [
		{"type": "bucket", "source": "alice/data", "mountPath": "/data", "readOnly": false, "configuredByUserId": "42"},
		{"type": "model", "source": "alice/bert", "mountPath": "/models", "readOnly": true, "revision": "v1", "path": "onnx"}
	]}}`)
	got, err := c.GetSpaceVolumes(context.Background(), "alice/demo")
	if err != nil {
		t.Fatal(err)
	}
	no, yes := false, true
	want := []SpaceVolume{
		{Type: SpaceVolumeBucket, Source: "alice/data", MountPath: "/data", ReadOnly: &no},
		{Type: SpaceVolumeModel, Source: "alice/bert", MountPath: "/models", Revision: "v1", Path: "onnx", ReadOnly: &yes},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	expectCall(t, calls, http.MethodGet, "/api/spaces/alice/demo", nil)
}

func TestGetSpaceVolumesWithoutVolume(t *testing.T) {
	c, _ := record(t, http.StatusOK, `{"id": "alice/demo", "runtime": {"stage": "RUNNING"}}`)
	got, err := c.GetSpaceVolumes(context.Background(), "alice/demo")
	if err != nil || len(got) != 0 {
		t.Errorf("got %+v (%v), want no volume", got, err)
	}
}

func TestSetSpaceVolumes(t *testing.T) {
	c, calls := record(t, http.StatusOK, `{"volumes": [
		{"type": "bucket", "source": "alice/data", "mountPath": "/data", "readOnly": false},
		{"type": "dataset", "source": "alice/reviews", "mountPath": "/reviews", "readOnly": true, "path": "train"}
	]}`)
	yes := true
	got, err := c.SetSpaceVolumes(context.Background(), "alice/demo", []SpaceVolume{
		{Type: SpaceVolumeBucket, Source: "alice/data", MountPath: "/data"},
		{Type: SpaceVolumeDataset, Source: "alice/reviews", MountPath: "/reviews", Path: "train", ReadOnly: &yes},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The Hub answers what it decided for the volumes that did not say.
	if len(got) != 2 || got[0].ReadOnly == nil || *got[0].ReadOnly || got[1].ReadOnly == nil || !*got[1].ReadOnly {
		t.Errorf("got %+v", got)
	}
	expectCall(t, calls, http.MethodPut, "/api/spaces/alice/demo/volumes", map[string]any{
		"volumes": []map[string]any{
			{"type": "bucket", "source": "alice/data", "mountPath": "/data"},
			{"type": "dataset", "source": "alice/reviews", "mountPath": "/reviews", "path": "train", "readOnly": true},
		},
	})
}

func TestDeleteSpaceVolumes(t *testing.T) {
	// The Hub answers a deletion with a body that is not JSON.
	c, calls := record(t, http.StatusOK, "OK")
	if err := c.DeleteSpaceVolumes(context.Background(), "alice/demo"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/spaces/alice/demo/volumes", nil)
}
