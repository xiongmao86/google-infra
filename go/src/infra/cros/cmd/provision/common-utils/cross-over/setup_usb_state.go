// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// DLC constants and helpers
package cross_over

import (
	"context"
	"fmt"
	"log"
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
<<<<<<< PATCH SET (b2388e000ae3032bab0f64abb861e15cec0122db Revert "Reset servo's USB hub before provisioning")
||||||| BASE      (9186f96bd23932849ffb5a8a1eff58d1d92fb921 Reset servo's USB hub before provisioning)
	// Resetting the power to the USB stick to eliminate problems with the USB hub freezing in the servo.
	if err := callServodRetry(ctx, log, "top_usb_pwr_en", "off", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to power off top usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "top_usbkey_mux", "servo_sees_usbkey", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to set USB to host"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "top_usb_pwr_en", "on", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to power on top usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
=======
	// Resetting the power to the USB stick to eliminate problems with the USB hub freezing in the servo.
	if err := callServodRetry(ctx, log, "usb3_pwr_en", "off", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to power off top usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "top_usbkey_mux", "servo_sees_usbkey", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to set USB to host"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "usb3_pwr_en", "on", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to power on top usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
>>>>>>> BASE      (babf72e1d0e5ec49faacdf31f73e97f312c9ba4d cros-dut: Retry adb connect on connection errors)
	provisionOSImagePath := s.getProvisionOSImagePath(ctx, log)
	// TODO: Instead of passing cache server url, we should pass gs path and cros-servod should build cache url from it.
	provisionImgCacheServerPath := fmt.Sprintf("http://%s:%v/download/%s", s.params.Dut.GetCacheServer().GetAddress().GetAddress(), s.params.Dut.GetCacheServer().GetAddress().GetPort(), provisionOSImagePath[5:])
	// TODO: Move these two calls to servod into cros-servod as a composite API SetupUSBKey.
	// TODO: Deprecate primitive callServod and Exec API.
	if err := callServodRetry(ctx, log, "download_image_to_usb_dev", provisionImgCacheServerPath, s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to download image to usb"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	if err := callServodRetry(ctx, log, "image_usbkey_mux", "dut_sees_usbkey", s.params); err != nil {
		return commonutils.WrapStringInAny("INFRA: unable to set USB to DUT"), api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED, err
	}
	// Wait for some time for the dut_sees_usbkey to take affect.
	time.Sleep(dutSeesUsbkeyWait)
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s SetupUSBState) getProvisionOSImagePath(ctx context.Context, log *log.Logger) string {
	board := s.params.Dut.GetChromeos().GetDutModel().GetBuildTarget()
	// TODO: chromeos-throw-away-bucket/kimjae is a private GCS bucket, we need a new home to
	// store provision images.
	imageFileName := fmt.Sprintf("%s-provision-v9.0.0.bin", board)
	provisionOSImagePath := fmt.Sprintf("gs://chromeos-throw-away-bucket/provision-images/%s", imageFileName)
	if partnerGCSBucket := s.params.PartnerMetadata.GetPartnerGcsBucket(); partnerGCSBucket != "" {
		provisionOSImagePath = fmt.Sprintf("gs://%s/provision_images/%s", partnerGCSBucket, imageFileName)
	}
	return provisionOSImagePath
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
