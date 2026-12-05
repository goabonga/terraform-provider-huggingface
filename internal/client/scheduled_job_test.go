// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

const scheduledJobAnswer = `{
	"type": "scheduled-job", "id": "6b1489e35f905d98005d0042", "createdAt": "2026-12-05T22:02:11.398Z",
	"schedule": "0 0 29 2 *", "suspend": true, "concurrency": false,
	"status": {"lastJob": null, "nextJobRunAt": "2028-02-29T00:00:00Z"},
	"jobSpec": {"dockerImage": "ubuntu:24.04", "environment": {"MODE": "fast"}, "arguments": ["world"],
		"command": ["echo", "hello"], "flavor": "cpu-basic", "arch": "amd64", "timeout": 60, "retry": 0,
		"volumes": [], "secrets": ["TOKEN"], "labels": {"team": "ml"}}
}`

var scheduledJob = &ScheduledJob{
	ID: "6b1489e35f905d98005d0042", Schedule: "0 0 29 2 *", Suspend: true,
	Spec: JobSpec{
		DockerImage: "ubuntu:24.04", Command: []string{"echo", "hello"}, Arguments: []string{"world"},
		Environment: map[string]string{"MODE": "fast"}, SecretNames: []string{"TOKEN"},
		Flavor: "cpu-basic", TimeoutSeconds: 60, Labels: map[string]string{"team": "ml"},
	},
}

func TestCreateScheduledJob(t *testing.T) {
	c, calls := record(t, http.StatusOK, scheduledJobAnswer)
	wanted := *scheduledJob
	wanted.Spec.SecretNames = nil
	wanted.Spec.Secrets = map[string]string{"TOKEN": "s3cret"}
	got, err := c.CreateScheduledJob(context.Background(), "alice", wanted)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, scheduledJob) {
		t.Errorf("got %+v, want %+v", got, scheduledJob)
	}
	expectCall(t, calls, http.MethodPost, "/api/scheduled-jobs/alice", map[string]any{
		"jobSpec": map[string]any{
			"dockerImage": "ubuntu:24.04", "command": []string{"echo", "hello"}, "arguments": []string{"world"},
			"environment": map[string]string{"MODE": "fast"}, "secrets": map[string]string{"TOKEN": "s3cret"},
			"flavor": "cpu-basic", "timeoutSeconds": 60, "labels": map[string]string{"team": "ml"},
		},
		"schedule": "0 0 29 2 *", "suspend": true, "concurrency": false,
	})
}

// A job is read in the list of its namespace.
func TestGetScheduledJob(t *testing.T) {
	c, calls := record(t, http.StatusOK, `[{"id": "1", "schedule": "@daily", "jobSpec": {"flavor": "cpu-basic"}}, `+scheduledJobAnswer+`]`)
	got, err := c.GetScheduledJob(context.Background(), "alice", "6b1489e35f905d98005d0042")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, scheduledJob) {
		t.Errorf("got %+v, want %+v", got, scheduledJob)
	}
	expectCall(t, calls, http.MethodGet, "/api/scheduled-jobs/alice", nil)

	c, _ = record(t, http.StatusOK, `[]`)
	if _, err := c.GetScheduledJob(context.Background(), "alice", "1"); !IsNotFound(err) {
		t.Errorf("got %v, want a not found error", err)
	}
}

func TestSetScheduledJobSchedule(t *testing.T) {
	c, calls := record(t, http.StatusOK, scheduledJobAnswer)
	if err := c.SetScheduledJobSchedule(context.Background(), "alice", "1", "@daily"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPost, "/api/scheduled-jobs/alice/1/schedule", map[string]any{"schedule": "@daily"})
}

// No label is sent as an empty object: it removes the labels.
func TestSetScheduledJobLabels(t *testing.T) {
	c, calls := record(t, http.StatusOK, scheduledJobAnswer)
	if err := c.SetScheduledJobLabels(context.Background(), "alice", "1", nil); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodPut, "/api/scheduled-jobs/alice/1/labels", map[string]any{"labels": map[string]string{}})
}

// The Hub answers a suspension and a deletion with something else than the
// job.
func TestSuspendAndDeleteScheduledJob(t *testing.T) {
	for suspend, action := range map[bool]string{true: "suspend", false: "resume"} {
		c, calls := record(t, http.StatusOK, `OK`)
		if err := c.SuspendScheduledJob(context.Background(), "alice", "1", suspend); err != nil {
			t.Fatal(err)
		}
		expectCall(t, calls, http.MethodPost, "/api/scheduled-jobs/alice/1/"+action, nil)
	}
	c, calls := record(t, http.StatusOK, `{"message": "Scheduled job deleted successfully"}`)
	if err := c.DeleteScheduledJob(context.Background(), "alice", "1"); err != nil {
		t.Fatal(err)
	}
	expectCall(t, calls, http.MethodDelete, "/api/scheduled-jobs/alice/1", nil)
}
