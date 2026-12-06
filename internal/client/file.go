// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // git identifies a blob by its SHA-1
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// MaxFileSize is the size of the largest file the client reads or writes:
// files are sent in the request and read in memory.
const MaxFileSize = maxBody / 2

// RepoFile is a file of a repository at a revision.
type RepoFile struct {
	Path string `json:"path"`
	// BlobID is the git identifier of the content of the file.
	BlobID string `json:"oid"`
	Size   int64  `json:"size"`
	// LFS tells that the repository only holds a pointer to the content.
	LFS bool
}

// BlobID is the git identifier of a content: the one the Hub gives to a
// file that has it, unless it is stored with LFS.
func BlobID(content string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(content), content))) //nolint:gosec // git identifies a blob by its SHA-1
	return hex.EncodeToString(sum[:])
}

// escapePath escapes every segment of a path in a repository.
func escapePath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

// GetRepoFile describes a file of a repository at a revision, without its
// content. A missing file is a not-found error, like a missing repository
// or revision.
func (c *Client) GetRepoFile(ctx context.Context, ref RepoRef, revision, path string) (*RepoFile, error) {
	var entries []struct {
		RepoFile
		Type string           `json:"type"`
		LFS  *json.RawMessage `json:"lfs"`
	}
	request := map[string][]string{"paths": {path}}
	if err := c.do(ctx, http.MethodPost, ref.apiPath()+"/paths-info/"+url.PathEscape(revision), request, &entries); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Path == path && entry.Type == "file" {
			file := entry.RepoFile
			file.LFS = entry.LFS != nil
			return &file, nil
		}
	}
	return nil, &Error{StatusCode: http.StatusNotFound, Message: "no file " + path + " at " + revision + " in " + ref.ID()}
}

// ReadRepoFile returns the content of a file of a repository at a revision.
func (c *Client) ReadRepoFile(ctx context.Context, ref RepoRef, revision, path string) (string, error) {
	prefix := "/"
	if ref.Type != RepoTypeModel {
		prefix = "/" + ref.Type + "s/"
	}
	address := prefix + url.PathEscape(ref.Namespace) + "/" + url.PathEscape(ref.Name) +
		"/resolve/" + url.PathEscape(revision) + "/" + escapePath(path)
	content, err := c.send(ctx, http.MethodGet, address, "", nil)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// commitLine is a line of the JSON lines a commit is made of.
type commitLine struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

// commitLocks holds one lock per repository. The Hub queues the commits
// sent to a repository at the same time and refuses those that wait too
// long ("maximum time in concurrency queue reached"): the client sends
// them one after the other.
var commitLocks sync.Map

// lockCommits waits for the other commits to the repository to be done and
// returns what lets the next one go.
func (c *Client) lockCommits(ref RepoRef) func() {
	lock, _ := commitLocks.LoadOrStore(c.endpoint+ref.apiPath(), &sync.Mutex{})
	mutex := lock.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

// commit sends one operation as a commit of a branch and returns the
// identifier of the commit.
func (c *Client) commit(ctx context.Context, ref RepoRef, branch, summary string, operation commitLine) (string, error) {
	defer c.lockCommits(ref)()
	var lines bytes.Buffer
	encoder := json.NewEncoder(&lines)
	for _, line := range []commitLine{{Key: "header", Value: map[string]string{"summary": summary}}, operation} {
		if err := encoder.Encode(line); err != nil {
			return "", err
		}
	}
	body, err := c.send(ctx, http.MethodPost, ref.apiPath()+"/commit/"+url.PathEscape(branch), "application/x-ndjson", lines.Bytes())
	if err != nil {
		return "", err
	}
	var response struct {
		CommitID string `json:"commitOid"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("hub: commit to %s of %s: %w", branch, ref.ID(), err)
	}
	return response.CommitID, nil
}

// WriteRepoFile commits a file to a branch of a repository, in place of
// the one the branch may have at that path, and returns the identifier of
// the commit. The content is text.
func (c *Client) WriteRepoFile(ctx context.Context, ref RepoRef, branch, path, content, summary string) (string, error) {
	if len(content) > MaxFileSize {
		return "", fmt.Errorf("the content of %s is %d bytes: the limit is %d", path, len(content), MaxFileSize)
	}
	return c.commit(ctx, ref, branch, summary, commitLine{Key: "file", Value: map[string]string{
		"path": path, "content": content, "encoding": "utf-8",
	}})
}

// DeleteRepoFile commits the deletion of a file of a branch of a repository
// and returns the identifier of the commit.
func (c *Client) DeleteRepoFile(ctx context.Context, ref RepoRef, branch, path, summary string) (string, error) {
	return c.commit(ctx, ref, branch, summary, commitLine{Key: "deletedFile", Value: map[string]string{"path": path}})
}
