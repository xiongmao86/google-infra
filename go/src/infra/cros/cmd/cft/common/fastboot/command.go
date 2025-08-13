// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fastboot provides functions to interact with the Fastboot host command.
package fastboot

import (
	"context"
	"fmt"
	"os/exec"
)

// CommandContext returns a Cmd that can run `fastboot` on the host machine.
// dutAddress should be the DUT's hostname or IP address, without the port.
// fastbootPath should be the local path to the `fastboot` executable.
func CommandContext(ctx context.Context, fastbootPath string, args []string, dutAddress string) *exec.Cmd {
	argsWithIP := append([]string{"-s", fmt.Sprintf("tcp:%s:5554", dutAddress)}, args...)
	return exec.CommandContext(ctx, fastbootPath, argsWithIP...)
}
