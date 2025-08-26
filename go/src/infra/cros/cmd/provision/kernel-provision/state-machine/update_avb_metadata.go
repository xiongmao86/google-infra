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
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/fastboot"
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

	// dynamicallyUpdatedPartitionImagesDir is a directory that we will
	// populate with image files for partitions that were dynamically
	// updated on the DUT. In practice, this refers to partitions where we
	// flashed a single ramdisk instead of flashing a whole partition image.
	dynamicallyUpdatedPartitionImagesDir string
}

func NewUpdateAVBMetadataState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &UpdateAVBMetadataState{service: service}
}

func (s *UpdateAVBMetadataState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	// Fetch dynamically updated images. We will need to update the hashtree
	// footers for these images.
	if dir, err := s.fetchDynamicallyUpdatedPartitionImages(ctx, log); err != nil {
		// Clean up, in case the dir was partially populated.
		os.RemoveAll(dir)
		return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, fmt.Errorf("fetching dynamically updated partition images from DUT: %w", err)
	} else {
		defer os.RemoveAll(dir)
		s.dynamicallyUpdatedPartitionImagesDir = dir
	}

	// Update the AVB hashtree footers on the DUT for all dynamically
	// updated partitions. This must come before updating vbmeta.img,
	// because vbmeta.img's hash calculation depends on these rewrites.
	if err := s.updateHashFooters(ctx, log); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating hash footers: %w", err)
	}

	// Update the VBMeta struct in vbmeta.img.
	if err := s.updateVBMeta(ctx, log); err != nil {
		return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("updating vbmeta.img: %w", err)
	}
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// fetchDynamicallyUpdatedPartitionImages fetches partition images from the DUT
// for any partitions that were dynamically flashed: that is, where we flashed
// only a single ramdisk fragment, rather than a whole partition image.
//
// The return string is the directory which contains these image files.
// The filenames within that directory will all be %PARTITION_NAME%.img, where
// %PARTITION_NAME% is specified by the KernelProvisionRequest: for example,
// vendor_boot_a.img.
func (s *UpdateAVBMetadataState) fetchDynamicallyUpdatedPartitionImages(ctx context.Context, log *log.Logger) (string, error) {
	dir, err := os.MkdirTemp("", "dynamically-updated-images-*")
	if err != nil {
		return "", err
	}
	for _, pi := range s.service.KPRequest.GetPartitionImages() {
		// We only need to fetch images for dynamically updated
		// partitions: i.e., those where we flashed a ramdisk fragment
		// rather than flashing a whole partition image.
		if pi.GetRamdiskName() == "" {
			continue
		}
		imagePath := filepath.Join(dir, fmt.Sprintf("%s.img", pi.GetPartitionName()))
		fastbootArgs := []string{"fetch", pi.GetPartitionName(), imagePath}
		cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
			return dir, fmt.Errorf("running fastboot fetch: %w", err)
		}

		// Validate that the file was written OK.
		if info, err := os.Stat(imagePath); err != nil {
			return dir, fmt.Errorf("failed getting file info for fetched image file %s: %w", imagePath, err)
		} else {
			log.Printf("Fetched partition image for partition %s to path %s (%d bytes)", pi.GetPartitionName(), imagePath, info.Size())
		}
	}
	return dir, nil
}

// updateHashFooters rewrites the AVB hash footer on the local image file for
// any partition images that were dynamically updated, and then flashes the
// updated images (with updated footers) onto the DUT.
func (s *UpdateAVBMetadataState) updateHashFooters(ctx context.Context, log *log.Logger) error {
	for _, pi := range s.service.KPRequest.GetPartitionImages() {
		// We only need to update hash footers for partitions that were
		// dynamically updated: i.e., where only a ramdisk fragment was
		// provisioned.
		if pi.GetRamdiskName() == "" {
			continue
		}

		imagePath := filepath.Join(s.dynamicallyUpdatedPartitionImagesDir, fmt.Sprintf("%s.img", pi.GetPartitionName()))
		imageInfo, err := os.Stat(imagePath)
		if err != nil {
			return fmt.Errorf("failed to read image file for dynamically updated partition %s at %s: %w", pi.GetPartitionName(), imagePath, err)
		}

		// Get the partition name without the "_a" or "_b" suffix.
		// For example, vendor_boot_a would become vendor_boot.
		var shortPartitionName string
		if strings.HasSuffix(pi.GetPartitionName(), "_a") {
			shortPartitionName, _ = strings.CutSuffix(pi.GetPartitionName(), "_a")
		} else if strings.HasSuffix(pi.GetPartitionName(), "_b") {
			shortPartitionName, _ = strings.CutSuffix(pi.GetPartitionName(), "_b")
		} else {
			shortPartitionName = pi.GetPartitionName()
		}

		// Run avbtool to rewrite the hash footer on the local file.
		// The local file will be modified in-place.
		avbToolArgs := []string{
			"add_hash_footer",
			"--image",
			imagePath,
			"--partition_name",
			shortPartitionName,
			"--partition_size",
			strconv.FormatInt(imageInfo.Size(), 10),
			"--salt",
			"deadbeef",
		}
		cmd := exec.CommandContext(ctx, s.service.AVBToolPath, avbToolArgs...)
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("Error running avbtool with args %+v:\n%s\n", avbToolArgs, out)
			return fmt.Errorf("error running avbtool: %w", err)
		}
		log.Printf("Updated AVB hash footer for partition %s at %s.", pi.GetPartitionName(), imagePath)

		// Run fastboot flash to write the updated image to the DUT.
		fastbootArgs := []string{"flash", pi.GetPartitionName(), imagePath}
		cmd = fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
			return fmt.Errorf("error running fastboot flash: %w", err)
		}
		log.Printf("Flashed partition %s with new AVB hash footer.", pi.GetPartitionName())
	}
	return nil
}

