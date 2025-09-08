// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"go.chromium.org/infra/cros/satlab/common/site"
)

const BucketDir = "job_logs/"

// UploadJobLogTask uploads job log files to Google Cloud Storage.
type UploadJobLogTask struct {
	Id   string // Unique task identifier
	File string // Local file path to upload
	Url  string // Resulting GCS URL after upload

	priority int
	timeout  time.Duration
	index    int
}

// ID returns the task's unique identifier.
func (u *UploadJobLogTask) ID() string {
	return u.Id
}

// Execute uploads the file and stores the resulting GCS URL.
func (u *UploadJobLogTask) Execute(ctx context.Context) error {
	url, err := UploadLog(ctx, *u)
	if err != nil {
		return err
	}
	u.Url = url
	return nil
}

// Next returns nil as this is the final task in the sequence.
func (u *UploadJobLogTask) Next() Task {
	return nil
}

// CurrentStatus returns Uploading as the task's status.
func (u *UploadJobLogTask) CurrentStatus() TaskStatus {
	return Uploading
}

// UploadLog uploads a file to Google Cloud Storage.
// Returns the public URL of the uploaded file or an error.
func UploadLog(ctx context.Context, task UploadJobLogTask) (string, error) {
	// Create GCS client
	opts := option.WithCredentialsFile(site.GetServiceAccountPath())
	c, err := storage.NewClient(ctx, opts)
	if err != nil {
		return "", err
	}
	defer c.Close()

	// Open source file
	f, err := os.Open(task.File)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Set GCS object name
	o := fmt.Sprintf("%s%s%s.tar.gz", BucketDir, FilePrefix, task.Id)

	// Create GCS writer and upload
	wc := c.Bucket(site.GetGCSImageBucket()).Object(o).NewWriter(ctx)
	if _, err := io.Copy(wc, f); err != nil {
		return "", err
	}
	if err := wc.Close(); err != nil {
		return "", err
	}

	// Return public URL
	return fmt.Sprintf(
		site.GCSBucketLinkTemplate, site.GetGCSImageBucket(), o,
	), nil
}

// SetPriority sets the task's priority level.
func (u *UploadJobLogTask) SetPriority(priority int) {
	u.priority = priority
}

// SetTimeout sets the maximum duration the task can run.
func (u *UploadJobLogTask) SetTimeout(timeout time.Duration) {
	u.timeout = timeout
}

// SetIndex sets the task's position in the queue.
func (u *UploadJobLogTask) SetIndex(index int) {
	u.index = index
}

// Index returns the task's position in the queue.
func (u *UploadJobLogTask) Index() int {
	return u.index
}

// Priority returns the task's priority level.
func (u *UploadJobLogTask) Priority() int {
	return u.priority
}

// Timeout returns the maximum duration the task can run.
func (u *UploadJobLogTask) Timeout() time.Duration {
	return u.timeout
}
