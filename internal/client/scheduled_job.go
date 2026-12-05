// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
	"net/url"
)

// JobSpec is what a scheduled job runs: a Docker image or a Space, on a
// hardware flavor.
type JobSpec struct {
	DockerImage string
	SpaceID     string
	Command     []string
	Arguments   []string
	Environment map[string]string
	// Secrets is only sent: the Hub answers with SecretNames.
	Secrets     map[string]string
	SecretNames []string
	Flavor      string
	// TimeoutSeconds is zero for the default of the Hub.
	TimeoutSeconds int64
	Labels         map[string]string
}

// ScheduledJob is a job the Hub runs on a CRON schedule.
type ScheduledJob struct {
	ID          string
	Schedule    string
	Suspend     bool
	Concurrency bool
	Spec        JobSpec
}

// jobSpecRequest is a job as it is sent to the Hub.
type jobSpecRequest struct {
	DockerImage    string            `json:"dockerImage,omitempty"`
	SpaceID        string            `json:"spaceId,omitempty"`
	Command        []string          `json:"command,omitempty"`
	Arguments      []string          `json:"arguments,omitempty"`
	Environment    map[string]string `json:"environment,omitempty"`
	Secrets        map[string]string `json:"secrets,omitempty"`
	Flavor         string            `json:"flavor"`
	TimeoutSeconds int64             `json:"timeoutSeconds,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

// scheduledJobResponse is a scheduled job as the Hub describes it: the
// secrets are their names and the timeout has another name.
type scheduledJobResponse struct {
	ID          string `json:"id"`
	Schedule    string `json:"schedule"`
	Suspend     bool   `json:"suspend"`
	Concurrency bool   `json:"concurrency"`
	JobSpec     struct {
		DockerImage string            `json:"dockerImage"`
		SpaceID     string            `json:"spaceId"`
		Command     []string          `json:"command"`
		Arguments   []string          `json:"arguments"`
		Environment map[string]string `json:"environment"`
		Secrets     []string          `json:"secrets"`
		Flavor      string            `json:"flavor"`
		Timeout     float64           `json:"timeout"`
		Labels      map[string]string `json:"labels"`
	} `json:"jobSpec"`
}

func (r scheduledJobResponse) job() *ScheduledJob {
	return &ScheduledJob{
		ID: r.ID, Schedule: r.Schedule, Suspend: r.Suspend, Concurrency: r.Concurrency,
		Spec: JobSpec{
			DockerImage: r.JobSpec.DockerImage, SpaceID: r.JobSpec.SpaceID,
			Command: r.JobSpec.Command, Arguments: r.JobSpec.Arguments,
			Environment: r.JobSpec.Environment, SecretNames: r.JobSpec.Secrets,
			Flavor: r.JobSpec.Flavor, TimeoutSeconds: int64(r.JobSpec.Timeout), Labels: r.JobSpec.Labels,
		},
	}
}

func scheduledJobsPath(namespace string) string {
	return "/api/scheduled-jobs/" + url.PathEscape(namespace)
}

func scheduledJobPath(namespace, id string) string {
	return scheduledJobsPath(namespace) + "/" + url.PathEscape(id)
}

// CreateScheduledJob schedules a job in a namespace.
func (c *Client) CreateScheduledJob(ctx context.Context, namespace string, job ScheduledJob) (*ScheduledJob, error) {
	body := struct {
		JobSpec     jobSpecRequest `json:"jobSpec"`
		Schedule    string         `json:"schedule"`
		Suspend     bool           `json:"suspend"`
		Concurrency bool           `json:"concurrency"`
	}{
		JobSpec: jobSpecRequest{
			DockerImage: job.Spec.DockerImage, SpaceID: job.Spec.SpaceID,
			Command: job.Spec.Command, Arguments: job.Spec.Arguments,
			Environment: job.Spec.Environment, Secrets: job.Spec.Secrets,
			Flavor: job.Spec.Flavor, TimeoutSeconds: job.Spec.TimeoutSeconds, Labels: job.Spec.Labels,
		},
		Schedule: job.Schedule, Suspend: job.Suspend, Concurrency: job.Concurrency,
	}
	var created scheduledJobResponse
	if err := c.do(ctx, http.MethodPost, scheduledJobsPath(namespace), body, &created); err != nil {
		return nil, err
	}
	return created.job(), nil
}

// GetScheduledJob reads a scheduled job of a namespace: a missing one is a
// not-found error. It is looked for in the list of the namespace, because
// the Hub still describes a deleted job that is asked by its identifier.
func (c *Client) GetScheduledJob(ctx context.Context, namespace, id string) (*ScheduledJob, error) {
	var jobs []scheduledJobResponse
	if err := c.do(ctx, http.MethodGet, scheduledJobsPath(namespace), nil, &jobs); err != nil {
		return nil, err
	}
	for _, job := range jobs {
		if job.ID == id {
			return job.job(), nil
		}
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no scheduled job " + id + " in " + namespace}
}

// SetScheduledJobSchedule changes the CRON schedule of a job.
func (c *Client) SetScheduledJobSchedule(ctx context.Context, namespace, id, schedule string) error {
	return c.do(ctx, http.MethodPost, scheduledJobPath(namespace, id)+"/schedule", map[string]string{"schedule": schedule}, nil)
}

// SetScheduledJobLabels replaces the labels of a job.
func (c *Client) SetScheduledJobLabels(ctx context.Context, namespace, id string, labels map[string]string) error {
	if labels == nil {
		labels = map[string]string{}
	}
	return c.do(ctx, http.MethodPut, scheduledJobPath(namespace, id)+"/labels", map[string]map[string]string{"labels": labels}, nil)
}

// SuspendScheduledJob pauses a job, or resumes it. The Hub answers with
// text.
func (c *Client) SuspendScheduledJob(ctx context.Context, namespace, id string, suspend bool) error {
	action := "/resume"
	if suspend {
		action = "/suspend"
	}
	_, err := c.send(ctx, http.MethodPost, scheduledJobPath(namespace, id)+action, "", nil)
	return err
}

// DeleteScheduledJob deletes a scheduled job.
func (c *Client) DeleteScheduledJob(ctx context.Context, namespace, id string) error {
	_, err := c.send(ctx, http.MethodDelete, scheduledJobPath(namespace, id), "", nil)
	return err
}
