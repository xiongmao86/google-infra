// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bols

import (
	"context"
	"io/ioutil"
	"log"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

func TestFindDolosUART_SuccessSerialCable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	expectedUART := "/dev/ttyUSB0"
	mockExec.addResponse("/usr/bin/doloscmd", []string{"find-uartname", "--serial", "DOLOS456"}, []byte(expectedUART))

	uart, err := executor.FindDolosUart(ctx, "DOLOS456")
	if err != nil {
		t.Fatalf("FindDolosUART failed: %v", err)
	}

	if uart != expectedUART {
		t.Errorf("Expected UART %q, but got %q", expectedUART, uart)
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

func TestGetDolosVersion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	serial := "DOLOS1234"
	expectedVersion := "1.0.0"
	mockResponse := []byte(`{"version": "1.0.0"}`)
	mockExec.addResponse("/usr/bin/doloscmd", []string{"version", "--serial", serial}, mockResponse)

	version, err := executor.GetDolosVersion(ctx, "", serial)
	if err != nil {
		t.Fatalf("GetDolosVersion failed: %v", err)
	}

	if version != expectedVersion {
		t.Errorf("Expected version %q, but got %q", expectedVersion, version)
	}
}

func TestUpdateDolosVersion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mockExec := newMockCommandExecutor(t)
	logger := log.New(ioutil.Discard, "", 0)
	executor := NewBolsExecutor(mockExec, logger)

	uartname := "UART_01234"
	fwVersion := "1.2.3"
	expectedVersion := "1.2.3"
	mockResponse := []byte(`{"version": "1.2.3"}`)
	mockExec.addResponse("/usr/bin/doloscmd", []string{"update-firmware", "--uartname", uartname, "--firmware_version", fwVersion}, mockResponse)

	version, err := executor.UpdateDolosVersion(ctx, uartname, "", fwVersion)
	if err != nil {
		t.Fatalf("UpdateDolosVersion failed: %v", err)
	}

	if version != expectedVersion {
		t.Errorf("Expected version %q, but got %q", expectedVersion, version)
	}
}
