// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/components/cros"
	"go.chromium.org/infra/cros/recovery/internal/components/servo"
	"go.chromium.org/infra/cros/recovery/internal/components/urlpath"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/logger/metrics"
	"go.chromium.org/infra/cros/recovery/namespace"
	"go.chromium.org/infra/cros/recovery/tlw"
	"go.chromium.org/infra/cros/recovery/version"
)

const (
	provisionOSImagePath = "gs://chromeos-throw-away-bucket/provision-images"
)

// TODO(b/443827927): Add v10.0.0 when tested by kimjae@. Also remove v8.0.2-a.
var provisionOSImageVersions = []string{"v9.0.0", "v8.0.2-a"}

// provisionExec performs provisioning of the device.
//
// To prevent reboot of device please provide action exec argument 'no_reboot'.
// To provide custom image data please use 'os_name', 'os_bucket', 'os_image_path'.
func provisionExec(ctx context.Context, info *execs.ExecInfo) error {
	argsMap := info.GetActionArgs(ctx)
	osImageName := argsMap.AsString(ctx, "os_name", "")
	if osImageName == "" {
		sv, err := version.ByResource(
			ctx,
			version.Type(argsMap.AsString(ctx, "device_type", "")),
			info.GetDut(),
			info.GetActiveResource())
		if err != nil {
			return errors.Annotate(err, "cros provision").Err()
		}
		osImageName = sv.GetOsImagePath()
	}
	if osImageName == "" {
		return errors.Reason("cros provision: os image not provided").Err()
	}
	log.Debugf(ctx, "Used OS image name: %s", osImageName)
	osImageBucket := argsMap.AsString(ctx, "os_bucket", gsCrOSImageBucket)
	log.Debugf(ctx, "Used OS bucket name: %s", osImageBucket)
	osImagePath := argsMap.AsString(ctx, "os_image_path", fmt.Sprintf("%s/%s", osImageBucket, osImageName))
	log.Debugf(ctx, "Used OS image path: %s", osImagePath)
	req := &tlw.ProvisionRequest{
		Resource:        info.GetActiveResource(),
		PreventReboot:   false,
		SystemImagePath: osImagePath,
	}
	if _, ok := argsMap["no_reboot"]; ok {
		req.PreventReboot = true
		log.Debugf(ctx, "Cros provision will be perform without reboot.")
	}
	log.Debugf(ctx, "Cros provision OS image path: %s", req.SystemImagePath)
	err := info.GetAccess().Provision(ctx, req)
	return errors.WrapIf(err, "cros provision")
}

// Download image to the USB-drive.
//
// To provide custom image data please use 'os_name', 'os_bucket', 'os_image_path'.
func downloadImageToUSBExec(ctx context.Context, info *execs.ExecInfo) error {
	sv, err := version.ByDut(ctx, info.GetDut())
	if err != nil {
		return errors.Annotate(err, "download image to usb-drive").Err()
	}
	servoHost := info.GetDut().GetChromeos().GetServo()
	if servoHost == nil {
		return errors.Reason("download image to usb-drive: setup does not have servo").Err()
	}
	info.AddObservation(metrics.NewStringObservation("usbkey_model", servoHost.GetUsbDrive().GetManufacturer()))
	info.AddObservation(metrics.NewStringObservation("usbkey_state", servoHost.GetUsbkeyState().String()))
	argsMap := info.GetActionArgs(ctx)
	osImageName := argsMap.AsString(ctx, "os_name", sv.GetOsImagePath())
	log.Debugf(ctx, "Used OS image name: %s", osImageName)
	osImageBucket := argsMap.AsString(ctx, "os_bucket", gsCrOSImageBucket)
	log.Debugf(ctx, "Used OS bucket name: %s", osImageBucket)
	osImagePath := argsMap.AsString(ctx, "os_image_path", fmt.Sprintf("%s/%s", osImageBucket, osImageName))
	log.Debugf(ctx, "Used OS image path: %s", osImagePath)
	// Requesting convert GC path to caches service path.
	// Example: `http://Addr:8082/download/chromeos-image-archive/board-release/R99-XXXXX.XX.0/`
	downloadPath, err := info.GetAccess().GetCacheUrl(ctx, info.GetDut().Name, osImagePath)
	if err != nil {
		return errors.Annotate(err, "download image to usb-drive").Err()
	}
	// Path provided by TLS cannot be used for downloading and/or extracting the image file.
	// But we can utilize the address of caching service and apply some string manipulation to construct the URL that can be used for this.
	// Example: `http://Addr:8082/extract/chromeos-image-archive/board-release/R99-XXXXX.XX.0/chromiumos_test_image.tar.xz?file=chromiumos_test_image.bin`
	extractPath := strings.Replace(downloadPath, "/download/", "/extract/", 1)
	pathWithIds, err := urlpath.EnrichWithTrackingIds(ctx, extractPath)
	if err != nil {
		return errors.Annotate(err, "download image to usb-drive").Err()
	}
	image := fmt.Sprintf("%s/chromiumos_test_image.tar.xz?file=chromiumos_test_image.bin", pathWithIds)
	log.Debugf(ctx, "Download image for USB-drive: %s", image)

	run := info.NewRunner(servoHost.GetName())
	servod := info.NewServod()
	fileCheck := true
	usbDrivePath, _, err := servo.USBDrivePath(ctx, fileCheck, run, servod, info.NewLogger())
	if err != nil {
		return errors.Annotate(err, "download image to usb-drive: failed to get usb drive path").Err()
	}
	_, err = run(ctx, info.GetExecTimeout(), fmt.Sprintf("image_downloader --device=%s --image_path=%s", usbDrivePath, image))
	if err != nil {
		log.Debugf(ctx, "image_downloader failed. Error: %s", err)
	}

	// If we fail we can detect issues with USB-drive, so we can mark it for replacement.
	// Example:
	if err != nil && strings.Contains(err.Error(), "Read-only file system:") {
		log.Debugf(ctx, "USB-drive is read-only, it is recommended to replace the device.")
		metrics.DefaultActionAddObservations(ctx, metrics.NewStringObservation("servo_usb_replacement_reason", "read-only"))
		servoHost.UsbkeyState = tlw.HardwareState_HARDWARE_NEED_REPLACEMENT
	}
	return errors.WrapIf(err, "download image to usb-drive")
}

