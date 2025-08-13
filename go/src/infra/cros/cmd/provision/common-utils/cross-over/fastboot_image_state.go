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

type FastbootImageState struct {
	params *CrossOverParameters
}

func NewFastbootImageState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootImageState{
		params: params,
	}
}

func (s FastbootImageState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	// TODO: fetch binary from server and convert to images

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootImageState) Next() commonutils.ServiceState {
	return NewFastbootFlashState(s.params)
}

func (s FastbootImageState) Name() string {
	return "Fastboot Image State"
}

func (s FastbootImageState) Retry() bool {
	return false
}
