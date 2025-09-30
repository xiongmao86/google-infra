// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/components/cros/amt"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/tlw"
)

// See if AMT is working by retrieving the power state.
func (ei *ExecInfo) FlexAMTHealthCheck(ctx context.Context) error {
	client, err := ei.FlexAMTClient(ctx)
	if err != nil {
		return errors.Reason("AMT health check: failed to create client").Err()
	}
	//TODO(b/353283943): Implement a more granular AMT health check.
	//
	// Use this as a health check for now, since it implicity verifies that we can
	// authenticate and get responses to our requests.
	_, err = client.GetPowerState(ctx)
	return errors.WrapIf(err, "flex AMT is not healthy")
}

// Set the label-amt_manger_state.
func (ei *ExecInfo) FlexAMTSetState(ctx context.Context, newState string) error {
	// Verify AMT is supported.
	if ei.GetChromeos().GetAmtManager() == nil {
		return errors.Reason("set amt_manager state: amt_manager is not supported").Err()
	}

	log.Debugf(ctx, "Old amt_manager state: %s", ei.GetChromeos().GetAmtManager().GetState())
	if value, exists := tlw.AMTManager_State_value[newState]; exists {
		ei.GetChromeos().GetAmtManager().State = tlw.AMTManager_State(value)
		log.Infof(ctx, "New amt_manager state: %s", newState)
		return nil
	}
	return errors.Reason("set amt_manager state: state %q not found", newState).Err()
}

// Configure and return an AMTClient.
func (ei *ExecInfo) FlexAMTClient(ctx context.Context) (*amt.AMTClient, error) {
	dut := ei.GetDut()
	if dut.GetChromeos().GetAmtManager() == nil {
		return &amt.AMTClient{}, errors.Reason("flex get AMT client: amt_manager is not supported").Err()
	}
	hostname := dut.GetChromeos().GetAmtManager().GetHostname()
	if hostname == "" {
		return &amt.AMTClient{}, errors.Reason("flex get AMT client: hostname is empty").Err()
	}
	useTLS := dut.GetChromeos().GetAmtManager().GetUseTls()
	// b/353671548: Store the AMT password somewhere else.
	return amt.NewAMTClient(ctx, hostname, "admin", "P@ssword1", useTLS), nil
}
