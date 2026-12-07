// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"context"
	"net/http"
)

// The kinds of source a Space mounts.
const (
	SpaceVolumeBucket  = "bucket"
	SpaceVolumeModel   = "model"
	SpaceVolumeDataset = "dataset"
	SpaceVolumeSpace   = "space"
)

// SpaceVolumeTypes lists the kinds of source a Space mounts.
var SpaceVolumeTypes = []string{SpaceVolumeBucket, SpaceVolumeModel, SpaceVolumeDataset, SpaceVolumeSpace}

// SpaceVolume is a bucket or a repository mounted in the container of a
// Space.
type SpaceVolume struct {
	Type string `json:"type"`
	// Source is the identifier of what is mounted: namespace/name.
	Source string `json:"source"`
	// MountPath is where it is mounted in the container.
	MountPath string `json:"mountPath"`
	// Revision is the revision of a repository; the Hub mounts main when
	// it is empty.
	Revision string `json:"revision,omitempty"`
	// Path is the folder of the source that is mounted; all of it when it
	// is empty.
	Path string `json:"path,omitempty"`
	// ReadOnly is nil to let the Hub decide: a repository is read-only, a
	// bucket is not.
	ReadOnly *bool `json:"readOnly,omitempty"`
}

type spaceVolumes struct {
	Volumes []SpaceVolume `json:"volumes"`
}

// GetSpaceVolumes reads the volumes of a Space, in the order they were set.
func (c *Client) GetSpaceVolumes(ctx context.Context, repoID string) ([]SpaceVolume, error) {
	var space struct {
		Runtime spaceVolumes `json:"runtime"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/spaces/"+repoID, nil, &space); err != nil {
		return nil, err
	}
	return space.Runtime.Volumes, nil
}

// SetSpaceVolumes replaces the volumes of a Space, which restarts it, and
// returns them as the Hub keeps them. It takes at least one volume.
func (c *Client) SetSpaceVolumes(ctx context.Context, repoID string, volumes []SpaceVolume) ([]SpaceVolume, error) {
	var set spaceVolumes
	if err := c.do(ctx, http.MethodPut, spacePath(repoID, "volumes"), spaceVolumes{Volumes: volumes}, &set); err != nil {
		return nil, err
	}
	return set.Volumes, nil
}

// DeleteSpaceVolumes removes every volume of a Space.
func (c *Client) DeleteSpaceVolumes(ctx context.Context, repoID string) error {
	_, err := c.send(ctx, http.MethodDelete, spacePath(repoID, "volumes"), "", nil)
	return err
}
