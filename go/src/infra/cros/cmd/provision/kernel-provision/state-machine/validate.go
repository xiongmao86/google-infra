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

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// KernelProvisionValidateState represents the tasks needed to validate that the new kernel was successfully provisioned.
type KernelProvisionValidateState struct {
	service *service.KernelProvisionService
}

func NewKernelProvisionValidateState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &KernelProvisionValidateState{service: service}
}

func (s *KernelProvisionValidateState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	newVersion, err := s.service.GetKernelVersion(ctx, log)
	if err != nil {
		return nil, api.InstallResponse_STATUS_POST_PROVISION_SETUP_FAILED, fmt.Errorf("getting new kernel version: %w", err)
	}
	// TODO: b/451695685 - Validate that the new version is what we expect. Fail otherwise.
	log.Printf("New kernel version after provisioning: %s\n", newVersion)
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s *KernelProvisionValidateState) Next() commonutils.ServiceState {
	return NewKernelProvisionCleanUpState(s.service)
}

func (s *KernelProvisionValidateState) Name() string {
	return "Kernel-Provision Validate"
}

func (s *KernelProvisionValidateState) Retry() bool {
	return false
}
