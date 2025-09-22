// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package dut_services

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.chromium.org/infra/cros/satlab/common/enumeration"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/constants"
)

// See b/394325271 for more information. We need a longer timeout in CQ than we do locally, in general.
// A CQ bot is very heavily loaded.
//
// pre-2025-09-17    5 seconds (20 seconds in one location)
//
//	2025-09-17   60 seconds
const testTimeout = 60 * time.Second

func Test_GetGSCSerialAndServoUSBCountSuccess(t *testing.T) {
	sshResponse := "{\n  \"gsc_serial\": \"0880402c-4c1b4b03\",\n  \"servo_usb_count\": 1\n}\n"
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, sshResponse, nil)
	defer fakeExecutor.Close()

	res, err := getGSCSerialAndServoUSBCount(ctx, &fakeExecutor)
	if err != nil {
		t.Errorf("Expected should succes, but got an error: %v\n", err)
	}
	expectedGsc := "0880402c-4c1b4b03"
	expectedServoCnt := 1
	if res.GSCSerial != expectedGsc {
		t.Errorf("expected: %v, got: %v\n", expectedGsc, res.GSCSerial)
	}
	if res.ServoUSBCount != expectedServoCnt {
		t.Errorf("expected: %v, got: %v\n", expectedServoCnt, res.ServoUSBCount)
	}
}

func Test_GetGSCSerialAndServoUSBCountCmdError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, "", errors.New("command run error"))
	defer fakeExecutor.Close()

	res, err := getGSCSerialAndServoUSBCount(ctx, &fakeExecutor)
	if err == nil {
		t.Errorf("Expected an error, but got nil")
	}
	if res != nil {
		t.Errorf("expected: nil, got: %#v\n", res)
	}
}

func Test_GetServoSerialErrorOnGscSerialAndServoCtn(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, "", errors.New("command run error"))
	defer fakeExecutor.Close()

	isServoConnected, res, err := GetServoSerial(ctx, &fakeExecutor, []enumeration.USBDevice{})

	if err == nil {
		t.Errorf("Expected an error, but got nil")
	}
	if isServoConnected {
		t.Errorf("Expected Servo Connection false, but got true")
	}
	if res != "" {
		t.Errorf("expected: ServoSerial empty, got: %#v\n", res)
	}
}

func Test_GetServoSerialGscSerialNotFound(t *testing.T) {
	sshResponse := "{\n  \"gsc_serial\": \"\",\n  \"servo_usb_count\": 1\n}\n"
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, sshResponse, nil)
	defer fakeExecutor.Close()

	isServoConnected, res, err := GetServoSerial(ctx, &fakeExecutor, []enumeration.USBDevice{})

	if err != nil {
		t.Errorf("Expected should success, but got an error: %v\n", err)
	}
	if isServoConnected {
		t.Errorf("Expected Servo Connection false, but got true")
	}
	if res != "" {
		t.Errorf("expected: ServoSerial empty, got: %#v\n", res)
	}
}

func Test_GetServoSerialNoServoConnected(t *testing.T) {
	sshResponse := "{\n  \"gsc_serial\": \"dut-serial-1234\",\n  \"servo_usb_count\": 0\n}\n"
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	usbdevices := []enumeration.USBDevice{
		{
			Serial:     "dut-serial-1234",
			DevicePath: "/sys/bus/usb/devices/1-2.3.4/",
			HubPath:    "/sys/bus/usb/devices/1-2.3",
			DeviceType: "cr50",
		},
	}

	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, sshResponse, nil)
	defer fakeExecutor.Close()

	isServoConnected, res, err := GetServoSerial(ctx, &fakeExecutor, usbdevices)
	expectedServo := ""
	if err != nil {
		t.Errorf("Expected should success, but got an error: %v\n", err)
	}
	if isServoConnected {
		t.Errorf("Expected Servo Connection false, but got true")
	}
	if res != expectedServo {
		t.Errorf("expected: ServoSerial %s, got: %s\n", expectedServo, res)
	}
}

func Test_GetServoSerialServoConnectedButNotDetected(t *testing.T) {
	sshResponse := "{\n  \"gsc_serial\": \"dut-serial-1234\",\n  \"servo_usb_count\": 1\n}\n"
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	usbdevices := []enumeration.USBDevice{
		{
			Serial:     "dut-serial-1234",
			DevicePath: "/sys/bus/usb/devices/1-2.3.4/",
			HubPath:    "/sys/bus/usb/devices/1-2.3",
			DeviceType: "cr50",
		},
		{
			Serial:     "servo-serial-1234",
			DevicePath: "/sys/bus/usb/devices/1-3.3.3/",
			HubPath:    "/sys/bus/usb/devices/1-3.3",
			DeviceType: "servo4",
		},
	}
	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, sshResponse, nil)
	defer fakeExecutor.Close()

	isServoConnected, res, err := GetServoSerial(ctx, &fakeExecutor, usbdevices)
	expectedServo := ""
	if err != nil {
		t.Errorf("Expected should success, but got an error: %v\n", err)
	}
	if !isServoConnected {
		t.Errorf("Expected Servo Connection true, but got false")
	}
	if res != expectedServo {
		t.Errorf("expected: ServoSerial %s, got: %s\n", expectedServo, res)
	}
}

func Test_GetServoSerialServoConnectedAndDetected(t *testing.T) {
	sshResponse := "{\n  \"gsc_serial\": \"dut-serial-1234\",\n  \"servo_usb_count\": 1\n}\n"
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	usbdevices := []enumeration.USBDevice{
		{
			Serial:     "dut-serial-1234",
			DevicePath: "/sys/bus/usb/devices/1-2.3.4/",
			HubPath:    "/sys/bus/usb/devices/1-2.3",
			DeviceType: "cr50",
		},
		{
			Serial:     "servo-serial-1234",
			DevicePath: "/sys/bus/usb/devices/1-2.3.3/",
			HubPath:    "/sys/bus/usb/devices/1-2.3",
			DeviceType: "servo4",
		},
	}
	fakeExecutor := executor.CreateFakeExecutor()
	fakeExecutor.SetResponse(constants.GetGSCSerialAndServoUSB, sshResponse, nil)
	defer fakeExecutor.Close()

	isServoConnected, res, err := GetServoSerial(ctx, &fakeExecutor, usbdevices)

	expectedServo := "servo-serial-1234"
	if err != nil {
		t.Errorf("Expected should success, but got an error: %v\n", err)
	}
	if !isServoConnected {
		t.Errorf("Expected Servo Connection true, but got false")
	}
	if res != expectedServo {
		t.Errorf("expected: ServoSerial %s, got: %s\n", expectedServo, res)
	}
}
