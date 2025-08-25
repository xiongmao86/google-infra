// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package statemachine contains the individual states representing the kernel
// provision state machine.
package statemachine

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/fastboot"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// kernelSubkeyContents contains the private key that avbtool needs to sign
// vbmeta.img. Even though it is a "private" key, we actually use a dev key that
// is publicly available through vboot_reference.
//
//go:embed resources/kernel_subkey.pem
var kernelSubkeyContents []byte

// UpdateAVBMetadataState represents the tasks needed to replace the AVB
// metadata on the device: namely, the VBMeta struct in the vbmeta.img, and the
// hash footers in certain other partitions. This is a necessary step to pass
// Android Verified Boot.
//
// The vbmeta.img that is included on the original OS image encodes the expected
// contents of other partitions. After we flash new kernel partitions onto the
// device, the new partition contents will mismatch the existing metadata, which
// would cause Verified Boot to fail. Thus, we need to flash a new vbmeta.img
// hat encodes the new kernel partitions') contents.
//
// Likewise, a partition may contain a hash footer that encodes their own image
// contents for AVB. If we overwrite only some contents of that partition―for
// example, by flashing a single ramdisk fragment―then the hash will no longer
// accurately reflect the image contents. So, we need to update the AVB metadata
// of any partition image that we have modified.
//
// For more about AVB, see http://g3doc/third_party/avb/avb.
type UpdateAVBMetadataState struct {
	service *service.KernelProvisionService
	// fetchedImagesDir is a local temporary directory that will contain
	// partition images that we fetch from the DUT.
	fetchedImagesDir string
}

func NewUpdateAVBMetadataState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &UpdateAVBMetadataState{service: service}
}

func (s *UpdateAVBMetadataState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	fetchedImagesDir, err := os.MkdirTemp("", "fetched-images")
	if err != nil {
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, err
	}
	s.fetchedImagesDir = fetchedImagesDir
	defer os.RemoveAll(fetchedImagesDir)

	// First, we must update the hash footers for any partition images whose
	// contents have changed. In particular, if we have overwritten a
	// specific ramdisk fragment on a partition, then that partition's
	// existing hash footer is no longer accurate, so we must update it.
	//
	// This must come before overwriting the vbmeta.img, because the
	// vbmeta.img's hash calculation depends on other partitions' contents
	// (including their hash footers).
	//
	// Images that were flashed without modification do not require updates.
	if err := s.updateHashFooters(ctx, log); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating AVB hash footers: %w", err)
	}

	// Then, we must update the VBMeta image, using the hashes of all the
	// updated images.
	if err := s.updateVBMeta(ctx, log); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating vbmeta.img: %w", err)
	}

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// updateHashFooters updates hash footers for any partition images on the DUT
// that might need it. In general, this is necessary when a partition image has
// been modified after its hash footer was written. More specifically, this is
// necessary when we have modified just a single ramdisk fragment on a partition.
// For partitions that were flashed in their entirety, the image's hash footer
// is still accurate, so no update is needed.
func (s *UpdateAVBMetadataState) updateHashFooters(ctx context.Context, log *log.Logger) error {
	for _, pi := range s.service.KPRequest.GetPartitionImages() {
		if pi.GetRamdiskName() == "" {
			continue
		}
		partitionName := pi.GetPartitionName()
		log.Printf("Updating hash footer for partition %s\n", partitionName)
		partitionImage, err := s.fetchPartitionImage(ctx, log, partitionName)
		if err != nil {
			return fmt.Errorf("fetching image for partition %s from DUT: %w", partitionName, err)
		}
		if err = s.rewriteHashFooter(ctx, log, partitionName, partitionImage); err != nil {
			return fmt.Errorf("rewriting hash footer for partition %s: %w", partitionName, err)
		}
		if err = s.flashImage(ctx, log, partitionName, partitionImage); err != nil {
			return fmt.Errorf("flashing image %s to partition %s on DUT: %w", partitionImage, partitionName, err)
		}
	}
	return nil
}

