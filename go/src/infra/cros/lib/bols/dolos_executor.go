// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bols

import (
	"context"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

// FindDolosUART finds the UART of the Dolos.
func (r *BolsExecutor) FindDolosUart(ctx context.Context, serialCable string) (string, error) {
	const dolosSubCmdFindUart = "find-uartname"
	args := []string{dolosSubCmdFindUart, "--serial", serialCable}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "find dolos uart: failed to run %s with args %v: %s", dolosCmd, args, string(out)).Err()
	}
	return string(out), nil
}

// GetDolosStatus retrieves the status of a Dolos device.
func (r *BolsExecutor) GetDolosStatus(ctx context.Context, uartname string, serial string) (*bols.GetDolosStatusResponse, error) {
	r.logger.Printf("Executing doloscmd get-status for uartname - %s or serial- %s", uartname, serial)
	const dolosSubCmdGetStatus = "get-status"
	var args []string
	if uartname != "" {
		args = []string{dolosSubCmdGetStatus, "--uartname", uartname}
	} else {
		args = []string{dolosSubCmdGetStatus, "--serial", serial}
	}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return nil, errors.Annotate(err, "doloscmd get-status failed with output %q", string(out)).Err()
	}
	r.logger.Printf("doloscmd get-status output: %s", string(out))
	var dolosStatus bols.GetDolosStatusResponse
	if err := protojson.Unmarshal(out, &dolosStatus); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal dolos status").Err()
	}
	return &dolosStatus, nil
}
