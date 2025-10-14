// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package service contains the service definition of the kernel-provision
// container.
package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	storage_path "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/cmd/cft/common/adb"
	"go.chromium.org/infra/cros/cmd/cft/common/fastboot"
)

// KernelProvisionService represents the overall kernel provisioning service.
// This struct should contain all necessary values that needed to be accessed by
// any of the state machine's states.
type KernelProvisionService struct {
	KPRequest *api.KernelPrebuilts
	// OSImagePath is the storage path of the OS image that was installed onto the DUT.
	OSImagePath *storage_path.StoragePath
	DUT         *labapi.Dut
	// LocalArtifactPaths contains the local paths to the downloaded kernel prebuilt artifacts that will be flashed.
	// The keys are the full Android Build paths (i.e., partition_image.image_path.Path),
	// and the values are absolute local paths to the downloaded files.
	LocalArtifactPaths map[string]string
	// ImagesToFlash contains the final map of partition names to the local image paths that should be flashed.
	ImagesToFlash map[string]string
	// VBMetaImgPath is the local path of the vbmeta.img that was pulled from the DUT.
	VBMetaImgPath string
	// FastbootPath contains the local path to the downloaded fastboot executable.
	FastbootPath string
	// OtaToolsBinDir contains the local path to the extracted otatools/bin directory.
	OTAToolsBinDir string
	// OriginalGBBFlags contains the DUT's GBB flags before provisioning the kernel.
	OriginalGBBFlags string
	// TempDir is the path to the shared temporary directory for the entire run.
	TempDir string
}

func NewKernelProvisionService(kp *api.KernelPrebuilts, osImagePath *storage_path.StoragePath, dut *labapi.Dut) *KernelProvisionService {
	return &KernelProvisionService{
		KPRequest:          kp,
		OSImagePath:        osImagePath,
		DUT:                dut,
		LocalArtifactPaths: map[string]string{},
		ImagesToFlash:      map[string]string{},
	}
}

// GetDUTAddress returns the SSH address of the DUT.
func (s *KernelProvisionService) GetDUTAddress() string {
	return s.DUT.GetChromeos().GetSsh().GetAddress()
}

// OtaToolCommand creates an exec.Cmd for a tool from the otatools suite.
// It ensures that the tool can find its dependencies by setting the PATH.
func (s *KernelProvisionService) OtaToolCommand(ctx context.Context, tool string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, filepath.Join(s.OTAToolsBinDir, tool), args...)
	// Prepend the otatools bin dir to the path
	cmd.Env = append(os.Environ(), "PATH="+s.OTAToolsBinDir+":"+os.Getenv("PATH"))
	return cmd
}

// FastbootCommand creates an exec.Cmd for a fastboot command.
func (s *KernelProvisionService) FastbootCommand(ctx context.Context, args ...string) *exec.Cmd {
	return fastboot.CommandContext(ctx, s.FastbootPath, args, s.GetDUTAddress())
}

// GetKernelVersion returns the kernel version currently installed on the DUT.
func (s *KernelProvisionService) GetKernelVersion(ctx context.Context, log *log.Logger) (string, error) {
	if err := adb.RetrySetupAdb(log, s.GetDUTAddress(), time.Minute); err != nil {
		return "", fmt.Errorf("connecting to adb: %s", err)
	}
	out, err := adb.AdbShellCmd([]string{"uname", "-a"}, s.GetDUTAddress(), log, 3, 60)
	if err != nil {
		log.Println("Error running `uname -a` on DUT:")
		log.Println(out)
		return "", fmt.Errorf("running uname -a: %w", err)
	}
	return strings.TrimSpace(out), nil
}

// Cleanup removes the temporary directory and invalidates the path.
func (s *KernelProvisionService) Cleanup() error {
	if s.TempDir == "" {
		return nil
	}
	err := os.RemoveAll(s.TempDir)
	// Invalidate the path to prevent further use.
	s.TempDir = ""
	return err
}
