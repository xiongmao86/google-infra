// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package bols

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

// mockCommandExecutor is a mock implementation of the CommandExecutor interface for testing.
type mockCommandExecutor struct {
	t                *testing.T
	commandResponses map[string][]byte
	commandErrors    map[string]error
}

// newMockCommandExecutor creates a new mockCommandExecutor.
func newMockCommandExecutor(t *testing.T) *mockCommandExecutor {
	return &mockCommandExecutor{
		t:                t,
		commandResponses: make(map[string][]byte),
		commandErrors:    make(map[string]error),
	}
}

// RunCommand is the mock implementation of the RunCommand method.
func (m *mockCommandExecutor) RunCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error) {
	cmdString := command + " " + strings.Join(args, " ")
	if err, ok := m.commandErrors[cmdString]; ok {
		return nil, err
	}
	if resp, ok := m.commandResponses[cmdString]; ok {
		return resp, nil
	}
	m.t.Fatalf("unexpected command: %s", cmdString)
	return nil, fmt.Errorf("unexpected command: %s", cmdString)
}

// addResponse adds a canned response for a specific command.
func (m *mockCommandExecutor) addResponse(command string, args []string, response []byte) {
	cmdString := command + " " + strings.Join(args, " ")
	m.commandResponses[cmdString] = response
}

// addError adds a canned error for a specific command.
func (m *mockCommandExecutor) addError(command string, args []string, err error) {
	cmdString := command + " " + strings.Join(args, " ")
	m.commandErrors[cmdString] = err
}

func TestGetServoTopology_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	servoSerial := "SERVO1234"
	rootPath := "/sys/bus/usb/devices/1-3.2.1"
	childPath := "/sys/bus/usb/devices/1-3.2.2"
	hubPath := "/sys/bus/usb/devices/1-3.2"

	// Mock responses
	mockExec.addResponse("servodtool", []string{"device", "-s", servoSerial, "usb-path"}, []byte(rootPath))
	mockExec.addResponse("find", []string{hubPath + "/", "-name", "serial"}, []byte(fmt.Sprintf("%s/serial\n%s/serial", rootPath, childPath)))

	// Root device files
	mockExec.addResponse("cat", []string{rootPath + "/serial"}, []byte(servoSerial))
	mockExec.addResponse("cat", []string{rootPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{rootPath + "/idProduct"}, []byte("501b")) // servo_v4
	mockExec.addResponse("cat", []string{rootPath + "/devpath"}, []byte("3.2.1"))
	mockExec.addResponse("cat", []string{rootPath + "/configuration"}, []byte("Servo V4"))
	mockExec.addResponse("cat", []string{rootPath + "/product"}, []byte("Servo V4 Product"))

	// Child device files
	mockExec.addResponse("cat", []string{childPath + "/serial"}, []byte("CHILD5678"))
	mockExec.addResponse("cat", []string{childPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{childPath + "/idProduct"}, []byte("501a")) // servo_micro
	mockExec.addResponse("cat", []string{childPath + "/devpath"}, []byte("3.2.2"))
	mockExec.addResponse("cat", []string{childPath + "/configuration"}, []byte("Servo Micro"))
	mockExec.addResponse("cat", []string{childPath + "/product"}, []byte("Servo Micro Product"))

	expected := &bols.GetServoTopologyResponse{
		Root: &bols.ServoTopologyItem{
			SysfsPath:    rootPath,
			Serial:       servoSerial,
			Type:         "servo_v4",
			UsbHubPort:   "3.2.1",
			FwVersion:    "Servo V4",
			SysfsProduct: "Servo V4 Product",
		},
		Children: []*bols.ServoTopologyItem{
			{
				SysfsPath:    childPath,
				Serial:       "CHILD5678",
				Type:         "servo_micro",
				UsbHubPort:   "3.2.2",
				FwVersion:    "Servo Micro",
				SysfsProduct: "Servo Micro Product",
			},
		},
	}

	actual, err := executor.GetServoTopology(ctx, servoSerial)
	if err != nil {
		t.Fatalf("GetServoTopology failed: %v", err)
	}

	if diff := cmp.Diff(expected, actual, protocmp.Transform()); diff != "" {
		t.Errorf("GetServoTopology mismatch (-want +got):\n%s", diff)
	}
}

func TestGetServoTopology_ServodtoolError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	servoSerial := "SERVO1234"
	expectedErr := errors.New("servodtool failed")
	mockExec.addError("servodtool", []string{"device", "-s", servoSerial, "usb-path"}, expectedErr)

	_, err := executor.GetServoTopology(ctx, servoSerial)
	if err == nil {
		t.Fatal("Expected an error, but got nil")
	}
	if !strings.Contains(err.Error(), "get root servo path") {
		t.Errorf("Expected error to contain 'get root servo path', but got: %v", err)
	}
}

