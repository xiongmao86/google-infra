// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
)

type DockerReset struct{}

func (c *DockerReset) Execute(ctx context.Context) (string, string, error) {
	args := []string{"system", "reset", "-f"}
	return execute(ctx, dockerCmd, args)
}
