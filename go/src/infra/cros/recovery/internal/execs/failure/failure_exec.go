// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/dutstate"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/karte"
	"go.chromium.org/infra/cros/recovery/logger/metrics"
	"go.chromium.org/infra/cros/recovery/scopes"
	"go.chromium.org/infra/cros/recovery/tlw"
)

// checkAndRegisterRepairFailureExec checks if a repair failure has occurred and
// registers a failure metric if it has.
func checkAndRegisterRepairFailureExec(ctx context.Context, info *execs.ExecInfo) error {
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("check and register repair failure: dut not found").Err()
	}
	originalRaw, ok := scopes.ReadConfigParam(ctx, "original_dut_info")
	if !ok {
		return errors.Reason("check and register repair failure: original dut info not found in scope").Err()
	}
	originalDUT, ok := originalRaw.(*tlw.Dut)
	if !ok {
		return errors.Reason("check and register repair failure: failed to cast original dut info to tlw.Dut").Err()
	}
	log.Debugf(ctx, "Original dut state: %s. Dut state before closing: %s", originalDUT.State, dut.State)
	if (dut.State == dutstate.RepairFailed) && (originalDUT.State == dutstate.Ready || originalDUT.State == dutstate.NeedsRepair) {
		failureSaver := karte.GetFailureSaver(ctx)
		if failureSaver == nil {
			return errors.New("check and register repair failed: failureSaver nil")
		}
		failure := &metrics.Failure{
			DeviceName:    dut.Name,
			FailureType:   metrics.FailureTypeRepair,
			DeviceBoard:   dut.GetBoard(),
			DeviceModel:   dut.GetModel(),
			DeviceState:   dutstate.RepairFailed.String(),
			DeviceOsBuild: dut.VersionInfo.Os,
			DeviceOsType:  dut.VersionInfo.OsType.String(),
			FailureTime:   time.Now(),
		}
		if err := failureSaver(failure); err != nil {
			return errors.Annotate(err, "check and register repair failure").Err()
		}
	}
	return nil
}

func init() {
	execs.Register("check_dut_repair_failure", checkAndRegisterRepairFailureExec)
}
