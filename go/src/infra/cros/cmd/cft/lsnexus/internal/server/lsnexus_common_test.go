// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"log"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func TestParseAndInitService(t *testing.T) {
	t.Parallel()

	dut := &labapi.Dut{
		Pools: []string{"pool1", "pool2"},
		DutType: &labapi.Dut_Chromeos{
			Chromeos: &labapi.Dut_ChromeOS{
				DutModel: &labapi.DutModel{
					BuildTarget: "dut-board",
					ModelName:   "dut-model",
				},
				Servo: &labapi.Servo{
					Serial:        "dut-servo-serial",
					ContainerName: "dut-servo-container",
					ServodAddress: &labapi.IpEndpoint{
						Port: 9999,
					},
				},
			},
		},
	}

	testCases := []struct {
		name     string
		req      map[string]*anypb.Any
		expected *LsNexus
	}{
		{
			name: "empty request",
			req:  map[string]*anypb.Any{},
			expected: &LsNexus{
				board:           "dut-board",
				model:           "dut-model",
				pools:           []string{"pool1", "pool2"},
				servodSerial:    "dut-servo-serial",
				servodContainer: "dut-servo-container",
				servodPort:      9999,
			},
		},
		{
			name: "partial request",
			req: map[string]*anypb.Any{
				"board": mustAny(structpb.NewStringValue("req-board")),
				"pools": mustAny(structpb.NewListValue(&structpb.ListValue{Values: []*structpb.Value{structpb.NewStringValue("req-pool")}})),
			},
			expected: &LsNexus{
				board:           "req-board",
				model:           "dut-model",
				pools:           []string{"req-pool"},
				servodSerial:    "dut-servo-serial",
				servodContainer: "dut-servo-container",
				servodPort:      9999,
			},
		},
		{
			name: "full request",
			req: map[string]*anypb.Any{
				"board":            mustAny(structpb.NewStringValue("req-board")),
				"model":            mustAny(structpb.NewStringValue("req-model")),
				"pools":            mustAny(structpb.NewListValue(&structpb.ListValue{Values: []*structpb.Value{structpb.NewStringValue("req-pool")}})),
				"servod_serial":    mustAny(structpb.NewStringValue("req-servo-serial")),
				"servod_container": mustAny(structpb.NewStringValue("req-servo-container")),
				"servod_port":      mustAny(structpb.NewNumberValue(1234)),
			},
			expected: &LsNexus{
				board:           "req-board",
				model:           "req-model",
				pools:           []string{"req-pool"},
				servodSerial:    "req-servo-serial",
				servodContainer: "req-servo-container",
				servodPort:      1234,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := &LsNexus{
				logger: log.New(os.Stdout, "", 0),
			}
			service.parseAndInitService(tc.req, dut)
			if diff := cmp.Diff(tc.expected, service, cmpopts.IgnoreUnexported(LsNexus{})); diff != "" {
				t.Errorf("parseAndInitService mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// mustAny is a helper function to wrap anypb.New() and panic on error.
func mustAny(v *structpb.Value) *anypb.Any {
	a, err := anypb.New(v)
	if err != nil {
		panic(err)
	}
	return a
}

func TestPrintServiceInfo(t *testing.T) {
	t.Parallel()
	service := &LsNexus{
		logger: log.New(os.Stdout, "", 0),
		board:  "test-board",
	}
	// Just a smoke test to ensure it doesn't crash.
	service.printServiceInfo()
}