// TODO(b/450657675): Review after the product source is established.
var modelsWithSpecialTargetName = map[string]bool{
	"brya|redrix": true,
}

func downloadProvisionImageToUSBExec(ctx context.Context, info *execs.ExecInfo) error {
	servoHost := info.GetDut().GetChromeos().GetServo()
	if servoHost == nil {
		return errors.Reason("download provision image to usb-drive: setup does not have servo").Err()
	}
	board := info.GetDut().GetBoard()
	model := info.GetDut().GetModel()
	if board == "" || model == "" {
		return errors.Reason("download provision image to usb-drive: board or model data are missing").Err()
	}
	// By default, the image name is `{board}-provision-v{version}.bin`
	productName := board
	// Some models have a special provision image name like `{model}-provision-v{version}.bin`.
	if modelsWithSpecialTargetName[board+"|"+model] {
		productName = model
	}

	info.AddObservation(metrics.NewStringObservation("usbkey_model", servoHost.GetUsbDrive().GetManufacturer()))
	info.AddObservation(metrics.NewStringObservation("usbkey_state", servoHost.GetUsbkeyState().String()))
	argsMap := info.GetActionArgs(ctx)
	imageVersions := provisionOSImageVersions
	// If image version is specified then we will use only that version.
	if userImageVersion := argsMap.AsString(ctx, "image_version", ""); userImageVersion != "" {
		log.Debugf(ctx, "Using user specified provision image version: %s", userImageVersion)
		imageVersions = []string{userImageVersion}
	}

	provisionPath := provisionOSImagePath
	// For partners we must use provisioning OS from their bucket
	if namespace.IsPartner(ctx) {
		provisionPath = fmt.Sprintf("%s/provision_images", gsCrOSImageBucket)
	}
	run := info.NewRunner(servoHost.GetName())
	servod := info.NewServod()
	fileCheck := true
	usbDrivePath, _, err := servo.USBDrivePath(ctx, fileCheck, run, servod, info.NewLogger())
	if err != nil {
		return errors.Annotate(err, "download provision image to usb-drive: failed to get usb drive path").Err()
	}
	var successfulDownloadVersion string
	for _, imageVersion := range imageVersions {
		// Example: `gs://chromeos-throw-away-bucket/provision-images/<BOAD>-provision-v<X.X.X-Y>.bin`
		imagePath := fmt.Sprintf("%s/%s-provision-%s.bin", provisionPath, productName, imageVersion)
		log.Debugf(ctx, "Trying to download provision image to usb-drive: %s", imagePath)

		// Requesting convert GC path to caches service path.
		// Example: `http://Addr:8082/download/chromeos-image-archive/board-release/R99-XXXXX.XX.0/`
		downloadPath, err := info.GetAccess().GetCacheUrl(ctx, info.GetDut().Name, imagePath)
		if err != nil {
			log.Debugf(ctx, "Failed to download %q, trying another...", imagePath)
			continue
		}
		_, err = run(ctx, info.GetExecTimeout(), fmt.Sprintf("image_downloader --device=%s --image_path=%s", usbDrivePath, downloadPath))
		// If we fail we can detect issues with USB-drive, so we can mark it for replacement.
		// Example:
		if err != nil && strings.Contains(err.Error(), "Read-only file system:") {
			log.Debugf(ctx, "USB-drive is read-only, it is recommended to replace the device.")
			metrics.DefaultActionAddObservations(ctx, metrics.NewStringObservation("servo_usb_replacement_reason", "read-only"))
			servoHost.UsbkeyState = tlw.HardwareState_HARDWARE_NEED_REPLACEMENT
			break
		}
		if err != nil {
			log.Debugf(ctx, "Download provision image to usb-drive failed. Error: %s", err)
			continue
		}
		log.Debugf(ctx, "Successfully downloaded provision image to usb-drive: %q", imagePath)
		log.Debugf(ctx, "Download image for USB-drive: %s", downloadPath)
		successfulDownloadVersion = imageVersion
		break
	}
	if successfulDownloadVersion == "" {
		return errors.Reason("download provision image to usb-drive: failed to download provision image").Err()
	}
	metrics.DefaultActionAddObservations(ctx,
		metrics.NewStringObservation("light_provision_image_version", successfulDownloadVersion))

	return nil
}

