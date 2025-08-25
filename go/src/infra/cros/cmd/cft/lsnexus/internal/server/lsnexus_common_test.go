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
	"google.golang.org/protobuf/proto"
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

func TestExtractors(t *testing.T) {
	t.Parallel()

	dut := &labapi.Dut{
		Id: &labapi.Dut_Id{
			Value: "test-dut",
		},
	}
	dutAny, err := anypb.New(dut)
	if err != nil {
		t.Fatalf("failed to create anypb.Any for DUT: %v", err)
	}

	req := map[string]*anypb.Any{
		"string_key": mustAny(structpb.NewStringValue("string_value")),
		"int_key":    mustAny(structpb.NewNumberValue(123)),
		"list_key":   mustAny(structpb.NewListValue(&structpb.ListValue{Values: []*structpb.Value{structpb.NewStringValue("a"), structpb.NewStringValue("b")}})),
		"dut_key":    dutAny,
	}

	t.Run("extractStringTo", func(t *testing.T) {
		var s string
		if err := extractStringTo(req, "string_key", &s); err != nil {
			t.Errorf("extractStringTo failed: %v", err)
		}
		if s != "string_value" {
			t.Errorf("extractStringTo got %q, want %q", s, "string_value")
		}

		// Test key not found
		s = "default"
		if err := extractStringTo(req, "nonexistent_key", &s); err != nil {
			t.Errorf("extractStringTo failed for nonexistent key: %v", err)
		}
		if s != "default" {
			t.Errorf("extractStringTo modified value for nonexistent key")
		}
	})

	t.Run("extractIntTo", func(t *testing.T) {
		var i int32
		if err := extractIntTo(req, "int_key", &i); err != nil {
			t.Errorf("extractIntTo failed: %v", err)
		}
		if i != 123 {
			t.Errorf("extractIntTo got %d, want %d", i, 123)
		}

		// Test key not found
		i = 42
		if err := extractIntTo(req, "nonexistent_key", &i); err != nil {
			t.Errorf("extractIntTo failed for nonexistent key: %v", err)
		}
		if i != 42 {
			t.Errorf("extractIntTo modified value for nonexistent key")
		}
	})

	t.Run("extractList", func(t *testing.T) {
		list, err := extractList(req, "list_key")
		if err != nil {
			t.Errorf("extractList failed: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("extractList got %d items, want %d", len(list), 2)
		}
		if list[0].GetStringValue() != "a" || list[1].GetStringValue() != "b" {
			t.Errorf("extractList got %v, want [a, b]", list)
		}

		// Test key not found
		list, err = extractList(req, "nonexistent_key")
		if err != nil {
			t.Errorf("extractList failed for nonexistent key: %v", err)
		}
		if list != nil {
			t.Errorf("extractList returned non-nil for nonexistent key")
		}
	})

	t.Run("extractDUTTo", func(t *testing.T) {
		var extractedDut labapi.Dut
		if err := extractDUTTo(req, "dut_key", &extractedDut); err != nil {
			t.Errorf("extractDUTTo failed: %v", err)
		}
		if !proto.Equal(dut, &extractedDut) {
			t.Errorf("extractDUTTo mismatch: got %v, want %v", &extractedDut, dut)
		}

		// Test key not found
		dutID := &labapi.Dut_Id{
			Value: "default",
		}
		extractedDut = labapi.Dut{
			Id: dutID,
		}
		if err := extractDUTTo(req, "nonexistent_key", &extractedDut); err != nil {
			t.Errorf("extractDUTTo failed for nonexistent key: %v", err)
		}
		defaultDut := &labapi.Dut{
			Id: dutID,
		}
		if !proto.Equal(defaultDut, &extractedDut) {
			t.Errorf("extractDUTTo modified value for nonexistent key")
		}
	})
}
