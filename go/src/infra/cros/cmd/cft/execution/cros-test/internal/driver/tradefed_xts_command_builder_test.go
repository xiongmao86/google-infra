// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"log"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"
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

// checkCommandContainsArgs returns if the cmdline contains the target args as a substring.
func checkCommandContainsArgs(t *testing.T, got, want []string) {
	for i := range len(got) - len(want) {
		match := true
		for j := range want {
			if got[i+j] != want[j] {
				match = false
				break
			}
		}
		if match {
			return
		}
	}
	t.Errorf("command does not contain required args: got %v, want %v",
		got, want)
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
