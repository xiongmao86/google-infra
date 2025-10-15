// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/adb"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

const (
	// max number of retry attempts for adb command
	adbRetryCount = 10
	// number of seconds to attempt retries for adb command
	adbRetryTime = 30
)

// FastbootRebootState reboots the DUT into fastboot mode
type FastbootRebootState struct {
	params *CrossOverParameters
}

func NewFastbootRebootState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootRebootState{
		params: params,
	}
}

func (s FastbootRebootState) rebootToBootloader(log *log.Logger) error {
	args := []string{"reboot", "bootloader"}

	if output, err := adb.AdbCmd(args, log, adbRetryCount, adbRetryTime); err != nil {
		return fmt.Errorf("adb reboot bootloader failed. %w: %s", err, output)
	}

	return nil
}

func (s FastbootRebootState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	if err := s.rebootToBootloader(log); err != nil {
		err = fmt.Errorf("failed to reboot to bootloader: %w", err)
		log.Println(err.Error())
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}

	log.Println("successfully rebooted to bootloader")
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootRebootState) Next() commonutils.ServiceState {
	return NewFastbootImageState(s.params)
}

func (s FastbootRebootState) Name() string {
	return "Fastboot Reboot State"
}

func (s FastbootRebootState) Retry() bool {
	return false
}
