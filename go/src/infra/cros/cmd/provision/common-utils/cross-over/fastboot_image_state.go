// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/common-utils/cache"
)

const (
	decompressedFilename = "al.bin"
	artifactName         = "android-desktop_image.bin.gz"
	fastbootBinaryName   = "fastboot"
	bytesInMegabyte      = 1024 * 1024
	workingDir           = "/var/cache"
	fastbootFile         = "/var/cache/fastboot"
)

// FastbootImageState downloads the image from the caching service
type FastbootImageState struct {
	params *CrossOverParameters
}

func NewFastbootImageState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootImageState{
		params: params,
	}
}

func (s FastbootImageState) extractDownloadParameters() (string, string, error) {
	targetImgPath := s.params.TargetImagePath.GetPath()
	buildId, err := targetBuild(targetImgPath)
	if err != nil {
		return "", "", fmt.Errorf("unable to parse build ID from path: %w", err)
	}
	launchTarget, err := extractTargetLaunch(targetImgPath)
	if err != nil {
		return "", "", fmt.Errorf("unable to parse launch target from path: %w", err)
	}
	return buildId, launchTarget, nil
}

func printFileSize(log *log.Logger, targetFile string) {
	stat, err := os.Stat(targetFile)
	if err != nil {
		log.Printf("Could not stat file %s: %v", targetFile, err)
	} else {
		log.Printf("File Name: %s | Size: %.2fMB", stat.Name(), float64(stat.Size())/bytesInMegabyte)
	}
}

func decompressFile(log *log.Logger, tempFile string, destinationPath string) error {
	originalFile, err := os.Open(tempFile)
	if err != nil {
		err := fmt.Errorf("failed to open image file: %w", err)
		log.Println(err.Error())
		return err
	}
	defer originalFile.Close()

	destinationFile, err := os.Create(destinationPath)
	if err != nil {
		err := fmt.Errorf("failed to create destination file: %w", err)
		log.Println(err.Error())
		return err
	}
	defer destinationFile.Close()

	gzipReader, err := gzip.NewReader(originalFile)
	if err != nil {
		err := fmt.Errorf("failed to create gzip reader: %w", err)
		log.Println(err.Error())
		return err
	}
	defer gzipReader.Close()

	// Disabling Multistream is necessary to ignore trailing garbage at end of file
	gzipReader.Multistream(false)

	if _, err := io.Copy(destinationFile, gzipReader); err != nil {
		err := fmt.Errorf("failed to copy decompressed data: %w", err)
		log.Println(err.Error())
		return err
	}

	return nil
}

func (s FastbootImageState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	// Get build ID and launch target
	buildId, launchTarget, err := s.extractDownloadParameters()
	if err != nil {
		err := fmt.Errorf("failed to extract download parameters: %w", err)
		log.Println(err.Error())
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_INVALID_REQUEST, err
	}
	log.Printf("buildId: %s, launchTarget: %s", buildId, launchTarget)

	// Create new client
	cacheServer := s.params.Dut.CacheServer.GetAddress()
	cacheServerURL := url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("%s:%d", cacheServer.GetAddress(), cacheServer.GetPort()),
	}
	client, err := cache.NewClient(cacheServerURL)
	if err != nil {
		err := fmt.Errorf("failed to create client: %w", err)
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}

	// Download artifact to a temporary directory
	tempFile, _, err := client.DownloadABArtifact(buildId, launchTarget, artifactName)
	if err != nil {
		err := fmt.Errorf("unable to download artifact: %w", err)
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}
	log.Printf("successfully downloaded image: %s", tempFile)

	// Use helper function to decompress file
	printFileSize(log, tempFile)
	destinationPath := filepath.Join(workingDir, decompressedFilename)
	if err := decompressFile(log, tempFile, destinationPath); err != nil {
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}
	printFileSize(log, destinationPath)

	log.Println("successfully decompressed image")

	// Download fastboot binary to a temporary directory
	fastbootTempFile, _, err := client.DownloadABArtifact(buildId, launchTarget, fastbootBinaryName)
	if err != nil {
		err := fmt.Errorf("unable to download fastboot binary: %w", err)
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}

	// Move the fastboot binary to the working directory
	err = os.Rename(fastbootTempFile, fastbootFile)
	if err != nil {
		err := fmt.Errorf("unable to move fastboot binary from temporary directory to working directory: %w", err)
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}
	log.Println("successfully downloaded fastboot binary and moved it to the working directory")

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootImageState) Next() commonutils.ServiceState {
	return NewFastbootFlashState(s.params)
}

func (s FastbootImageState) Name() string {
	return "Fastboot Image State"
}

func (s FastbootImageState) Retry() bool {
	return false
}
