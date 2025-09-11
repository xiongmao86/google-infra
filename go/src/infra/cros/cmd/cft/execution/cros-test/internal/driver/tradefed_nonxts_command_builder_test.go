// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"bytes"
	"log"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// containsAll checks if the got slice contains all elements in the want slice, in any order.
func containsAll(got []string, want []string) bool {
	gotMap := make(map[string]bool)
	for _, s := range got {
		gotMap[s] = true
	}

	for _, s := range want {
		if !gotMap[s] {
			return false
		}
	}
	return true
}

// containsSubsequence checks if the got slice contains all elements in the want slice, in that specific order.
func containsSubsequence(got []string, want []string) bool {
	wantIdx := 0
	for _, s := range got {
		if wantIdx < len(want) && s == want[wantIdx] {
			wantIdx++
		}
	}
	return wantIdx == len(want)
}

func TestBuildNonXtsTestCommand(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", log.LstdFlags)

	tests := []struct {
		name            string
		tests           []*api.TestCaseMetadata
		metadata        *api.ExecutionMetadata
		serials         []string
		servo           *labapi.Servo
		lsnexus         *labapi.IpEndpoint
		wantContains    []string   // Checks for presence, order doesn't matter
		wantSubsequence [][]string // Checks for ordered subsequences
	}{
		{
			name:     "Basic non-xts test",
			tests:    []*api.TestCaseMetadata{{TestCase: &api.TestCase{Id: &api.TestCase_Id{Value: "test1"}}}},
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"serial1"},
			wantContains: []string{
				nonXtsTestRunner,
				"--test-tag", "cros-nonxts-test",
				"--include-filter", "test1",
				"-s", "serial1",
			},
		},
		{
			name:  "With Build Info",
			tests: []*api.TestCaseMetadata{{TestCase: &api.TestCase{Id: &api.TestCase_Id{Value: "test2"}}}},
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{Flag: "branch", Value: "main"},
					{Flag: "build_flavor", Value: "target"},
					{Flag: "build_id", Value: "12345"},
				},
			},
			serials: []string{"serial2"},
			wantSubsequence: [][]string{
				{"--branch", "main"}, {"--build-flavor", "target"}, {"--build-id", "12345"},
				{"--include-filter", "test2"},
				{"-s", "serial2"},
			},
		},
		{
			name:     "With Servo",
			tests:    []*api.TestCaseMetadata{{TestCase: &api.TestCase{Id: &api.TestCase_Id{Value: "test3"}}}},
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"serial3"},
			servo: &labapi.Servo{
				ServodAddress: &labapi.IpEndpoint{Address: "servo-host", Port: 9999},
				State:         labapi.PeripheralState_WORKING,
			},
			lsnexus: &labapi.IpEndpoint{Address: "lsnexus-host", Port: 8888},
			wantSubsequence: [][]string{
				{"--include-filter", "test3"},
				{"-s", "serial3"},
				{"--invocation-data", "lsnexus_primary.host=lsnexus-host"},
				{"--invocation-data", "lsnexus_primary.port=8888"},
				{"--invocation-data", "servo.host=servo-host"},
				{"--invocation-data", "servo.port=9999"},
			},
		},
		{
			name:     "Multiple Tests",
			tests:    []*api.TestCaseMetadata{{TestCase: &api.TestCase{Id: &api.TestCase_Id{Value: "testA"}}}, {TestCase: &api.TestCase{Id: &api.TestCase_Id{Value: "testB"}}}},
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"serial4"},
			wantSubsequence: [][]string{
				{"--include-filter", "testA"},
				{"--include-filter", "testB"},
				{"-s", "serial4"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildNonXtsTestCommand(logger, "nonxts", tt.tests, tt.serials, tt.metadata, "board", nil, "model", tt.servo, tt.lsnexus)

			if tt.wantContains != nil {
				if !containsAll(got, tt.wantContains) {
					t.Errorf("BuildNonXtsTestCommand() got = %v, want to contain %v", got, tt.wantContains)
				}
			}

			if tt.wantSubsequence != nil {
				for _, sub := range tt.wantSubsequence {
					if !containsSubsequence(got, sub) {
						t.Errorf("BuildNonXtsTestCommand() got = %v, want to contain subsequence %v", got, sub)
					}
				}
			}
		})
	}
}
