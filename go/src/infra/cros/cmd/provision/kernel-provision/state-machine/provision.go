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
	"strings"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/fastboot"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// KernelProvisionProvisionState represents the tasks needed to perform a kernel
// provision.
type KernelProvisionProvisionState struct {
	service *service.KernelProvisionService
}

func NewKernelProvisionProvisionState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &KernelProvisionProvisionState{service: service}
}

func (s *KernelProvisionProvisionState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	for partition, imagePath := range s.service.ImagesToFlash {
		if err := common.CheckIfFileExists(imagePath); err != nil {
			return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("local image file not found for partition %s: %s", partition, imagePath)
		}

		if err := s.flashPartition(ctx, log, partition, imagePath); err != nil {
			return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("provisioning partition %s: %w", partition, err)
		}
	}
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// flashPartition provisions a single partition image onto the DUT.
func (s *KernelProvisionProvisionState) flashPartition(ctx context.Context, log *log.Logger, partition string, imagePath string) error {
	fastbootArgs := []string{"flash", partition, imagePath}
	log.Printf("Executing: fastboot %s", strings.Join(fastbootArgs, " "))
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return fmt.Errorf("error running fastboot flash for partition %s: %w", partition, err)
	}
	log.Printf("Flashed partition %s with image file %s.", partition, imagePath)
	return nil
}

func (s *KernelProvisionProvisionState) Next() commonutils.ServiceState {
	return NewExitFastbootdState(s.service)
}

func (s *KernelProvisionProvisionState) Name() string {
	return "Kernel-Provision Provision"
}

func (s KernelProvisionProvisionState) Retry() bool {
	return false
}
