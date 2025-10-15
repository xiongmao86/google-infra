// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// DLC constants and helpers
package cross_over

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

// TODO: Optimize so that we dont have to write to USB every single time.
// TODO: Set provisionOSImagePath when its ready. Currently using a cros test image as a placeholder.
// TODO: Post 9/23 deadline, remove provisionOSImagePath hardcoding here and input from provision request.
const (
	dutSeesUsbkeyWait = time.Second * 5
)

// SetupUSBState downloads the bootable provision image onto USB.
type SetupUSBState struct {
	params *CrossOverParameters
}

func NewSetupUSBState(params *CrossOverParameters) commonutils.ServiceState {
	return &SetupUSBState{
		params: params,
	}
}

func (s SetupUSBState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())
	provisionOSImagePaths := s.getProvisionOSImagePaths(ctx, log)
	var err error
	success := false
	for _, provisionOSImagePath := range provisionOSImagePaths {
		log.Printf("Attempting to download provision OS image from %s", provisionOSImagePath)
		// TODO: Instead of passing cache server url, we should pass gs path and cros-servod should build cache url from it.
		provisionImgCacheServerPath := fmt.Sprintf("http://%s:%v/download/%s", s.params.Dut.GetCacheServer().GetAddress().GetAddress(), s.params.Dut.GetCacheServer().GetAddress().GetPort(), provisionOSImagePath)
		// TODO: Move these two calls to servod into cros-servod as a composite API SetupUSBKey.
		// TODO: Deprecate primitive callServod and Exec API.
		if err = callServodRetry(ctx, log, "download_image_to_usb_dev", provisionImgCacheServerPath, s.params); err == nil {
			success = true
			log.Printf("Successfully downloaded provision OS image from caching service %s", provisionOSImagePath)
			break
		}
		log.Printf("Failed to download image from caching service %s: %v", provisionOSImagePath, err)
	}
	if !success {
		return commonutils.WrapStringInAny("INFRA: unable to download image to usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "image_usbkey_mux", "dut_sees_usbkey", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to set USB to DUT"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	// Wait for some time for the dut_sees_usbkey to take affect.
	time.Sleep(dutSeesUsbkeyWait)
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s SetupUSBState) getProvisionOSImagePaths(ctx context.Context, log *log.Logger) []string {
	board := s.params.Dut.GetChromeos().GetDutModel().GetBuildTarget()
	// TODO: chromeos-throw-away-bucket/provision-images is a private GCS bucket.
	bucket := "chromeos-throw-away-bucket"
	if partnerBucket := s.params.PartnerMetadata.GetPartnerGcsBucket(); partnerBucket != "" {
		bucket = partnerBucket
	}
	return []string{
		// Return images in precedence order, since there will be products/boards that don't have support or builds yet.
		fmt.Sprintf("%s/provision-image.bin", filepath.Dir(s.params.TargetImagePath.GetPath())), // This leverages the newer ab/ artifacts
		fmt.Sprintf("%s/provision-images/%s-provision-v10.0.0.bin", bucket, board),
		fmt.Sprintf("%s/provision-images/%s-provision-v9.0.0.bin", bucket, board),
	}
}

func (s SetupUSBState) Next() commonutils.ServiceState {
	return NewRebootFromUSBState(s.params)
}

func (s SetupUSBState) Name() string {
	return "Setup USB State"
}

func (s SetupUSBState) Retry() bool {
	return false
}
