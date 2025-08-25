// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package statemachine contains the individual states representing the kernel
// provision state machine.
package statemachine

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// kernelSubkeyContents contains the private key that avbtool needs to sign
// vbmeta.img. Even though it's a "private" key, we actually use a dev key that
// is publicly available through vboot_reference. See resources/README.md for
// details.
//
//go:embed resources/kernel_subkey.pem
var kernelSubkeyContents []byte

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
	// TODO: b/425976596 - Update the hashtree footers for any partitions
	// whose ramdisks were overwritten. This must come before updating
	// vbmeta.img, because vbmeta.img's hash calculation depends on these
	// partitions.

	// TODO: b/425976596 - Update the VBMeta struct in vbmeta.img.
	if err := s.updateVBMeta(); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating vbmeta.img: %w", err)
	}
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s *UpdateAVBMetadataState) updateVBMeta() error {
	// TODO: b/425976596 - Update the partition descriptors in vbmeta.img.
	kernelSubkeyFile, err := writeKernelSubkeyFile()
	if err != nil {
		return fmt.Errorf("writing kernel subkey file: %w", err)
	}
	defer os.Remove(kernelSubkeyFile.Name())
	return nil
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

// writeKernelSubkeyFile creates a local file that contains kernelSubkeyContents.
//
// It may seem silly to write this to a file when it already came from a local
// resource file. This is necessary because the local resource file doesn't get
// compiled with the rest of the Go program. We must embed the file contents at
// compile-time, and write them to a file at run-time.
//
// (The embed library also permits embedding a filesystem, so it might seem more
// direct to embed the entire resource dir so that we can access the original
// resource's path. However, embed.FS doesn't give a way to access the embedded
// files' paths. It's just a filesystem-like way to access embedded contents.)
func writeKernelSubkeyFile() (*os.File, error) {
	f, err := os.CreateTemp("", "kernel_subkey-*.pem")
	if err != nil {
		return nil, fmt.Errorf("creating tempfile for kernel subkey: %w", err)
	}
	defer f.Close()
	bytesWritten, err := f.Write(kernelSubkeyContents)
	if err != nil {
		os.Remove(f.Name())
		return nil, err
	}
	if bytesWritten == 0 {
		os.Remove(f.Name())
		return nil, fmt.Errorf("wrote zero bytes to kernel subkey file")
	}
	return f, nil
}
