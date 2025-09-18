// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"fmt"
	"os"
	"path"
	"time"

	"go.chromium.org/luci/common/logging"

	u "go.chromium.org/infra/cros/satlab/satlabrpcserver/utils"
)

// ZipJobLogTask compresses log files into a tar.gz archive.
// It's typically executed after logs are downloaded and before upload.
type ZipJobLogTask struct {
	Id   string // Unique task/job identifier
	Path string // Source directory with logs to compress
	Out  string // Destination directory for compressed file
	file string // Full path to output file (populated after execution)

	priority int
	timeout  time.Duration
	index    int
}

// ID returns the task's unique identifier.
func (z *ZipJobLogTask) ID() string {
	return z.Id
}

// Execute compresses logs into a tar.gz archive.
// The resulting file path is stored in the task's file field.
func (z *ZipJobLogTask) Execute(ctx context.Context) error {
	file, err := ZipLog(ctx, *z)
	if err != nil {
		return err
	}
	z.file = file
	return nil
}

// Next returns an UploadJobLogTask to upload the compressed log file.
func (z *ZipJobLogTask) Next() Task {
	return &UploadJobLogTask{
		Id:       z.Id,
		File:     z.file,
		priority: z.priority - 1,
		timeout:  20 * time.Minute,
	}
}

// CurrentStatus returns the task's status as Zipping.
func (z *ZipJobLogTask) CurrentStatus() TaskStatus {
	return Zipping
}

// ZipLog creates a tar.gz archive of the logs directory.
// Returns the path to the created archive or an error.
func ZipLog(ctx context.Context, task ZipJobLogTask) (string, error) {
	done := make(chan struct{}, 1)
	filename := fmt.Sprintf("%s%s.tar.gz", FilePrefix, task.Id)
	out := path.Join(task.Out, filename)

	// ignore this error, if the file doesn't exist
	os.Remove(out)

	logging.Infof(ctx, "zip logs output: %s", out)

	var err error
	go func() {
		err = u.TarGz(task.Path, out, nil)
		done <- struct{}{}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-done:
		return out, err
	}
}

// SetPriority sets the task's priority level.
func (z *ZipJobLogTask) SetPriority(priority int) {
	z.priority = priority
}

// Priority returns the task's priority level.
func (z *ZipJobLogTask) Priority() int {
	return z.priority
}

// SetIndex sets the task's position in the queue.
func (z *ZipJobLogTask) SetIndex(i int) {
	z.index = i
}

// Index returns the task's position in the queue.
func (z *ZipJobLogTask) Index() int {
	return z.index
}

// SetTimeout sets the maximum duration the task can run.
func (z *ZipJobLogTask) SetTimeout(timeout time.Duration) {
	z.timeout = timeout
}

// Timeout returns the maximum duration the task can run.
func (z *ZipJobLogTask) Timeout() time.Duration {
	return z.timeout
}
