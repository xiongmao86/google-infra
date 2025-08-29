// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bols

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

// CommandExecutor defines an interface for running commands, abstracting the
// execution environment (e.g., local host vs. Docker container).
type CommandExecutor interface {
	// RunCommand executes a command and returns its standard output.
	RunCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error)
}

// BolsExecutor is a helper that executes commands and logs messages.
// It can be used for various tasks that require command execution, such as getting servo topology.
type BolsExecutor struct {
	Executor CommandExecutor
	logger   *log.Logger
}

// NewBolsExecutor creates a new BolsExecutor.
func NewBolsExecutor(executor CommandExecutor, logger *log.Logger) *BolsExecutor {
	return &BolsExecutor{
		Executor: executor,
		logger:   logger,
	}
}

const (
	servoBasePath         = "/sys/bus/usb/devices"
	minServoPathLength    = len(servoBasePath + "/X")
	serialNumberFileName  = "serial"
	servoTailSplitter     = "."
	vendorIdFileName      = "idVendor"
	productIdFileName     = "idProduct"
	servoHubFileName      = "devpath"
	productFileName       = "product"
	configurationFileName = "configuration"
	dolosCmd              = "/usr/bin/doloscmd"
)

// vidPidServoTypes is a mapping of various VID:PID values to servo types.
var vidPidServoTypes = map[string]string{
	"18d1:501b": "servo_v4",
	"18d1:520d": "servo_v4p1",
	"18d1:5014": "ccd_gsc",
	"18d1:504a": "ccd_gsc",
	"18d1:5066": "ccd_gsc",
	"18d1:501a": "servo_micro",
	"18d1:5041": "c2d2",
	"18d1:5020": "sweetberry",
}

// GetServoTopology retrieves the topology for all servos connected to the same hub
// as the servo with the given serial number.
func (r *BolsExecutor) GetServoTopology(ctx context.Context, servoSerial string) (*bols.GetServoTopologyResponse, error) {
	serialPaths, err := r.allSerialFilePaths(ctx, servoSerial)
	if err != nil {
		return nil, errors.Annotate(err, "get servo topology: all serial file paths failed for serial %q", servoSerial).Err()
	}
	if len(serialPaths) == 0 {
		return nil, errors.Reason("get servo topology: no devices found for serial %q", servoSerial).Err()
	}

	topology := &bols.GetServoTopologyResponse{}
	for _, p := range serialPaths {
		if p == "" {
			continue
		}
		// The path to the device is the directory containing the serial file.
		devicePath := filepath.Dir(p)
		item := r.readDeviceInfo(ctx, devicePath)
		if item.GetSerial() == servoSerial {
			topology.Root = item
		} else {
			topology.Children = append(topology.Children, item)
		}
	}
	return topology, nil
}

// getRootServoPath gets the path of the root servo on the servo host.
func (r *BolsExecutor) getRootServoPath(ctx context.Context, servoSerial string) (string, error) {
	out, err := r.Executor.RunCommand(ctx, time.Minute, "servodtool", "device", "-s", servoSerial, "usb-path")
	if err != nil {
		return "", errors.Annotate(err, "get root servo path: servo not detected").Err()
	}
	servoPath := string(out)
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get root servo path: servo not detected, servo path is empty").Err()
	}
	return servoPath, nil
}

// allSerialFilePaths returns all the paths of devices that have a serial number,
// located on the same hub as the primary servo.
func (r *BolsExecutor) allSerialFilePaths(ctx context.Context, servoSerial string) ([]string, error) {
	servoHub, err := r.findServoHub(ctx, servoSerial)
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	// Find all serial files of devices under the servo-hub.
	v, err := r.Executor.RunCommand(ctx, time.Minute, "find", servoHub+"/", "-name", "serial")
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	return strings.Split(string(v), "\n"), nil
}

// findServoHub finds the servo hub path. This is the directory that contains
// details within subdirectries about all available servo devices.
// The root servo is connected directly to the servo-hub.
// To find other servos connected to the hub we need find the path to the
// servo-hub. The servod-tool always return direct path to the servo,
// such as:
//
//	/sys/bus/usb/devices/1-3.2.1
//	base path:  /sys/bus/usb/devices/
//	root-servo:  1-3.2.1
//
// The alternative path to the same root servo is
// '/sys/bus/usb/devices/1-3.2/1-3.2.1/' where '1-3.2' is path to
// servo-hub. To extract path to servo-hub, remove last digit of the
// port where root servo connects to the servo-hub.
//
//	base path:  /sys/bus/usb/devices/
//	servo-hub:  1-3.2
//	root-servo: .1
//
// Later we will join only base path with servo-hub.
func (r *BolsExecutor) findServoHub(ctx context.Context, servoSerial string) (string, error) {
	rootServoPath, err := r.getRootServoPath(ctx, servoSerial)
	if err != nil {
		return "", errors.Annotate(err, "find servo hub").Err()
	}
	basePath, servoTail := filepath.Dir(rootServoPath), filepath.Base(rootServoPath)
	servoHubParts := strings.Split(servoTail, servoTailSplitter)
	if len(servoHubParts) <= 1 {
		// Handle the case where the splitter was not found
		return "", errors.Reason("invalid servoTail: %s, expected to contain %s", servoTail, servoTailSplitter).Err()
	}
	hubPath := filepath.Join(basePath, strings.Join(servoHubParts[:len(servoHubParts)-1], servoTailSplitter))
	return hubPath, nil
}