func TestUpdateServoFirmware_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	servoSerial := "SERVO1234"
	rootPath := "/sys/bus/usb/devices/1-3.2.1"
	hubPath := "/sys/bus/usb/devices/1-3.2"

	// Mock topology responses
	mockExec.addResponse("servodtool", []string{"device", "-s", servoSerial, "usb-path"}, []byte(rootPath))
	mockExec.addResponse("find", []string{hubPath + "/", "-name", "serial"}, []byte(fmt.Sprintf("%s/serial", rootPath)))
	mockExec.addResponse("cat", []string{rootPath + "/serial"}, []byte(servoSerial))
	mockExec.addResponse("cat", []string{rootPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{rootPath + "/idProduct"}, []byte("501b")) // servo_v4
	mockExec.addResponse("cat", []string{rootPath + "/devpath"}, []byte("3.2.1"))
	mockExec.addResponse("cat", []string{rootPath + "/configuration"}, []byte("Servo V4"))
	mockExec.addResponse("cat", []string{rootPath + "/product"}, []byte("Servo V4 Product"))

	// Mock updater response
	updaterArgs := []string{"-b", "servo_v4", "-s", servoSerial, "-c", "stable", "--reboot"}
	mockExec.addResponse("servo_updater", updaterArgs, []byte("Update successful"))

	req := &bols.UpdateServoFirmwareRequest{
		StationId: &bols.StationIdentifier{ServoSerial: servoSerial},
		Channel:   bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_STABLE,
		Force:     false,
	}

	err := executor.UpdateServoFirmware(ctx, req)
	if err != nil {
		t.Fatalf("UpdateServoFirmware failed: %v", err)
	}
}

