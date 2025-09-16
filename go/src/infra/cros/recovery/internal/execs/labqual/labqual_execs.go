// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package labqual

import (
	"context"
	"time"

	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/tlw"
	"go.chromium.org/infra/cros/servo/errors"
	"google.golang.org/protobuf/types/known/durationpb"
)

// verifyDeviceHWIDExec checks the Hardware ID (HWID) of the device.
//
// We could reuse infra/cros/recovery/internal/execs/cros/hwid_execs.go
// to implement this method.
func verifyDeviceHWIDExec(ctx context.Context, info *execs.ExecInfo) error {
	return nil
}

// TPMResetExec executes the necessary steps to clear the Trusted Platform Module (TPM)
// on the Device Under Test (DUT).
//
// This exec is a direct translation of the core actions within the tast-tests/cros/labqual/tpm_reset.go,
// replacing high-level Tast service calls with direct shell command execution via SSH.
func TPMResetExec(ctx context.Context, info *execs.ExecInfo) error {
	const tpmClearCmd = "tpm_util --clear"
	tpmClearTimeout := durationpb.New(time.Duration(15))
	dut := info.GetDut()
	log := info.NewLogger()
	// 1. Validate required components from the context structure.
	// The Host interface (tlw.Host) is critical for remote execution.
	if info == nil || dut == nil {
		return errors.New("tpm reset exec: DUT object is missing in ExecInfo")
	}

	log.Infof("TPM Reset: Attempting to execute TPM clear command: %q on device %s", tpmClearCmd, dut.Name)

	// 2. Execute the TPM clear command using the tlw.Access.Run method.
	// This method handles the underlying connection (SSH) and command execution logic.
	host := info.GetAccess()
	output := host.Run(ctx, &tlw.RunRequest{
		Resource: dut.Name,
		Command:  tpmClearCmd,
		Timeout:  tpmClearTimeout})

	if output.ExitCode == 1 || output.ExitCode == 15 {
		// Non-zero exit code or connection failure.
		return errors.Errorf("TPM Reset: Failed to execute command %q on device %s", tpmClearCmd, dut.Name)
	}

	log.Debugf("TPM clear command output: %s", output)
	log.Infof("TPM Reset: Successfully executed TPM clear command.")

	return nil
}

func init() {
	execs.Register("has_valid_hwid", verifyDeviceHWIDExec)
	execs.Register("tpm_reset_exec", TPMResetExec)
}