// readDeviceInfo retrieves the ServoTopologyItem for a given device path.
func (r *BolsExecutor) readDeviceInfo(ctx context.Context, devicePath string) *bols.ServoTopologyItem {
	var err error
	servo := &bols.ServoTopologyItem{
		SysfsPath: devicePath,
	}

	if servo.Serial, err = r.readServoFs(ctx, devicePath, serialNumberFileName); err != nil {
		r.logger.Printf("Read Device Serial Info error: %s", err)
	}
	vidpid, err := r.fsReadVidPid(ctx, devicePath)
	if err != nil {
		r.logger.Printf("Read Device VidPid Info error: %s", err)
	}
	if servo.Type, err = convertVidPidToServoType(vidpid); err != nil {
		r.logger.Printf("Read Device Type Info error: %s", err)
	}
	if servo.UsbHubPort, err = r.readServoFs(ctx, devicePath, servoHubFileName); err != nil {
		r.logger.Printf("Read Device UsbHubPort Info error: %s", err)
	}
	if servo.FwVersion, err = r.readServoFs(ctx, devicePath, configurationFileName); err != nil {
		r.logger.Printf("Read Device FwVersion Info error: %s", err)
	}
	if servo.SysfsProduct, err = r.readServoFs(ctx, devicePath, productFileName); err != nil {
		r.logger.Printf("Read Device SysfsProduct Info error: %s", err)
	}
	return servo
}

// readServoFs reads a specific file from a servo's sysfs path.
func (r *BolsExecutor) readServoFs(ctx context.Context, servoPath string, filename string) (string, error) {
	fullPath := filepath.Join(servoPath, filename)
	v, err := r.Executor.RunCommand(ctx, 20*time.Second, "cat", fullPath)
	if err != nil {
		return "", errors.Annotate(err, "read servo file %s", fullPath).Err()
	}
	return string(v), nil
}

// fsReadVidPid reads and combines the vendor and product ID files.
func (r *BolsExecutor) fsReadVidPid(ctx context.Context, servoPath string) (string, error) {
	vid, err := r.readServoFs(ctx, servoPath, vendorIdFileName)
	if err != nil {
		return "", errors.Annotate(err, "fs read vid pid: could not read %q from %q", vendorIdFileName, servoPath).Err()
	}
	pid, err := r.readServoFs(ctx, servoPath, productIdFileName)
	if err != nil {
		return "", errors.Annotate(err, "fs read vid pid: could not read %q from %q", productIdFileName, servoPath).Err()
	}
	return fmt.Sprintf("%s:%s", vid, pid), nil
}

// convertVidPidToServoType converts a VID:PID string to a servo type string.
func convertVidPidToServoType(vidPid string) (string, error) {
	if vidPid == "" {
		return "", errors.Reason("convert vid pid to servo type: vidPid is empty").Err()
	}
	deviceType, ok := vidPidServoTypes[vidPid]
	if !ok {
		return "", errors.Reason("convert vid pid to servo type: servo type for vidPid %q does not exist", vidPid).Err()
	}
	return deviceType, nil
}

// FindDolosUART finds the UART of the Dolos.
func (r *BolsExecutor) FindDolosUart(ctx context.Context, serialCable string) (string, error) {
	const dolosSubCmdFindUart = "find-uartname"
	args := []string{dolosSubCmdFindUart, "--serial", serialCable}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "find dolos uart: failed to run %s with args %v: %s", dolosCmd, args, string(out)).Err()
	}
	return string(out), nil
}

// GetDolosVersion retrieves the version of a Dolos device.
func (r *BolsExecutor) GetDolosVersion(ctx context.Context, uartname string, serial string) (string, error) {
	r.logger.Printf("Executing doloscmd version for uartname - %s", uartname)
	r.logger.Printf("Executing doloscmd version for serial - %s", serial)
	const dolosSubCmdVersion = "version"
	var args []string
	if uartname != "" {
		args = []string{dolosSubCmdVersion, "--uartname", uartname}
	} else {
		args = []string{dolosSubCmdVersion, "--serial", serial}
	}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "doloscmd version failed with output %q", string(out)).Err()
	}
	r.logger.Printf("doloscmd version output: %s", string(out))
	var decoded bols.GetDolosVersionResponse
	if err := protojson.Unmarshal(out, &decoded); err != nil {
		return "", errors.Annotate(err, "failed to unmarshal dolos version").Err()
	}
	return decoded.GetVersion(), nil
}

