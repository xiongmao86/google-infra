// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

// TODO: Optimize so that we dont have to write to USB every single time.
const (
	// dutSeesUsbkeyWait is the time to wait for the dut_sees_usbkey command to take effect.
	dutSeesUsbkeyWait = 5 * time.Second
)

// SetupUSBState represents the state for setting up the USB drive for provisioning.
// This state is responsible for downloading the bootable provision image onto a USB drive
// and making it accessible to the DUT.
type SetupUSBState struct {
	params *CrossOverParameters
}

// NewSetupUSBState creates a new SetupUSBState.
func NewSetupUSBState(params *CrossOverParameters) commonutils.ServiceState {
	return &SetupUSBState{
		params: params,
	}
}

// Execute is the main entry point for the SetupUSBState.
// It attempts to download a provision OS image from a list of possible paths
// and then sets the USB mux to make the drive visible to the DUT.
func (s *SetupUSBState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())

	// Get a list of possible provision OS image paths.
	provisionOSImagePaths := s.getProvisionOSImagePaths()

	var err error
	success := false
	// Attempt to download the provision OS image from the available paths.
	for _, provisionOSImagePath := range provisionOSImagePaths {
		log.Printf("Attempting to download provision OS image from %s", provisionOSImagePath)

		// Construct the full URL to the image on the cache server.
		// TODO: Instead of passing cache server url, we should pass gs path and cros-servod should build cache url from it.
		provisionImgCacheServerPath := fmt.Sprintf("http://%s:%v/download/%s", s.params.Dut.GetCacheServer().GetAddress().GetAddress(), s.params.Dut.GetCacheServer().GetAddress().GetPort(), provisionOSImagePath)

		// Download the image to the USB device.
		// TODO: Move these two calls to servod into cros-servod as a composite API SetupUSBKey.
		// TODO: Deprecate primitive callServod and Exec API.
		err = callServodRetry(ctx, log, "download_image_to_usb_dev", provisionImgCacheServerPath, s.params)
		if err == nil {
			success = true
			log.Printf("Successfully downloaded provision OS image from caching service %s", provisionOSImagePath)
			break
		}
		log.Printf("Failed to download image from caching service %s: %v", provisionOSImagePath, err)
	}

	// If the download was unsuccessful, return an error.
	if !success {
		return commonutils.WrapStringInAny("INFRA: unable to download image to usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}

	// Set the USB mux to make the drive visible to the DUT.
	if err := callServodRetry(ctx, log, "image_usbkey_mux", "dut_sees_usbkey", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to set USB to DUT"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}

	// Wait for the USB mux change to take effect.
	time.Sleep(dutSeesUsbkeyWait)

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

// getProvisionOSImagePaths returns a list of possible paths for the provision OS image.
// The paths are returned in order of precedence.
func (s *SetupUSBState) getProvisionOSImagePaths() []string {
	board := s.params.Dut.GetChromeos().GetDutModel().GetBuildTarget()

	// Use the partner's GCS bucket if available, otherwise use the default.
	// TODO: chromeos-throw-away-bucket/provision-images is a private GCS bucket.
	bucket := "chromeos-throw-away-bucket"
	if partnerBucket := s.params.PartnerMetadata.GetPartnerGcsBucket(); partnerBucket != "" {
		bucket = partnerBucket
	}

	paths := []string{}

	targetImagePath := s.params.TargetImagePath.GetPath()
	if strings.HasPrefix(targetImagePath, "android-build/") {
		parts := strings.Split(targetImagePath, "/")
		if len(parts) >= 5 {
			buildId := parts[3]
			buildTarget := parts[4]
			// This leverages the newer ab/ artifacts.
			paths = append(paths, fmt.Sprintf("android-build/builds/%s/%s/attempts/latest/artifacts/provision-image.bin", buildId, buildTarget))
		} else {
			log.Printf("Malformed android-build target image path: %s", targetImagePath)
		}
	}

	// Return images in precedence order, since there will be products/boards that don't have support or builds yet.
	return append(paths,
		fmt.Sprintf("%s/provision-images/%s-provision-v10.0.0.bin", bucket, board),
		fmt.Sprintf("%s/provision-images/%s-provision-v9.0.0.bin", bucket, board),
	)
}

// Next returns the next state in the provisioning process.
func (s *SetupUSBState) Next() commonutils.ServiceState {
	return NewRebootFromUSBState(s.params)
}

// Name returns the name of the state.
func (s *SetupUSBState) Name() string {
	return "Setup USB State"
}

// Retry indicates whether this state is retryable.
func (s *SetupUSBState) Retry() bool {
	return false
}
