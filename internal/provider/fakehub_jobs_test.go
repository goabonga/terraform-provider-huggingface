// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

// fakeJob is a scheduled job of the fake Hub.
type fakeJob struct {
	Namespace   string
	ID          string
	Schedule    string
	Suspend     bool
	Concurrency bool
	Spec        fakeJobSpec
	// Deleted jobs are still described when they are asked by their
	// identifier, like on the Hub, but they are not listed.
	Deleted bool
}

// fakeJobSpec is a job as it is sent to the Hub.
type fakeJobSpec struct {
	DockerImage    string            `json:"dockerImage,omitempty"`
	SpaceID        string            `json:"spaceId,omitempty"`
	Command        []string          `json:"command,omitempty"`
	Arguments      []string          `json:"arguments,omitempty"`
	Environment    map[string]string `json:"environment"`
	Secrets        map[string]string `json:"secrets"`
	Flavor         string            `json:"flavor"`
	TimeoutSeconds int64             `json:"timeoutSeconds,omitempty"`
	Labels         map[string]string `json:"labels"`
}

// describe is a job as the Hub describes it: the names of its secrets, and
// its timeout under another name.
func (j *fakeJob) describe() map[string]any {
	secrets := []string{}
	for name := range j.Spec.Secrets {
		secrets = append(secrets, name)
	}
	sort.Strings(secrets)
	spec := map[string]any{"flavor": j.Spec.Flavor, "arch": "amd64", "retry": 0, "volumes": []string{}, "secrets": secrets}
	spec["environment"] = orEmpty(j.Spec.Environment)
	spec["labels"] = orEmpty(j.Spec.Labels)
	for key, value := range map[string]string{"dockerImage": j.Spec.DockerImage, "spaceId": j.Spec.SpaceID} {
		if value != "" {
			spec[key] = value
		}
	}
	if len(j.Spec.Command) > 0 {
		spec["command"] = j.Spec.Command
	}
	if len(j.Spec.Arguments) > 0 {
		spec["arguments"] = j.Spec.Arguments
	}
	if j.Spec.TimeoutSeconds > 0 {
		spec["timeout"] = j.Spec.TimeoutSeconds
	}
	return map[string]any{
		"type": "scheduled-job", "id": j.ID, "schedule": j.Schedule, "suspend": j.Suspend,
		"concurrency": j.Concurrency, "jobSpec": spec,
	}
}

func orEmpty(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// validSchedule tells whether the fake Hub takes a schedule: a shortcut
// or the five fields of a CRON expression.
func validSchedule(schedule string) bool {
	return strings.HasPrefix(schedule, "@") || len(strings.Fields(schedule)) == 5
}

// liveJobs returns copies of the scheduled jobs that are not deleted.
func (h *fakeHub) liveJobs() []fakeJob {
	h.mu.Lock()
	defer h.mu.Unlock()
	var live []fakeJob
	for _, job := range h.jobs {
		if !job.Deleted {
			live = append(live, *job)
		}
	}
	return live
}

// serveJobs answers /api/scheduled-jobs/{namespace}[/{id}[/{action}]] like
// the Hub, and returns false for another address.
func (h *fakeHub) serveJobs(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/scheduled-jobs/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	namespace := parts[0]
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			listed := []map[string]any{}
			for _, job := range h.jobs {
				if job.Namespace == namespace && !job.Deleted {
					listed = append(listed, job.describe())
				}
			}
			_ = json.NewEncoder(w).Encode(listed)
		case http.MethodPost:
			var body struct {
				JobSpec     fakeJobSpec `json:"jobSpec"`
				Schedule    string      `json:"schedule"`
				Suspend     bool        `json:"suspend"`
				Concurrency bool        `json:"concurrency"`
			}
			if err := json.Unmarshal(raw, &body); err != nil || body.JobSpec.Flavor == "" ||
				(body.JobSpec.DockerImage == "") == (body.JobSpec.SpaceID == "") {
				h.fail(w, http.StatusBadRequest, "Invalid input")
				return true
			}
			if !validSchedule(body.Schedule) {
				h.fail(w, http.StatusBadRequest, "Invalid CRON expression")
				return true
			}
			job := &fakeJob{
				Namespace: namespace, ID: h.objectID(), Schedule: body.Schedule,
				Suspend: body.Suspend, Concurrency: body.Concurrency, Spec: body.JobSpec,
			}
			h.jobs = append(h.jobs, job)
			_ = json.NewEncoder(w).Encode(job.describe())
		default:
			h.fail(w, http.StatusNotFound, "Not found")
		}
		return true
	}
	var job *fakeJob
	for _, candidate := range h.jobs {
		if candidate.Namespace == namespace && candidate.ID == parts[1] {
			job = candidate
		}
	}
	if job == nil {
		h.fail(w, http.StatusNotFound, "Job not found")
		return true
	}
	action := strings.Join(parts[2:], "/")
	switch r.Method + " " + action {
	case "GET ":
		_ = json.NewEncoder(w).Encode(job.describe())
	case "DELETE ":
		job.Deleted = true
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Scheduled job deleted successfully"})
	case "POST schedule":
		var body struct {
			Schedule string `json:"schedule"`
		}
		_ = json.Unmarshal(raw, &body)
		if !validSchedule(body.Schedule) {
			h.fail(w, http.StatusBadRequest, "Invalid CRON expression")
			return true
		}
		job.Schedule = body.Schedule
		_ = json.NewEncoder(w).Encode(job.describe())
	case "PUT labels":
		var body struct {
			Labels map[string]string `json:"labels"`
		}
		if err := json.Unmarshal(raw, &body); err != nil || body.Labels == nil {
			h.fail(w, http.StatusBadRequest, "Invalid input")
			return true
		}
		job.Spec.Labels = body.Labels
		_ = json.NewEncoder(w).Encode(job.describe())
	case "POST suspend", "POST resume":
		job.Suspend = action == "suspend"
		_, _ = w.Write([]byte("OK"))
	default:
		h.fail(w, http.StatusNotFound, "Not found")
	}
	return true
}
