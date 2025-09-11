// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"bytes"
	"log"
	"reflect"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func TestBuildCustomTestCommand(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", log.LstdFlags)

	tests := []struct {
		name     string
		metadata *api.ExecutionMetadata
		args     map[string][]string
		serials  []string
		servo    *labapi.Servo
		lsnexus  *labapi.IpEndpoint
		want     []string
	}{
		{
			name:     "Missing command metadata",
			metadata: &api.ExecutionMetadata{},
			args:     map[string][]string{},
			serials:  []string{"serial1"},
			want:     []string{},
		},
		{
			name: "Valid command metadata",
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{
						Flag:  "command",
						Value: "run custom-command",
					},
				},
			},
			args:    map[string][]string{},
			serials: []string{"serial1"},
			want:    []string{"run custom-command", "-s", "serial1"},
		},
		{
			name: "With command-params",
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{
						Flag:  "command",
						Value: "run custom-command",
					},
				},
			},
			args: map[string][]string{
				"command-params": {"--param1=val1", "--param2=val2,--param3=val3"},
			},
			serials: []string{"serial1"},
			want:    []string{"run custom-command", "--param1=val1", "--param2=val2", "--param3=val3", "-s", "serial1"},
		},
		{
			name: "With servo and lsnexus",
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{
						Flag:  "command",
						Value: "run custom-command",
					},
				},
			},
			args:    map[string][]string{},
			serials: []string{"serial1"},
			servo: &labapi.Servo{
				ServodAddress: &labapi.IpEndpoint{Address: "servo-host", Port: 9999},
				State:         labapi.PeripheralState_WORKING,
			},
			lsnexus: &labapi.IpEndpoint{Address: "lsnexus-host", Port: 8888},
			want: []string{
				"run custom-command",
				"-s", "serial1",
				"--invocation-data", "lsnexus_primary.host=lsnexus-host",
				"--invocation-data", "lsnexus_primary.port=8888",
				"--invocation-data", "servo.host=servo-host",
				"--invocation-data", "servo.port=9999",
			},
		},
		{
			name: "With broken servo",
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{
						Flag:  "command",
						Value: "run custom-command",
					},
				},
			},
			args:    map[string][]string{},
			serials: []string{"serial1"},
			servo: &labapi.Servo{
				ServodAddress: &labapi.IpEndpoint{Address: "servo-host", Port: 9999},
				State:         labapi.PeripheralState_BROKEN,
			},
			lsnexus: &labapi.IpEndpoint{Address: "lsnexus-host", Port: 8888},
			want: []string{
				"run custom-command",
				"-s", "serial1",
				"--invocation-data", "servo.host=servo-host",
				"--invocation-data", "servo.port=9999",
			},
		},
		{
			name: "Multiple serials",
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{
						Flag:  "command",
						Value: "run multi-device-command",
					},
				},
			},
			args:    map[string][]string{},
			serials: []string{"serial1", "serial2"},
			want:    []string{"run multi-device-command", "-s", "serial1", "-s", "serial2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildCustomTestCommand(logger, "custom", nil, tt.serials, tt.metadata, "board", tt.args, "model", tt.servo, tt.lsnexus)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BuildCustomTestCommand() got = %v, want %v", got, tt.want)
			}
		})
	}
}
