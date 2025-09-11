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

func fakeTests() []*api.TestCaseMetadata {
	return []*api.TestCaseMetadata{
		{
			TestCase: &api.TestCase{
				Id:   &api.TestCase_Id{Value: "tradefed.cts.CtsFooTestCases#android.foo.cts.FooTest#testFoo"},
				Name: "CtsFooTestCases#android.foo.cts.FooTest#testFoo",
			},
			TestCaseExec: &api.TestCaseExec{
				TestHarness: &api.TestHarness{
					TestHarnessType: &api.TestHarness_Tradefed_{
						Tradefed: &api.TestHarness_Tradefed{},
					},
				},
			},
		},
	}
}

// checkCommandContainsArgs returns if the cmdline contains all the target args.
func checkCommandContainsArgs(t *testing.T, got, want []string) {
	t.Helper()
	gotMap := make(map[string]bool)
	for _, s := range got {
		gotMap[s] = true
	}

	for _, s := range want {
		if !gotMap[s] {
			t.Errorf("command does not contain required arg: got %v, want %s", got, s)
			return
		}
	}
}

// checkCommandDoesNotContainArgs returns if the cmdline does not contain the target args as a substring.
func checkCommandDoesNotContainArgs(t *testing.T, got, notWant []string) {
	t.Helper()
	for i := 0; i <= len(got)-len(notWant); i++ {
		match := true
		for j := range notWant {
			if got[i+j] != notWant[j] {
				match = false
				break
			}
		}
		if match {
			t.Errorf("command contains unwanted args: got %v, notWant %v",
				got, notWant)
			return
		}
	}
}

func TestBuildXtsTestCommand(t *testing.T) {
	tradefedType = "google"
	var buf bytes.Buffer
	logger := log.New(&buf, "", log.LstdFlags)

	tests := []struct {
		name        string
		testType    string
		tests       []*api.TestCaseMetadata
		metadata    *api.ExecutionMetadata
		serials     []string
		servo       *labapi.Servo
		lsnexus     *labapi.IpEndpoint
		wantContain []string
		notWant     []string
	}{
		{
			name:     "cts basic",
			testType: "cts",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut1"},
			wantContain: []string{
				"google/cts/google-cts-launcher-for-aosp",
				"--config-name", "cts",
				"--cts-package-name", "android-cts.zip",
				"--cts-params", "--compatibility:include-filter CtsFooTestCases#android.foo.cts.FooTest#testFoo",
				"-s", "dut1",
			},
		},
		{
			name:     "gts with servo",
			testType: "gts",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut2"},
			servo: &labapi.Servo{
				ServodAddress: &labapi.IpEndpoint{Address: "servo1", Port: 9999},
				State:         labapi.PeripheralState_WORKING,
			},
			lsnexus: &labapi.IpEndpoint{Address: "lsnexus1", Port: 8888},
			wantContain: []string{
				"google/cts/google-cts-launcher-for-aosp",
				"--config-name", "gts",
				"--inject-global-config", "--global-config-filters", "host_options",
				"-s", "dut2",
				"--invocation-data", "lsnexus_primary.host=lsnexus1",
				"--invocation-data", "servo.host=servo1",
			},
		},
		{
			name:     "sts default plan",
			testType: "sts",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut3"},
			wantContain: []string{
				"google/cts/google-cts-launcher-for-aosp",
				"--config-name", "sts-dynamic-full",
				"--cts-params", "--ghidra-preparer:disable",
			},
		},
		{
			name:     "csuite default package",
			testType: "csuite",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut4"},
			wantContain: []string{
				"google/cts/google-cts-launcher-for-aosp",
				"--config-name", "csuite-app-launch",
				"--cts-params", "--packages-file=/google/data/ro/teams/app-compatibility/test-resources/package-lists/vic-top-100.txt",
			},
			notWant: []string{"--cts-use-partial-download"},
		},
		{
			name:     "csuite custom package",
			testType: "csuite",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{
				Args: []*api.Arg{
					{Flag: "driverArg:packages", Value: "com.app1,com.app2"},
				},
			},
			serials: []string{"dut5"},
			wantContain: []string{
				"--config-name", "csuite-app-launch",
				"--cts-params", "--package=com.app1",
				"--cts-params", "--package=com.app2",
			},
			notWant: []string{"--packages-file="},
		},
		{
			name:     "apts single test",
			testType: "apts",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut6"},
			wantContain: []string{
				"google/cts/google-cts-launcher-for-aosp",
				"--config-name", "CtsFooTestCases#android.foo.cts.FooTest#testFoo",
				"--no-disable-compress", "--no-enable-root",
			},
			notWant: []string{"--compatibility:include-filter"},
		},
		{
			name:     "dts type",
			testType: "dts",
			tests:    fakeTests(),
			metadata: &api.ExecutionMetadata{},
			serials:  []string{"dut7"},
			wantContain: []string{
				"--config-name", "dts",
				"--cts-params", "--property-check:no-throw-error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildXtsTestCommand(logger, tt.testType, tt.tests, tt.serials, tt.metadata, "board", map[string][]string{}, "model", tt.servo, tt.lsnexus)
			if tt.wantContain != nil {
				checkCommandContainsArgs(t, got, tt.wantContain)
			}
			if tt.notWant != nil {
				checkCommandDoesNotContainArgs(t, got, tt.notWant)
			}
		})
	}
}

