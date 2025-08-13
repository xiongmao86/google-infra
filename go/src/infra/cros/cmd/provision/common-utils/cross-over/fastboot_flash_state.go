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

type FastbootFlashState struct {
	params *CrossOverParameters
}

func NewFastbootFlashState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootFlashState{
		params: params,
	}
}

func (s FastbootFlashState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	// TODO: flash images onto DUT using fastboot commands

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootFlashState) Next() commonutils.ServiceState {
	return NewValidateState(s.params)
}

func (s FastbootFlashState) Name() string {
	return "Fastboot Flash State"
}

func (s FastbootFlashState) Retry() bool {
	return false
}