const (
	// provisionFailed - A flag file to indicate provision failures.
	// The file's location in stateful means that on successful update
	// it will be removed.  Thus, if this file exists, it indicates that
	// we've tried and failed in a previous attempt to update.
	// The file will be created every time a OS provision is kicked off.
	// TODO(b/229309510): Remove old marker file when new marker file is in use.
	provisionFailed       = "/var/tmp/provision_failed"
	provisionFailedMarker = "/mnt/stateful_partition/unencrypted/provision_failed"
)

// isLastProvisionSuccessfulExec confirms that the DUT successfully finished
// its last provision job.
//
// At the start of any update (e.g. for a Provision job), the code creates
// a marker file. The file will be removed if an update finishes successfully.
// Thus, the presence of the file indicates that a prior update failed.
// The verifier tests for the existence of the marker file and fails if
// it still exists.
func isLastProvisionSuccessfulExec(ctx context.Context, info *execs.ExecInfo) error {
	run := info.DefaultRunner()
	if _, err := run(ctx, 20*time.Second, fmt.Sprintf("test -f %s", provisionFailed)); err == nil {
		return errors.Reason("last provision successful: found fail provision marker on %q", provisionFailed).Err()
	}
	if _, err := run(ctx, 20*time.Second, fmt.Sprintf("test -f %s", provisionFailedMarker)); err == nil {
		return errors.Reason("last provision successful: found fail provision marker on %q", provisionFailedMarker).Err()
	}
	return nil
}

// isCameraboxTabletOnOSVersionExec check if the tablet is on the required os
// version.
func isCameraboxTabletOnOSVersionExec(ctx context.Context, info *execs.ExecInfo) error {
	rv, err := version.ByDut(ctx, info.GetDut())
	if err != nil {
		return errors.Annotate(err, "camerabox tablet match os version").Err()
	}
	expectedOS := rv.GetOsImagePath()
	log.Debugf(ctx, "Expected version: %s", expectedOS)
	fromDevice, err := cros.ReleaseBuildPath(ctx, info.DefaultRunner(), info.NewLogger())
	if err != nil {
		return errors.Annotate(err, "camerabox tablet match os version").Err()
	}
	log.Debugf(ctx, "Version on device: %s", fromDevice)
	if fromDevice != expectedOS {
		return errors.Reason("camerabox tablet os version: mismatch, expected %q, found %q", expectedOS, fromDevice).Err()
	}
	return nil
}

// provisionCameraboxTabletExec
func provisionCameraboxTabletExec(ctx context.Context, info *execs.ExecInfo) error {
	rv, err := version.ByDut(ctx, info.GetDut())
	if err != nil {
		return errors.Annotate(err, "camerabox tablet match os version").Err()
	}
	chartOSName := rv.GetOsImagePath()
	osImagePath := fmt.Sprintf("%s/%s", gsCrOSImageBucket, chartOSName)
	log.Debugf(ctx, "Used OS image path: %s", osImagePath)
	req := &tlw.ProvisionRequest{
		Resource:        info.GetActiveResource(),
		PreventReboot:   false,
		SystemImagePath: osImagePath,
	}
	log.Debugf(ctx, "Provision camerabox tablet with image path: %s", req.SystemImagePath)
	err = info.GetAccess().Provision(ctx, req)
	return errors.WrapIf(err, "provision camerabox tablet")
}

func init() {
	execs.Register("cros_provision", provisionExec)
	execs.Register("servo_download_image_to_usb", downloadImageToUSBExec)
	execs.Register("servo_download_provision_image_to_usb", downloadProvisionImageToUSBExec)
	execs.Register("cros_is_last_provision_successful", isLastProvisionSuccessfulExec)
	execs.Register("is_camerabox_tablet_on_os_version", isCameraboxTabletOnOSVersionExec)
	execs.Register("provision_camerabox_tablet", provisionCameraboxTabletExec)
}
