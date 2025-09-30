// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package amt contains execs used by the AMTManager peripheral.
package amt

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/execs"
)

// setAMTStateExec sets the state of AMTManager to the value passed in
// the action arguments.
func setAMTStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	newState := strings.ToUpper(args.AsString(ctx, "state", ""))
	if newState == "" {
		return errors.Reason("set amt_manager state: state is not provided").Err()
	}
	return info.FlexAMTSetState(ctx, newState)
}

// healthCheckExec checks if we can retrieve the power state.
func healthCheckExec(ctx context.Context, info *execs.ExecInfo) error {
	return info.FlexAMTHealthCheck(ctx)
}

// amtManagerNotPresentExec checks if the AMT manager is absent.
// returns an error if the AMT manager is present.
func amtManagerNotPresentExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.GetChromeos().GetAmtManager().GetHostname() != "" {
		return errors.Reason("amt_manager not present: hostname exists").Err()
	}
	return nil
}

func init() {
	execs.Register("amt_manager_is_healthy", healthCheckExec)
	execs.Register("amt_manager_set_state", setAMTStateExec)
	execs.Register("amt_manager_not_present", amtManagerNotPresentExec)
}