// UpdateServoFirmware updates the firmware of a servo device.
func (r *BolsExecutor) UpdateServoFirmware(ctx context.Context, req *bols.UpdateServoFirmwareRequest) error {
	r.logger.Println(ctx, "Receive UpdateServoFirmware Request")

	// 1. Get parameters from request.
	forceUpdate := req.GetForce()
	channel := normalizeFirmwareChannel(req.GetChannel())
	servoTargetTypes := make(map[string]struct{})
	for _, t := range req.GetTargets() {
		servoTargetTypes[t.GetServoType()] = struct{}{}
	}
	if len(servoTargetTypes) != 0 {
		r.logger.Println(ctx, "Servo update servo firmware: Only updating servo types: %q's firmware", servoTargetTypes)
	}

	// 2. Get devices to update.
	topoRes, err := r.GetServoTopology(ctx, req.GetStationId().GetServoSerial())
	if err != nil {
		return errors.Annotate(err, "update servo firmware: failed to get servo topology").Err()
	}

	var devicesToUpdate []*bols.ServoTopologyItem
	if root := topoRes.GetRoot(); root != nil && root.GetType() != "" {
		devicesToUpdate = append(devicesToUpdate, root)
	}
	devicesToUpdate = append(devicesToUpdate, topoRes.GetChildren()...)

	if len(servoTargetTypes) > 0 {
		var filteredDevices []*bols.ServoTopologyItem
		for _, d := range devicesToUpdate {
			if _, ok := servoTargetTypes[d.GetType()]; ok {
				filteredDevices = append(filteredDevices, d)
			}
		}
		devicesToUpdate = filteredDevices
	}

	if len(devicesToUpdate) == 0 {
		return errors.New("servo update servo firmware: the number of servo devices to update fw is 0")
	}

	// 3. Update devices.
	var failedDevices []*bols.ServoTopologyItem
	var failedMessages []string
	for _, device := range devicesToUpdate {
		r.logger.Println(ctx, "Updating device: %s", device.GetType())
		err := r.updateDevice(ctx, device, channel, forceUpdate)
		if err != nil {
			r.logger.Println(ctx, "Failed to update device %s: %v", device.GetType(), err)
			failedDevices = append(failedDevices, device)
			failedMessages = append(failedMessages, err.Error())
		}
	}

	// 4. Return response.
	if len(failedDevices) > 0 {
		var failedDeviceTypes []string
		for _, d := range failedDevices {
			failedDeviceTypes = append(failedDeviceTypes, d.GetType())
		}
		return errors.Reason("servo update servo firmware: failed to update devices: %s with errors: %s", strings.Join(failedDeviceTypes, ", "), strings.Join(failedMessages, ", ")).Err()
	}

	r.logger.Println(ctx, "Served UpdateServoFirmware Request Successfully")
	return nil
}

// updateDevice runs the firmware update for a single servo device.
func (r *BolsExecutor) updateDevice(ctx context.Context, device *bols.ServoTopologyItem, channel string, forceUpdate bool) error {
	err := r.runUpdater(ctx, device, channel, forceUpdate)
	if err == nil {
		r.logger.Println(ctx, "Successfully updated device %s", device.GetType())
		return nil
	}
	r.logger.Println(ctx, "Attempt to update device %s failed: %v", device.GetType(), err)
	return err
}

// runUpdater executes the servo_updater command.
func (r *BolsExecutor) runUpdater(ctx context.Context, device *bols.ServoTopologyItem, channel string, force bool) error {
	args := []string{
		"-b", device.GetType(),
		"-s", device.GetSerial(),
		"-c", channel,
		"--reboot",
	}
	if force {
		args = append(args, "--force")
	}
	r.logger.Println(ctx, "Executing: servo_updater %s", strings.Join(args, " "))
	// Using a 5 minute timeout for the updater, as seen in the satlab implementation.
	out, err := r.Executor.RunCommand(ctx, 5*time.Minute, "servo_updater", args...)
	if err != nil {
		return errors.Annotate(err, "servo_updater failed with output %q", string(out)).Err()
	}
	r.logger.Println(ctx, "servo_updater output: %s", string(out))
	return nil
}

// normalizeFirmwareChannel converts the FirmwareChannel enum to its string representation.
func normalizeFirmwareChannel(channel bols.UpdateServoFirmwareRequest_FirmwareChannel) string {
	switch channel {
	case bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_PREV:
		return "prev"
	case bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_DEV:
		return "dev"
	case bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_ALPHA:
		return "alpha"
	case bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_STABLE:
		return "stable"
	default:
		return "stable"
	}
}