func TestUpdateServoFirmware_Filtered(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	servoSerial := "SERVO1234"
	rootPath := "/sys/bus/usb/devices/1-3.2.1"
	childPath := "/sys/bus/usb/devices/1-3.2.2"
	hubPath := "/sys/bus/usb/devices/1-3.2"

	// Mock topology responses
	mockExec.addResponse("servodtool", []string{"device", "-s", servoSerial, "usb-path"}, []byte(rootPath))
	mockExec.addResponse("find", []string{hubPath + "/", "-name", "serial"}, []byte(fmt.Sprintf("%s/serial\n%s/serial", rootPath, childPath)))
	// Root device
	mockExec.addResponse("cat", []string{rootPath + "/serial"}, []byte(servoSerial))
	mockExec.addResponse("cat", []string{rootPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{rootPath + "/idProduct"}, []byte("501b")) // servo_v4
	mockExec.addResponse("cat", []string{rootPath + "/devpath"}, []byte("3.2.1"))
	mockExec.addResponse("cat", []string{rootPath + "/configuration"}, []byte("Servo V4"))
	mockExec.addResponse("cat", []string{rootPath + "/product"}, []byte("Servo V4 Product"))
	// Child device (will be filtered out)
	mockExec.addResponse("cat", []string{childPath + "/serial"}, []byte("CHILD5678"))
	mockExec.addResponse("cat", []string{childPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{childPath + "/idProduct"}, []byte("501a")) // servo_micro
	mockExec.addResponse("cat", []string{childPath + "/devpath"}, []byte("3.2.2"))
	mockExec.addResponse("cat", []string{childPath + "/configuration"}, []byte("Servo Micro"))
	mockExec.addResponse("cat", []string{childPath + "/product"}, []byte("Servo Micro Product"))

	// Mock updater response for the servo_v4 only
	updaterArgs := []string{"-b", "servo_v4", "-s", servoSerial, "-c", "stable", "--reboot", "--force"}
	mockExec.addResponse("servo_updater", updaterArgs, []byte("Update successful"))

	req := &bols.UpdateServoFirmwareRequest{
		StationId: &bols.StationIdentifier{ServoSerial: servoSerial},
		Channel:   bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_STABLE,
		Force:     true,
		Targets: []*bols.UpdateServoFirmwareRequest_Target{
			{ServoType: "servo_v4"},
		},
	}

	err := executor.UpdateServoFirmware(ctx, req)
	if err != nil {
		t.Fatalf("UpdateServoFirmware failed: %v", err)
	}
}

func TestUpdateServoFirmware_UpdaterError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	servoSerial := "SERVO1234"
	rootPath := "/sys/bus/usb/devices/1-3.2.1"
	hubPath := "/sys/bus/usb/devices/1-3.2"

	// Mock topology responses
	mockExec.addResponse("servodtool", []string{"device", "-s", servoSerial, "usb-path"}, []byte(rootPath))
	mockExec.addResponse("find", []string{hubPath + "/", "-name", "serial"}, []byte(fmt.Sprintf("%s/serial", rootPath)))
	mockExec.addResponse("cat", []string{rootPath + "/serial"}, []byte(servoSerial))
	mockExec.addResponse("cat", []string{rootPath + "/idVendor"}, []byte("18d1"))
	mockExec.addResponse("cat", []string{rootPath + "/idProduct"}, []byte("501b")) // servo_v4
	mockExec.addResponse("cat", []string{rootPath + "/devpath"}, []byte("3.2.1"))
	mockExec.addResponse("cat", []string{rootPath + "/configuration"}, []byte("Servo V4"))
	mockExec.addResponse("cat", []string{rootPath + "/product"}, []byte("Servo V4 Product"))

	// Mock updater error
	updaterArgs := []string{"-b", "servo_v4", "-s", servoSerial, "-c", "stable", "--reboot"}
	mockExec.addError("servo_updater", updaterArgs, errors.New("updater failed"))

	req := &bols.UpdateServoFirmwareRequest{
		StationId: &bols.StationIdentifier{ServoSerial: servoSerial},
		Channel:   bols.UpdateServoFirmwareRequest_FIRMWARE_CHANNEL_STABLE,
	}

	err := executor.UpdateServoFirmware(ctx, req)
	if err == nil {
		t.Fatal("Expected an error, but got nil")
	}
	if !strings.Contains(err.Error(), "failed to update devices") {
		t.Errorf("Expected error to contain 'failed to update devices', but got: %v", err)
	}
}

func TestGetDolosStatus(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name          string
		uartname      string
		serial        string
		mockResponse  []byte
		mockError     error
		expectedResp  *bols.GetDolosStatusResponse
		expectErr     bool
		expectedErr   string
		dolosCmdArgs  []string
		unmarshalable bool
	}{
		{
			name:         "Success with uartname",
			uartname:     "UART_01234",
			mockResponse: []byte(`{"status": "DOLOS_OK"}`),
			expectedResp: &bols.GetDolosStatusResponse{Status: bols.DolosStatus_DOLOS_OK},
			dolosCmdArgs: []string{"get-status", "--uartname", "UART_01234"},
		},
		{
			name:         "Success with serial",
			serial:       "SERIAL123",
			mockResponse: []byte(`{"status": "DOLOS_NO_POWER_SUPPLIED"}`),
			expectedResp: &bols.GetDolosStatusResponse{Status: bols.DolosStatus_DOLOS_NO_POWER_SUPPLIED},
			dolosCmdArgs: []string{"get-status", "--serial", "SERIAL123"},
		},
		{
			name:         "Command execution error",
			uartname:     "UART_01234",
			mockError:    errors.New("command failed"),
			expectErr:    true,
			expectedErr:  "doloscmd get-status failed",
			dolosCmdArgs: []string{"get-status", "--uartname", "UART_01234"},
		},
		{
			name:          "Unmarshal error",
			uartname:      "UART_01234",
			mockResponse:  []byte(`{"status": "INVALID_STATUS"}`),
			expectErr:     true,
			expectedErr:   "failed to unmarshal dolos status",
			dolosCmdArgs:  []string{"get-status", "--uartname", "UART_01234"},
			unmarshalable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockExec := newMockCommandExecutor(t)
			logger := log.New(ioutil.Discard, "", 0)
			executor := NewBolsExecutor(mockExec, logger)

			if tt.mockError != nil {
				mockExec.addError("/usr/bin/doloscmd", tt.dolosCmdArgs, tt.mockError)
			} else {
				mockExec.addResponse("/usr/bin/doloscmd", tt.dolosCmdArgs, tt.mockResponse)
			}

			resp, err := executor.GetDolosStatus(ctx, tt.uartname, tt.serial)

			if tt.expectErr {
				if err == nil {
					t.Fatalf("Expected an error, but got nil")
				}
				if !strings.Contains(err.Error(), tt.expectedErr) {
					t.Errorf("Expected error to contain %q, but got %q", tt.expectedErr, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error, but got %v", err)
				}
				if diff := cmp.Diff(tt.expectedResp, resp, protocmp.Transform()); diff != "" {
					t.Errorf("GetDolosStatus mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
