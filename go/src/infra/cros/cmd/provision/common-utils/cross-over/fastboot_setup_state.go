// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	"log"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

type FastbootSetupState struct {
	params *CrossOverParameters
}

func NewFastbootSetupState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootSetupState{
		params: params,
	}
}

func (s FastbootSetupState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	// TODO: implement logic to establish ADB connection between host and DUT and set GBB flags

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootSetupState) Next() commonutils.ServiceState {
	return NewFastbootRebootState(s.params)
}

func (s FastbootSetupState) Name() string {
	return "Fastboot Setup State"
}

func (s FastbootSetupState) Retry() bool {
	return false
}
