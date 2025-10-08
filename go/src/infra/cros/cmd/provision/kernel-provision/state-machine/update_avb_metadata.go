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
	"path/filepath"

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

// UpdateAVBMetadataState is responsible for creating the final vbmeta.img.
// It iterates through all the final partition images that are staged for flashing,
// updates the main vbmeta.img with their new cryptographic digests, and then
// adds the final vbmeta.img to the list of images to be flashed.
type UpdateAVBMetadataState struct {
	service *service.KernelProvisionService
}

func NewUpdateAVBMetadataState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &UpdateAVBMetadataState{
		service: service,
	}
}

func (s *UpdateAVBMetadataState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	// Update the VBMeta struct in vbmeta.img.
	if err := s.updateVBMeta(ctx, log); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating vbmeta.img: %w", err)
	}
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// updateVBMeta writes a new vbmeta.img onto the DUT.
func (s *UpdateAVBMetadataState) updateVBMeta(ctx context.Context, log *log.Logger) error {
	kernelSubkeyFile, err := s.writeKernelSubkeyFile()
	if err != nil {
		return fmt.Errorf("writing kernel subkey file: %w", err)
	}
	defer os.Remove(kernelSubkeyFile.Name())

	latestVBMetaImagePath := s.service.VBMetaImgPath
	tmpVBMetaImagesDir := filepath.Join(s.service.TempDir, "tmp-vbmeta-images")
	if err := os.Mkdir(tmpVBMetaImagesDir, 0755); err != nil {
		return err
	}

	i := 0
	for _, partitionImagePath := range s.service.ImagesToFlash {
		if info, err := os.Stat(partitionImagePath); err != nil {
			return fmt.Errorf("failed to get file info for partition image %s: %w", partitionImagePath, err)
		} else if info.Size() == 0 {
			return fmt.Errorf("partition image file %s has size 0", partitionImagePath)
		}

		outputPath := filepath.Join(tmpVBMetaImagesDir, fmt.Sprintf("vbmeta-%d.img", i))
		avbToolArgs := []string{
			"update_partition_descriptor",
			"--image", latestVBMetaImagePath,
			"--partition_image", partitionImagePath,
			"--output", outputPath,
			"--key", kernelSubkeyFile.Name(),
			"--algorithm", "SHA256_RSA4096",
		}
		log.Printf("Updating vbmeta image %s with avbtool args %+v...\n", latestVBMetaImagePath, avbToolArgs)
		if out, err := s.service.OtaToolCommand(ctx, "avbtool", avbToolArgs...).CombinedOutput(); err != nil {
			log.Printf("Error running avbtool with args %+v:\n%s\n", avbToolArgs, out)
			return fmt.Errorf("error running avbtool on vbmeta.img: %w", err)
		}
		latestVBMetaImagePath = outputPath
		i++
	}

	// Add the fully updated VBMeta image to the flash map.
	s.service.ImagesToFlash["vbmeta"] = latestVBMetaImagePath
	log.Printf("Added final vbmeta.img %s to the flashing map.", latestVBMetaImagePath)
	return nil
}

func (s *UpdateAVBMetadataState) Next() commonutils.ServiceState {
	return NewKernelProvisionProvisionState(s.service)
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
func (s *UpdateAVBMetadataState) writeKernelSubkeyFile() (*os.File, error) {
	f, err := os.CreateTemp(s.service.TempDir, "kernel_subkey-*.pem")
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
