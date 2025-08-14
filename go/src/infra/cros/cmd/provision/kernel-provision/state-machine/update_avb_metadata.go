// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package statemachine contains the individual states representing the kernel
// provision state machine.
package statemachine

import (
	"context"
	"log"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// UpdateAVBMetadataState represents the tasks needed to replace the AVB metadata on the device:
// namely, the VBMeta struct in the vbmeta.img, and the hashtrees in certain other partitions.
// This is a necessary step to pass Android Verified Boot.
//
// The vbmeta.img that is included on the original OS image encodes the expected contents of
// other partitions. After we flash new kernel partitions onto the device, the new partition contents
// will mismatch the existing metadata, which would cause Verified Boot to fail.
// Thus, we need to flash a new vbmeta.img that encodes the new kernel partitions' contents.
//
// Likewise, a partition may contain a hashtree that encodes their own image contents for AVB.
// If we overwrite only some contents of that partition―for example, by flashing a single
// ramdisk fragment―then the hashtree will no longer accurately reflect the image contents.
// So, we need to update the AVB metadata of any partition image that we have modified.
//
// For more about AVB, see http://g3doc/third_party/avb/avb.
type UpdateAVBMetadataState struct {
	service *service.KernelProvisionService
}

func NewUpdateAVBMetadataState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &UpdateAVBMetadataState{service: service}
}

func (s *UpdateAVBMetadataState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	// TODO: b/425976596 - Update the hashtree footers for any partitions whose ramdisks were overwritten.
	// This must come before overwriting the vbmeta.img, because the vbmeta.img's hash calculation depends on these partitions.
	// TODO: b/425976596 - Update the VBMeta struct in vbmeta.img.
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s *UpdateAVBMetadataState) Next() commonutils.ServiceState {
	return NewExitFastbootdState(s.service)
}

func (s *UpdateAVBMetadataState) Name() string {
	return "Kernel-Provision Update AVB Metadata"
}

func (s *UpdateAVBMetadataState) Retry() bool {
	return false
}