// updateVBMeta writes a new vbmeta.img matching the new kernel partitions' contents,
// and flashes it onto the DUT.
func (s *UpdateAVBMetadataState) updateVBMeta(ctx context.Context, log *log.Logger) error {
	vbMetaImage, err := s.fetchPartitionImage(ctx, log, "vbmeta")
	if err != nil {
		return fmt.Errorf("fetching image for partition vbmeta")
	}

	kernelSubkeyFile, err := writeKernelSubkeyFile()
	if err != nil {
		return fmt.Errorf("writing kernel subkey file: %w", err)
	}
	defer os.Remove(kernelSubkeyFile.Name())

	for _, pi := range s.service.KPRequest.GetPartitionImages() {

		partitionImage, err := s.getUpdatedPartitionImage(pi)
		if err != nil {
			return err
		}
		if _, err = os.Stat(partitionImage); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("local image file for partition %s not found at %s", pi.GetPartitionName(), partitionImage)
			} else {
				return fmt.Errorf("error checking file existence for image file %s: %w", partitionImage, err)
			}
		}

		outputFile, err := os.CreateTemp("", "kernel_subkey-*.pem")
		if err != nil {
			return err
		}
		outputFile.Close()
		defer os.Remove(outputFile.Name())

		avbToolArgs := []string{
			"update_partition_descriptor",
			"--image",
			vbMetaImage,
			"--partition_image",
			partitionImage,
			"--output",
			outputFile.Name(),
			"--key",
			kernelSubkeyFile.Name(),
			"--algorithm",
			"sha256",
		}
		out, err := exec.CommandContext(ctx, s.service.AVBToolPath, avbToolArgs...).CombinedOutput()
		if err != nil {
			fmt.Printf("Error running avbtool with args %+v:\n", avbToolArgs)
			fmt.Printf("%s\n", out)
			return fmt.Errorf("error running avbtool (%s) with args %+v: %w", s.service.AVBToolPath, avbToolArgs, err)
		}
		if err = os.Rename(outputFile.Name(), vbMetaImage); err != nil {
			return err
		}
	}

	fastbootArgs := []string{"flash", "fbmeta", vbMetaImage}
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return fmt.Errorf("running fastboot flash: %w", err)
	}

	return nil
}

// getUpdatedPartitionImage returns the local path to an image file that should
// match exactly what is now installed on the DUT, on a given partition.
// For partitions that were flashed directly with an entire partition image,
// this will be the kernel build artifact that was downloaded from Android Build.
// For partitions that were dynamically modified (i.e., only a ramdisk was
// replaced), the updated image file should already have been fetched during
// updateHashFooters().
func (s *UpdateAVBMetadataState) getUpdatedPartitionImage(pi *api.KernelPrebuilts_PartitionImage) (string, error) {
	if pi.GetRamdiskName() == "" {
		abPath := pi.GetImagePath().GetPath()
		imagePath, ok := s.service.LocalArtifactPaths[abPath]
		if !ok {
			return "", fmt.Errorf("could not find local artifact path for %s in LocalArtifactPaths: %+v", abPath, s.service.LocalArtifactPaths)
		}
		return imagePath, nil
	} else {
		return filepath.Join(s.fetchedImagesDir, fmt.Sprintf("%s.img", pi.GetPartitionName())), nil
	}
}

// fetchPartitionImage fetches a partition image from the device via fastboot, and returns the local path to the image file.
func (s *UpdateAVBMetadataState) fetchPartitionImage(ctx context.Context, log *log.Logger, partitionName string) (string, error) {
	if s.fetchedImagesDir == "" {
		return "", fmt.Errorf("fetchedImagesDir not initialized")
	}
	outPath := filepath.Join(s.fetchedImagesDir, fmt.Sprintf("%s.img", partitionName))
	fastbootArgs := []string{"fetch", partitionName, outPath}
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return "", fmt.Errorf("running fastboot fetch: %w", err)
	}
	return outPath, nil
}

// rewriteHashFooter rewrites the hash footer on a partition image.
// The image file will be modified in-place on the local filesystem.
func (s *UpdateAVBMetadataState) rewriteHashFooter(ctx context.Context, log *log.Logger, partitionName, partitionImage string) error {
	imageInfo, err := os.Stat(partitionImage)
	if err != nil {
		return err
	}
	avbtoolArgs := []string{
		"add_hash_footer",
		"--image",
		partitionImage,
		"--partition_name",
		partitionName,
		"--partition_size",
		strconv.FormatInt(imageInfo.Size(), 10),
		"--salt",
		"deadbeef",
	}
	cmd := exec.CommandContext(ctx, s.service.AVBToolPath, avbtoolArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Error running avbtool with args %+v:\n%s\n", avbtoolArgs, out)
		return fmt.Errorf("error running avbtool: %w", err)
	}
	return nil
}

// flashImage flashes a partition image onto the DUT via fastboot.
func (s *UpdateAVBMetadataState) flashImage(ctx context.Context, log *log.Logger, partitionName, partitionImage string) error {
	fastbootArgs := []string{"flash", partitionName, partitionImage}
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return fmt.Errorf("error running fastboot flash with args %+v: %w", fastbootArgs, err)
	}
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

// writeKernelSubkeyFile creates a local file that contains kernelSubkeyContents,
// and returns the path to that file.
//
// It may seem silly to write this to a file when it already came from a local
// resource file. This is necessary because the local resource file doesn't get
// compiled with the rest of the Go program. So we must embed the file contents
// at compile-time, and write them to a file at run-time.
//
// (The embed library also permits embedding a filesystem, so it might seem more
// direct to embed the entire resource dir to access the original resource's
// path. However, embed.FS doesn't actually give a way to access the embedded
// files' paths. It's just a fancy filesystem-like way to access file contents.)
func writeKernelSubkeyFile() (*os.File, error) {
	f, err := os.CreateTemp("", "kernel_subkey-*.pem")
	if err != nil {
		return nil, fmt.Errorf("creating tempfile for kernel subkey: %w", err)
	}
	defer f.Close()
	if _, err := f.Write(kernelSubkeyContents); err != nil {
		os.Remove(f.Name())
		return nil, err
	}
	return f, nil
}
