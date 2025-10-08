// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/components/cros/amt"
)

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
