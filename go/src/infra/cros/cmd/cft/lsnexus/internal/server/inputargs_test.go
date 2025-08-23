// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestParseInputArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		args           []string
		expected       *inputArgs
		expectParseErr bool
	}{
		{
			name: "no args",
			args: []string{"cmd", "server"},
			expected: &inputArgs{
				port:   0,
				logDir: "/tmp/logs",
			},
		},
		{
			name: "port and logs",
			args: []string{"cmd", "server", "--port=12345", "--logs=/custom/logs"},
			expected: &inputArgs{
				port:   12345,
				logDir: "/custom/logs",
			},
		},
		{
			name: "labservice and dut",
			args: []string{"cmd", "server", "--labservice=addr", "--dut=dut-name"},
			expected: &inputArgs{
				port:           0,
				logDir:         "/tmp/logs",
				labserviceAddr: "addr",
				dutName:        "dut-name",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Backup and restore os.Args
			oldArgs := os.Args
			defer func() { os.Args = oldArgs }()

			os.Args = tc.args
			actual := parseInputArgs("test", "/tmp/logs")

			if diff := cmp.Diff(tc.expected, actual, cmpopts.IgnoreUnexported(inputArgs{})); diff != "" {
				t.Errorf("parseInputArgs mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateInputArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		args      *inputArgs
		expectErr bool
	}{
		{
			name:      "valid: no labservice or dut",
			args:      &inputArgs{},
			expectErr: false,
		},
		{
			name:      "valid: both labservice and dut",
			args:      &inputArgs{labserviceAddr: "addr", dutName: "dut"},
			expectErr: false,
		},
		{
			name:      "invalid: only labservice",
			args:      &inputArgs{labserviceAddr: "addr"},
			expectErr: true,
		},
		{
			name:      "invalid: only dut",
			args:      &inputArgs{dutName: "dut"},
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.args.validate()
			if (err != nil) != tc.expectErr {
				t.Errorf("validate() error = %v, expectErr %v", err, tc.expectErr)
			}
		})
	}
}

func TestUseSelfInitialization(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		args     *inputArgs
		expected bool
	}{
		{
			name:     "no labservice or dut",
			args:     &inputArgs{},
			expected: false,
		},
		{
			name:     "both labservice and dut",
			args:     &inputArgs{labserviceAddr: "addr", dutName: "dut"},
			expected: true,
		},
		{
			name:     "only labservice",
			args:     &inputArgs{labserviceAddr: "addr"},
			expected: false,
		},
		{
			name:     "only dut",
			args:     &inputArgs{dutName: "dut"},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.args.useSelfInitializetion()
			if actual != tc.expected {
				t.Errorf("useSelfInitializetion() = %v, want %v", actual, tc.expected)
			}
		})
	}
}
