// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fastboot provides functions to interact with the Fastboot host command.
package fastboot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"go.chromium.org/infra/cros/cmd/cft/common/adb"
)

// RebootIntoFastbootd reboots the DUT into fastbootd mode, and waits to confirm that it is reachable via the `fastboot` host command.
func RebootIntoFastbootd(ctx context.Context, log *log.Logger, fastbootPath, dutAddress string) error {
	log.Println("Rebooting DUT into fastbootd mode...")
	if err := adb.RetrySetupAdb(log, dutAddress, 10*time.Second); err != nil {
		return fmt.Errorf("connecting to ADB (host address=%s): %w", dutAddress, err)
	}
	if _, err := adb.AdbCmd([]string{"-s", adb.FmtAddr(dutAddress), "reboot", "fastboot"}, log, 3, 30); err != nil {
		return fmt.Errorf("sending adb command `reboot fastboot`: %w", err)
	}
	if err := waitReachDUTViaFastboot(ctx, log, fastbootPath, dutAddress); err != nil {
		return fmt.Errorf("confirming that DUT is in fastbootd mode: %w", err)
	}
	log.Println("DUT is now in fastbootd mode.")
	return nil
}

// waitReachDUTViaFastboot tries repeatedly to access the DUT via the `fastboot` host command.
func waitReachDUTViaFastboot(ctx context.Context, log *log.Logger, fastbootPath, dutAddress string) error {
	log.Println("Waiting for DUT to be reachable via fastboot command...")
	const maxTries = 3
	const cmdTimeout = 60 * time.Second
	const waitBetweenTries = 2 * time.Second
	for i := 1; i <= maxTries; i++ {
		if i > 1 {
			time.Sleep(waitBetweenTries)
		}

		cmdCtx, cancel := context.WithTimeout(ctx, cmdTimeout)
		cmd := CommandContext(cmdCtx, fastbootPath, []string{"getvar", "all"}, dutAddress)
		defer cancel()

		log.Printf("Running command: %+v\n", cmd.Args)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return nil
		}

		log.Printf("Attempt %d/%d to connect via fastboot failed: %v", i, maxTries, err)
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Fastboot command timed out.")
		} else {
			log.Println("Non-timeout error running fastboot command.")
			log.Printf("Error: %+v\n", err)
			log.Printf("Combined output:%s\n", out)
		}
	}
	return fmt.Errorf("failed to reach DUT via `fastboot`")
}

// RebootOutOfFastboot reboots the DUT from fastboot(d) mode into normal mode.
// The command will confirm that the DUT is reachable via ADB after rebooting.
func RebootOutOfFastboot(ctx context.Context, log *log.Logger, fastbootPath, dutAddress string) error {
	log.Println("Rebooting DUT from fastboot(d) mode into normal mode...")
	if err := CommandContext(ctx, fastbootPath, []string{"reboot"}, dutAddress).Run(); err != nil {
		return fmt.Errorf("running `fastboot reboot`: %w", err)
	}
	if err := adb.RetrySetupAdb(log, dutAddress, 3*time.Minute); err != nil {
		return fmt.Errorf("connecting via ADB after rebooting out of fastboot(d) (host address=%s): %w", dutAddress, err)
	}
	return nil
}
