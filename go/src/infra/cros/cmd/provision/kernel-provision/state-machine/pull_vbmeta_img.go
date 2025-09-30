// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package statemachine contains the individual states representing the kernel
// provision state machine.

package statemachine

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/adb"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// PullVBMetaImgState represents the tasks needed to pull vbmeta.img from the
// DUT onto the local filesystem.
//
// After flashing kernel partitions, we will need to modify the contents of the
// DUT's vbmeta partition. However, once the DUT is in fastbootd mode, we will
// not be able to pull the image from the vbmeta partition via `fastboot fetch`,
// because vbmeta is not hard-coded in fastboot's `kAllowedPartitions`. (See
// system/core/fastboot/device/commands.cpp in the Android tree.) Thus, we must
// pull the image via ADB before booting the DUT into fastbootd.
type PullVBMetaImgState struct {
	service *service.KernelProvisionService
}

func NewPullVBMetaImgState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &PullVBMetaImgState{service: service}
}

func (s *PullVBMetaImgState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	if err := adb.RetrySetupAdb(log, s.service.GetDUTAddress(), time.Minute); err != nil {
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("connecting to adb: %w", err)
	}

	// We must be root for this.
	var err error
	var out string
	addr := s.service.GetDUTAddress()
	for i := range 3 {
		log.Printf("Attempting to get root access (attempt %d/%d)...", i+1, 3)
		out, err = adb.AdbCmd([]string{"-s", adb.FmtAddr(addr), "root"}, log, 1, 45)
		if err == nil {
			log.Printf("Successfully got root access.")
			break
		}
		if i < 2 { // Don't reconnect on the last attempt
			log.Printf("Failed to get root access on attempt %d. Trying to reconnect...", i+1)
			// The device might have disconnected. Let's try to connect again.
			// We don't care about the error here, as it might fail if already connected.
			adb.AdbCmd([]string{"connect", addr}, log, 1, 15)
			time.Sleep(5 * time.Second) // Give it a moment to settle after reconnecting.
		}
	}
	if err != nil {
		fmt.Printf("%s\n", out)
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("failed to run 'adb root' after 3 attempts: %w", err)
	}

	// Wait a moment, as rooting sometimes isn't immediate.
	if out, err := adb.AdbCmd([]string{"-s", adb.FmtAddr(s.service.GetDUTAddress()), "wait-for-device"}, log, 3, 30); err != nil {
		fmt.Printf("%s\n", out)
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("running adb wait-for-device: %w", err)
	}

	// Pull the device image.
	destDir, err := os.MkdirTemp("", "vbmeta-*")
	if err != nil {
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, err
	}
	destPath := filepath.Join(destDir, "vbmeta.img")
	if out, err := adb.AdbCmd([]string{"-s", adb.FmtAddr(s.service.GetDUTAddress()), "pull", "/dev/block/by-name/vbmeta_a", destPath}, log, 3, 60); err != nil {
		fmt.Printf("%s\n", out)
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("pulling vbmeta image from DUT: %w", err)
	}

	// Confirm that the image file was written to the local filesystem.
	if info, err := os.Stat(destPath); err != nil {
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("checking info of newly pulled vbmeta image (%s): %w", destPath, err)
	} else {
		log.Printf("Successfully pulled vbmeta.img from DUT (path=%s, size=%d bytes)", destPath, info.Size())
	}

	s.service.VBMetaImgPath = destPath
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s *PullVBMetaImgState) Next() commonutils.ServiceState {
	return NewEnterFastbootdState(s.service)
}

func (s *PullVBMetaImgState) Name() string {
	return "Kernel-Provision Pull vbmeta.img"
}

func (s *PullVBMetaImgState) Retry() bool {
	return false
}