func TestBuildXtsTestCommand_TestInfoFromExtraBuild(t *testing.T) {
	metadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "branch", Value: "branch"},
			{Flag: "build_flavor", Value: "build-flavor"},
			{Flag: "build_id", Value: "13572468"},
			{Flag: "extra_branch", Value: "extra-branch"},
			{Flag: "extra_build", Value: "12345678"},
			{Flag: "extra_build_flavor", Value: "extra-build-flavor"},
		},
	}
	tradefedType = "google"

	got := BuildXtsTestCommand(log.Default(), "cts", fakeTests(),
		[]string{"dut:5555"}, metadata, "brya", map[string][]string{},
		"redrix", nil, nil)
	want := []string{"--cts-branch", "extra-branch",
		"--cts-build-flavor", "extra-build-flavor",
		"--cts-build-id", "12345678"}
	checkCommandContainsArgs(t, got, want)
}

func TestBuildXtsTestCommand_XtsTestInfoTakesPrecedence(t *testing.T) {
	metadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "branch", Value: "branch"},
			{Flag: "build_flavor", Value: "build-flavor"},
			{Flag: "build_id", Value: "13572468"},
			{Flag: "cts_branch", Value: "cts-branch"},
			{Flag: "cts_build_flavor", Value: "cts-build-flavor"},
			{Flag: "cts_build_id", Value: "87654321"},
			{Flag: "extra_branch", Value: "extra-branch"},
			{Flag: "extra_build", Value: "12345678"},
			{Flag: "extra_build_flavor", Value: "extra-build-flavor"},
		},
	}
	tradefedType = "google"

	got := BuildXtsTestCommand(log.Default(), "cts", fakeTests(),
		[]string{"dut:5555"}, metadata, "brya", map[string][]string{},
		"redrix", nil, nil)
	want := []string{"--cts-branch", "cts-branch",
		"--cts-build-flavor", "cts-build-flavor",
		"--cts-build-id", "87654321"}
	checkCommandContainsArgs(t, got, want)
}

func TestBuildXtsTestCommand_XtsTestInfoMissingBuildId(t *testing.T) {
	metadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "branch", Value: "branch"},
			{Flag: "build_flavor", Value: "build-flavor"},
			{Flag: "build_id", Value: "13572468"},
			{Flag: "cts_branch", Value: "cts-branch"},
			{Flag: "cts_build_flavor", Value: "cts-build-flavor"},
			{Flag: "extra_branch", Value: "extra-branch"},
			{Flag: "extra_build", Value: "12345678"},
			{Flag: "extra_build_flavor", Value: "extra-build-flavor"},
		},
	}
	tradefedType = "google"

	got := BuildXtsTestCommand(log.Default(), "cts", fakeTests(),
		[]string{"dut:5555"}, metadata, "brya", map[string][]string{},
		"redrix", nil, nil)
	want := []string{
		"--cts-branch", "cts-branch",
		"--cts-build-flavor", "cts-build-flavor",
		"--cts-query-type", "QUERY_LATEST_BUILD",
	}
	checkCommandContainsArgs(t, got, want)
}
