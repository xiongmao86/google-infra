// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
)

// TODO(b/439858344): Store this in recovery_versions_main.star.
// biosVersionMap maps the model name to the required BIOS version.
var biosVersionMap = map[string]string{
	"lat5420": "1.47.1",
	// The nuc13 has a different vendor (SimplyNUC).
	"nuc13": "1.07",
	"nuc11": "TNTGLV57.0077.2024.0508.1835",
	"nuc14": "RVMTLV57.0049.2025.0429.1756",
}

// flexSetAMTPowerStateExec sets the specified power state.
func flexSetAMTPowerStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	newState := strings.ToLower(args.AsString(ctx, "state", ""))
	if newState == "" {
		return errors.Reason("flex set AMT power state: state is not provided").Err()
	}
	client, err := info.FlexAMTClient(ctx)
	if err != nil {
		return errors.Reason("flex set AMT power state: failed to create client").Err()
	}
	return errors.WrapIf(client.SetPowerState(ctx, newState), "flex set AMT power state")
}

// flexAMTKnownExec checks if AMT management details are present for the DUT.
func flexAMTKnownExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.GetDut().GetChromeos().GetAmtManager() == nil {
		return errors.Reason("flex AMT present: amt_manager is not supported").Err()
	}
	return nil
}

// flexCheckBIOSVersionExec checks if the BIOS version is correct.
func flexCheckBIOSVersionExec(ctx context.Context, info *execs.ExecInfo) error {
	client, err := info.FlexAMTClient(ctx)
	if err != nil {
		return errors.Reason("flex check BIOS version: failed to create client").Err()
	}
	version, err := client.GetBIOSVersion(ctx)
	if err != nil {
		return errors.Reason("flex check BIOS version: failed to get BIOS version").Err()
	}
	modelName := info.GetDut().GetModel()
	expectedVersion, ok := biosVersionMap[modelName]
	if !ok {
		return errors.Reason("flex check BIOS version: unknown model: %s", modelName).Err()
	}
	if version != expectedVersion {
		return errors.Reason("flex check BIOS version: got: %s, expected: %s", version, expectedVersion).Err()
	}
	log.Infof(ctx, "flex check BIOS version: BIOS is at the expected version: %s", version)
	return nil
}

// flexSetAMTManagerStateExec sets the state of AMTManager to the value passed in
// the action arguments.
func flexSetAMTManagerStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	newState := strings.ToUpper(args.AsString(ctx, "state", ""))
	if newState == "" {
		return errors.Reason("flex set amt_manager state: state is not provided").Err()
	}
	return info.FlexAMTSetState(ctx, newState)
}

// flexAMTGealthCheckExec checks if we can retrieve the power state.
func flexAMTHealthCheckExec(ctx context.Context, info *execs.ExecInfo) error {
	return info.FlexAMTHealthCheck(ctx)
}

func init() {
	execs.Register("cros_flex_amt_known", flexAMTKnownExec)
	execs.Register("cros_flex_set_amt_power_state", flexSetAMTPowerStateExec)
	execs.Register("cros_flex_check_bios_version", flexCheckBIOSVersionExec)
	execs.Register("cros_flex_set_amt_manager_state", flexSetAMTManagerStateExec)
	execs.Register("cros_flex_amt_is_healthy", flexAMTHealthCheckExec)
}
