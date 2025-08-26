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
	for _, pi := range s.service.KPRequest.GetPartitionImages() {
		// s.LocalArtifactPaths should have been populated during DownloadArtifactsState.
		imagePath, ok := s.service.LocalArtifactPaths[pi.GetImagePath().GetPath()]
		if !ok {
			return nil, api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, fmt.Errorf("no local path found for partition image %+v; only have %+v", pi, s.service.LocalArtifactPaths)
		}

		if err := common.CheckIfFileExists(imagePath); err != nil {
			return nil, api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, fmt.Errorf("local image file not found: %s", imagePath)
		}

		if err := s.flashPartition(ctx, log, pi, imagePath); err != nil {
			return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("provisioning partition %s: %w", pi.GetPartitionName(), err)
		}
	}
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// flashPartition provisions a single kernel partition image (or ramdisk fragment image) onto the DUT.
func (s *KernelProvisionProvisionState) flashPartition(ctx context.Context, log *log.Logger, pi *api.KernelPrebuilts_PartitionImage, imagePath string) error {
	var targetPartition string
	if pi.GetRamdiskName() == "" {
		targetPartition = pi.GetPartitionName()
	} else {
		targetPartition = fmt.Sprintf("%s:%s", pi.GetPartitionName(), pi.GetRamdiskName())
	}

	fastbootArgs := []string{"flash", targetPartition, imagePath}
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return fmt.Errorf("error running fastboot flash for partition %s: %w", targetPartition, err)
	}
	log.Printf("Flashed partition %s with image file %s.", targetPartition, imagePath)
	return nil
}

func (s *KernelProvisionProvisionState) Next() commonutils.ServiceState {
	return NewUpdateAVBMetadataState(s.service)
}

func (s *KernelProvisionProvisionState) Name() string {
	return "Kernel-Provision Provision"
}

func (s KernelProvisionProvisionState) Retry() bool {
	return false
}