// updateVBMeta writes a new vbmeta.img onto the DUT.
func (s *UpdateAVBMetadataState) updateVBMeta(ctx context.Context, log *log.Logger) error {
	kernelSubkeyFile, err := writeKernelSubkeyFile()
	if err != nil {
		return fmt.Errorf("writing kernel subkey file: %w", err)
	}
	defer os.Remove(kernelSubkeyFile.Name())

	// latestVBMetaImagePath tracks the vbmeta.img file with the most
	// updated partition descriptors. It starts as the original vbmeta.img
	// that was pulled from the DUT. After we are done iterating, the final
	// latestVBMetaImagePath will be the file we need to flash onto the DUT.
	latestVBMetaImagePath := s.service.VBMetaImgPath

	// Create a tempdir to store intermediate output vbmeta.img files.
	tmpVBMetaImagesDir, err := os.MkdirTemp("", "tmp-vbmeta-images-*")
	if err != nil {
		return err
	}

	for i, pi := range s.service.KPRequest.GetPartitionImages() {
		// Find the local image file that matches the partition image on
		// the DUT.
		var partitionImagePath string
		if pi.GetRamdiskName() == "" {
			abPath := pi.GetImagePath().GetPath()
			var ok bool
			partitionImagePath, ok = s.service.LocalArtifactPaths[abPath]
			if !ok {
				return fmt.Errorf("could not find local image path for %s in LocalArtifactPaths: %+v", abPath, s.service.LocalArtifactPaths)
			}
		} else {
			partitionImagePath = filepath.Join(s.dynamicallyUpdatedPartitionImagesDir, fmt.Sprintf("%s.img", pi.GetPartitionName()))
		}

		// Validate that the local image file exists.
		if info, err := os.Stat(partitionImagePath); err != nil {
			return fmt.Errorf("failed to get file info for partition image %s: %w", partitionImagePath, err)
		} else if info.Size() == 0 {
			return fmt.Errorf("partition image file %s has size 0", partitionImagePath)
		}

		outputPath := filepath.Join(tmpVBMetaImagesDir, fmt.Sprintf("vbmeta-%d.img", i))
		avbToolArgs := []string{
			"update_partition_descriptor",
			"--image",
			latestVBMetaImagePath,
			"--partition_image",
			partitionImagePath,
			"--output",
			outputPath,
			"--key",
			kernelSubkeyFile.Name(),
			"--algorithm",
			"SHA256_RSA4096",
		}
		log.Printf("Updating vbmeta image %s with avbtool args %+v...\n", latestVBMetaImagePath, avbToolArgs)
		if out, err := exec.CommandContext(ctx, s.service.AVBToolPath, avbToolArgs...).CombinedOutput(); err != nil {
			log.Printf("Error running avbtool with args %+v:\n%s\n", avbToolArgs, out)
			return fmt.Errorf("error running avbtool on vbmeta.img: %w", err)
		}

		latestVBMetaImagePath = outputPath
	}

	// Flash the fully updated VBMeta image onto the DUT.
	fastbootArgs := []string{"flash", "vbmeta", latestVBMetaImagePath}
	cmd := fastboot.CommandContext(ctx, s.service.FastbootPath, fastbootArgs, s.service.GetDUTAddress())
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("Error running fastboot with args %+v:\n%s\n", fastbootArgs, out)
		return fmt.Errorf("error running fastboot flash: %w", err)
	}
	log.Printf("Flashed vbmeta partition with fully updated vbmeta.img file %s.", latestVBMetaImagePath)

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
