// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/components/cros/amt"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/tlw"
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
	client, err := getFlexAMTClient(ctx, info)
	if err != nil {
		return errors.Reason("flex set AMT power state: failed to create client").Err()
	}
	return errors.WrapIf(client.SetPowerState(ctx, newState), "flex set AMT power state")
}

// Configure and return an AMTClient.
func getFlexAMTClient(ctx context.Context, info *execs.ExecInfo) (*amt.AMTClient, error) {
	dut := info.GetDut()
	hostname, err := retrieveAMTHostname(ctx, dut)
	if err != nil {
		return nil, err
	}
	useTLS := dut.GetChromeos().GetAmtManager().GetUseTls()
	// TODO(b/353671548): Store the AMT password somewhere else.
	return amt.NewAMTClient(ctx, hostname, "admin", "P@ssword1", useTLS), nil
}

// Retrieve the AMT hostname.
func retrieveAMTHostname(ctx context.Context, dut *tlw.Dut) (string, error) {
	if dut.GetChromeos().GetAmtManager() == nil {
		return "", errors.Reason("flex get AMT client: amt_manager is not supported").Err()
	}
	hostname := dut.GetChromeos().GetAmtManager().GetHostname()
	if hostname == "" {
		return "", errors.Reason("flex get AMT client: hostname is empty").Err()
	}
	return hostname, nil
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
	client, err := getFlexAMTClient(ctx, info)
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

func init() {
	execs.Register("cros_flex_amt_known", flexAMTKnownExec)
	execs.Register("cros_flex_set_amt_power_state", flexSetAMTPowerStateExec)
	execs.Register("cros_flex_check_bios_version", flexCheckBIOSVersionExec)
}
