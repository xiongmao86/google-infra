// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package statemachine contains the individual states representing the kernel
// provision state machine.
package statemachine

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

// ModifyVendorBootImageState is responsible for host-side image modifications
// for partitions that have ramdisk fragments. For each such partition (e.g. vendor_boot),
// it fetches the image, unpacks it, replaces the ramdisk, repacks it, and signs it.
// The final image path is then added to the service's ImagesToFlash map.
type ModifyVendorBootImageState struct {
	service             *service.KernelProvisionService
	enableSerialConsole bool
}

func NewModifyVendorBootImageState(service *service.KernelProvisionService) commonutils.ServiceState {
	return &ModifyVendorBootImageState{
		service: service,
	}
}

func (s *ModifyVendorBootImageState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	// Group ramdisk fragments by partition.
	partitionsToUpdate := make(map[string][]*api.KernelPrebuilts_PartitionImage)
	for _, pi := range s.service.KPRequest.GetPartitionImages() {
		if pi.GetRamdiskName() != "" {
			partitionsToUpdate[pi.GetPartitionName()] = append(partitionsToUpdate[pi.GetPartitionName()], pi)
		}
	}

	for partitionName, ramdisks := range partitionsToUpdate {
		if err := s.repackAndSignPartition(ctx, log, partitionName, ramdisks); err != nil {
			return nil, api.InstallResponse_STATUS_PROVISIONING_FAILED, fmt.Errorf("failed to repack and sign partition %s: %w", partitionName, err)
		}
	}

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// repackAndSignPartition handles the entire host-side modification for a partition.
func (s *ModifyVendorBootImageState) repackAndSignPartition(ctx context.Context, log *log.Logger, partitionName string, ramdisks []*api.KernelPrebuilts_PartitionImage) error {
	workDir, err := os.MkdirTemp("", "repack-*")
	if err != nil {
		return fmt.Errorf("failed to create work dir: %w", err)
	}
	log.Printf("Work directory for %s: %s", partitionName, workDir)

	// 1. Fetch original partition image
	originalImagePath := filepath.Join(workDir, "original.img")
	fetchArgs := []string{"fetch", partitionName, originalImagePath}
	if out, err := s.service.FastbootCommand(ctx, fetchArgs...).CombinedOutput(); err != nil {
		log.Printf("Error running fastboot fetch for %s:\n%s\n", partitionName, out)
		return fmt.Errorf("running fastboot fetch: %w", err)
	}
	originalImageInfo, err := os.Stat(originalImagePath)
	if err != nil {
		return fmt.Errorf("failed to stat original image %s: %w", originalImagePath, err)
	}
	log.Printf("Fetched original partition %s to %s (%d bytes)", partitionName, originalImagePath, originalImageInfo.Size())

	// 2. Unpack
	unpackedDir := filepath.Join(workDir, "unpacked")
	if err := os.Mkdir(unpackedDir, 0755); err != nil {
		return fmt.Errorf("failed to create unpacked dir: %w", err)
	}
	unpackArgs := []string{"--boot_img", originalImagePath, "--out", unpackedDir, "--format=mkbootimg", "-0"}
	var mkbootimgArgsRaw, stderr bytes.Buffer
	unpackCmd := s.service.OtaToolCommand(ctx, "unpack_bootimg", unpackArgs...)
	unpackCmd.Stdout = &mkbootimgArgsRaw
	unpackCmd.Stderr = &stderr
	if err := unpackCmd.Run(); err != nil {
		log.Printf("unpack_bootimg stdout:\n%s", mkbootimgArgsRaw.String())
		log.Printf("unpack_bootimg stderr:\n%s", stderr.String())
		return fmt.Errorf("failed to run unpack_bootimg: %w", err)
	}
	mkbootimgArgs := strings.Split(strings.TrimRight(mkbootimgArgsRaw.String(), "\x00"), "\x00")
	log.Printf("Got mkbootimg args: %+v", mkbootimgArgs)

	if s.enableSerialConsole {
		for i, arg := range mkbootimgArgs {
			if arg == "--vendor_cmdline" {
				if i+1 < len(mkbootimgArgs) {
					cmdline := mkbootimgArgs[i+1]
					newCmdline := strings.Replace(cmdline, "console=null", "console=ttyS0,115200 printk.devkmsg=on initcall_debug DEBUG=2", 1)
					if newCmdline != cmdline {
						mkbootimgArgs[i+1] = newCmdline
						log.Printf("Modified vendor_cmdline to enable serial console.")
					}
				}
				break
			}
		}
	}

	// 3. Replace ramdisks
	for _, ramdisk := range ramdisks {
		newRamdiskPath, ok := s.service.LocalArtifactPaths[ramdisk.GetImagePath().GetPath()]
		if !ok {
			return fmt.Errorf("local path for ramdisk %s not found", ramdisk.GetImagePath().GetPath())
		}
		destRamdiskSymlink := filepath.Join(unpackedDir, "vendor-ramdisk-by-name", "ramdisk_"+ramdisk.GetRamdiskName())
		realPath, err := os.Readlink(destRamdiskSymlink)
		if err != nil {
			return fmt.Errorf("failed to read symlink %s: %w", destRamdiskSymlink, err)
		}
		absRealPath := filepath.Join(filepath.Dir(destRamdiskSymlink), realPath)
		log.Printf("Replacing ramdisk %s (at %s) with %s", ramdisk.GetRamdiskName(), absRealPath, newRamdiskPath)
		if err := common.CopyFile(newRamdiskPath, absRealPath); err != nil {
			return fmt.Errorf("failed to copy new ramdisk: %w", err)
		}
	}

	// 4. Repack
	repackedImagePath := filepath.Join(workDir, "repacked.img")
	mkbootimgArgs = append(mkbootimgArgs, "--vendor_boot", repackedImagePath)
	if out, err := s.service.OtaToolCommand(ctx, "mkbootimg", mkbootimgArgs...).CombinedOutput(); err != nil {
		log.Printf("Error running mkbootimg:\n%s\n", out)
		return fmt.Errorf("failed to run mkbootimg: %w", err)
	}
	log.Printf("Repacked vendor boot image to %s", repackedImagePath)

	// 5. Add hash footer
	signedImagePath := filepath.Join(workDir, "signed.img")
	if err := common.CopyFile(repackedImagePath, signedImagePath); err != nil {
		return fmt.Errorf("failed to copy repacked image for signing: %w", err)
	}
	var shortPartitionName string
	if strings.HasSuffix(partitionName, "_a") {
		shortPartitionName, _ = strings.CutSuffix(partitionName, "_a")
	} else if strings.HasSuffix(partitionName, "_b") {
		shortPartitionName, _ = strings.CutSuffix(partitionName, "_b")
	} else {
		shortPartitionName = partitionName
	}
	avbtoolArgs := []string{
		"add_hash_footer",
		"--image", signedImagePath,
		"--partition_name", shortPartitionName,
		"--partition_size", strconv.FormatInt(originalImageInfo.Size(), 10),
	}
	if out, err := s.service.OtaToolCommand(ctx, "avbtool", avbtoolArgs...).CombinedOutput(); err != nil {
		log.Printf("Error running avbtool add_hash_footer:\n%s\n", out)
		return fmt.Errorf("failed to run avbtool add_hash_footer: %w", err)
	}
	log.Printf("Added hash footer to %s", signedImagePath)
	s.service.ImagesToFlash[partitionName] = signedImagePath
	log.Printf("Added final signed image %s for partition %s to the flashing map.", signedImagePath, partitionName)

	return nil
}

func (s *ModifyVendorBootImageState) Next() commonutils.ServiceState {
	return NewUpdateAVBMetadataState(s.service)
}

func (s *ModifyVendorBootImageState) Name() string {
	return "Kernel-Provision Modify Vendor Boot Image"
}

func (s *ModifyVendorBootImageState) Retry() bool {
	return false
}
