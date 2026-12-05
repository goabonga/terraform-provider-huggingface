// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
)

// SpaceVariable is a variable or a secret of a Space. The Hub never gives
// the value of a secret back.
type SpaceVariable struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// The settings of a Space that are lists of keys.
const (
	spaceVariables = "variables"
	spaceSecrets   = "secrets"
)

// spacePath is the path of a setting of the Space repoID (namespace/name).
func spacePath(repoID, setting string) string {
	return "/api/spaces/" + repoID + "/" + setting
}

func (c *Client) getSpaceKey(ctx context.Context, repoID, setting, key string) (*SpaceVariable, error) {
	var all map[string]SpaceVariable
	if err := c.do(ctx, http.MethodGet, spacePath(repoID, setting), nil, &all); err != nil {
		return nil, err
	}
	found, ok := all[key]
	if !ok {
		return nil, &Error{StatusCode: http.StatusNotFound, Message: "no " + key + " in the " + setting + " of " + repoID}
	}
	found.Key = key
	return &found, nil
}

func (c *Client) setSpaceKey(ctx context.Context, repoID, setting string, v SpaceVariable) error {
	return c.do(ctx, http.MethodPost, spacePath(repoID, setting), map[string]string{
		"key":         v.Key,
		"value":       v.Value,
		"description": v.Description,
	}, nil)
}

func (c *Client) deleteSpaceKey(ctx context.Context, repoID, setting, key string) error {
	return c.do(ctx, http.MethodDelete, spacePath(repoID, setting), map[string]string{"key": key}, nil)
}

// GetSpaceVariable reads a variable of a Space. A variable that does not
// exist is a not found error, as a Space that does not exist.
func (c *Client) GetSpaceVariable(ctx context.Context, repoID, key string) (*SpaceVariable, error) {
	return c.getSpaceKey(ctx, repoID, spaceVariables, key)
}

// SetSpaceVariable creates or replaces a variable of a Space.
func (c *Client) SetSpaceVariable(ctx context.Context, repoID string, v SpaceVariable) error {
	return c.setSpaceKey(ctx, repoID, spaceVariables, v)
}

// DeleteSpaceVariable deletes a variable of a Space.
func (c *Client) DeleteSpaceVariable(ctx context.Context, repoID, key string) error {
	return c.deleteSpaceKey(ctx, repoID, spaceVariables, key)
}

// GetSpaceSecret reads a secret of a Space, without its value. A secret
// that does not exist is a not found error, as a Space that does not exist.
func (c *Client) GetSpaceSecret(ctx context.Context, repoID, key string) (*SpaceVariable, error) {
	return c.getSpaceKey(ctx, repoID, spaceSecrets, key)
}

// SetSpaceSecret creates or replaces a secret of a Space.
func (c *Client) SetSpaceSecret(ctx context.Context, repoID string, v SpaceVariable) error {
	return c.setSpaceKey(ctx, repoID, spaceSecrets, v)
}

// DeleteSpaceSecret deletes a secret of a Space.
func (c *Client) DeleteSpaceSecret(ctx context.Context, repoID, key string) error {
	return c.deleteSpaceKey(ctx, repoID, spaceSecrets, key)
}

// SpaceHardwareDefault is the free hardware a Space runs on unless it asks
// for another one.
const SpaceHardwareDefault = "cpu-basic"

// SpaceSleepNever is the sleep time of a Space that never goes to sleep.
const SpaceSleepNever = -1

// SpaceRuntime is how a Space runs.
type SpaceRuntime struct {
	// Hardware is the flavor the Space asked for: the one it runs on once
	// it has restarted.
	Hardware string
	// SleepTime is the number of seconds without a visit after which the
	// Space goes to sleep, or SpaceSleepNever.
	SleepTime int64
}

// GetSpaceRuntime reads the hardware and the sleep time of a Space.
func (c *Client) GetSpaceRuntime(ctx context.Context, repoID string) (*SpaceRuntime, error) {
	var space struct {
		Runtime struct {
			Hardware struct {
				Requested string `json:"requested"`
			} `json:"hardware"`
			GCTimeout *int64 `json:"gcTimeout"`
		} `json:"runtime"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/spaces/"+repoID, nil, &space); err != nil {
		return nil, err
	}
	runtime := SpaceRuntime{Hardware: space.Runtime.Hardware.Requested, SleepTime: SpaceSleepNever}
	if runtime.Hardware == "" {
		runtime.Hardware = SpaceHardwareDefault
	}
	if space.Runtime.GCTimeout != nil {
		runtime.SleepTime = *space.Runtime.GCTimeout
	}
	return &runtime, nil
}

// SetSpaceHardware asks for a hardware flavor, which restarts the Space,
// and sets its sleep time unless sleepTime is nil.
func (c *Client) SetSpaceHardware(ctx context.Context, repoID, flavor string, sleepTime *int64) error {
	request := map[string]any{"flavor": flavor}
	if sleepTime != nil {
		request["sleepTimeSeconds"] = *sleepTime
	}
	return c.do(ctx, http.MethodPost, spacePath(repoID, "hardware"), request, nil)
}

// SetSpaceSleepTime sets the number of seconds without a visit after which
// a Space goes to sleep; SpaceSleepNever keeps it awake.
func (c *Client) SetSpaceSleepTime(ctx context.Context, repoID string, seconds int64) error {
	return c.do(ctx, http.MethodPost, spacePath(repoID, "sleeptime"), map[string]int64{"seconds": seconds}, nil)
}
