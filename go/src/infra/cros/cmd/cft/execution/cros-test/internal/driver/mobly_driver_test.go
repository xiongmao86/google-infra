// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package driver

import (
	"context"
	"log"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// Helper to create a basic Mobly test metadata struct.
func getMoblyTestMetadata(executable string, separator string) *api.TestCaseMetadata {
	extraInfo := map[string]string{
		"executable_name": executable,
	}
	if separator != "" {
		extraInfo["separator"] = separator
	}
	return &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Name: "my_suite.my_test_case",
		},
		TestCaseInfo: &api.TestCaseInfo{
			ExtraInfo: extraInfo,
		},
	}
}

// TestNewMoblyDriver ensures the Mobly driver is built correctly.
func TestNewMoblyDriver(t *testing.T) {
	l := new(log.Logger)

	moblyDriver := NewMoblyDriver(l)

	if moblyDriver.logger != l {
		t.Errorf("Got unexpected logger (%v), want (%v)", moblyDriver.logger, l)
	}

	if moblyDriver.mergedResults == nil {
		t.Errorf("mergedResults map was not initialized")
	}

	if len(moblyDriver.mergedResults) != 0 {
		t.Errorf("mergedResults map expected to be empty, got size %d", len(moblyDriver.mergedResults))
	}
}

// TestMoblyName ensures the proper name is associated with the driver.
func TestMoblyName(t *testing.T) {
	const expectedName string = "mobly"

	l := new(log.Logger)

	moblyDriver := NewMoblyDriver(l)
	driverName := moblyDriver.Name()
	if diff := cmp.Diff(driverName, expectedName); diff != "" {
		t.Errorf("Got unexpected argument from MoblyDriver.Name (-got +want):\n%s\n%v\n--\n%v\n", diff, driverName, expectedName)
	}
}

// TestBuildMoblyCommandMissingExecutable ensures an error is returned when
// the 'executable_name' is missing from test metadata.
func TestBuildMoblyCommandMissingExecutable(t *testing.T) {
	l := new(log.Logger)
	test := &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Name: "test",
		},
		TestCaseInfo: &api.TestCaseInfo{
			ExtraInfo: map[string]string{}, // Empty extra info
		},
	}

	cmd, err := buildMoblyCommand(context.Background(), l, test)
	if err == nil {
		t.Error("Expected an error when 'executable_name' is missing, but got nil")
	}
	if cmd != nil {
		t.Errorf("Expected nil command on error, but got %v", cmd)
	}
	expectedErrorSubstring := "missing 'executable_name' in test metadata"
	if !strings.Contains(err.Error(), expectedErrorSubstring) {
		t.Errorf("Expected error message to contain '%s', but got: %v", expectedErrorSubstring, err)
	}
}

// TestBuildMoblyCommandBasic ensures the command is constructed correctly
// with default settings and no IPv6 flag.
func TestBuildMoblyCommandBasic(t *testing.T) {
	l := new(log.Logger)
	test := getMoblyTestMetadata("fake_mobly_exec", "")

	cmd, err := buildMoblyCommand(context.Background(), l, test)
	if err != nil {
		t.Fatalf("Unexpected error building Mobly command: %v", err)
	}

	expectedPath := "/usr/local/mobly/fake_mobly_exec"
	expectedArgs := []string{
		expectedPath,
		"--",
		"-c",
		filepath.Join("/usr/local/mobly", "test_config.yml"),
		"--tests",
		"my_suite.my_test_case",
	}

	if cmd.Path != expectedPath {
		t.Errorf("Unexpected command path. Got: %s, Want: %s", cmd.Path, expectedPath)
	}

	if diff := cmp.Diff(cmd.Args, expectedArgs); diff != "" {
		t.Errorf("Unexpected command arguments (-got +want):\n%s", diff)
	}
}

// TestBuildMoblyCommandWithCustomSeparator ensures a custom separator
// is respected in the command construction.
func TestBuildMoblyCommandWithCustomSeparator(t *testing.T) {
	l := new(log.Logger)
	customSeparator := "@@"
	test := getMoblyTestMetadata("another_mobly_exec", customSeparator)

	cmd, err := buildMoblyCommand(context.Background(), l, test)
	if err != nil {
		t.Fatalf("Unexpected error building Mobly command: %v", err)
	}

	expectedPath := filepath.Join("/usr/local/mobly", "another_mobly_exec")
	expectedArgs := []string{
		expectedPath,
		customSeparator,
		"-c",
		filepath.Join("/usr/local/mobly", "test_config.yml"),
		"--tests",
		"my_suite.my_test_case",
	}

	if cmd.Path != expectedPath {
		t.Errorf("Unexpected command path. Got: %s, Want: %s", cmd.Path, expectedPath)
	}

	if diff := cmp.Diff(cmd.Args, expectedArgs); diff != "" {
		t.Errorf("Unexpected command arguments (-got +want):\n%s", diff)
	}
}

// TestGroupTestResultsByParentTest ensures that new results are correctly merged into
// the MoblyDriver's `mergedResults` map.
func TestGroupTestResultsByParentTest(t *testing.T) {
	md := NewMoblyDriver(new(log.Logger))

	results1 := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "ParentA",
			ChildTestCaseResults: []*api.TestCaseResult{
				{TestCaseId: &api.TestCase_Id{Value: "ParentA#Test1"}},
			},
		},
		{
			ParentTest: "ParentB",
			ChildTestCaseResults: []*api.TestCaseResult{
				{TestCaseId: &api.TestCase_Id{Value: "ParentB#TestX"}},
			},
		},
	}

	results2 := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "ParentA",
			ChildTestCaseResults: []*api.TestCaseResult{
				{TestCaseId: &api.TestCase_Id{Value: "ParentA#Test2"}},
			},
		},
		{
			ParentTest: "ParentC",
			ChildTestCaseResults: []*api.TestCaseResult{
				{TestCaseId: &api.TestCase_Id{Value: "ParentC#Test3"}},
			},
		},
	}

	md.groupTestResultsByParentTest(results1)
	md.groupTestResultsByParentTest(results2)

	if len(md.mergedResults) != 3 {
		t.Fatalf("Expected 3 merged results, got %d", len(md.mergedResults))
	}

	parentA := md.mergedResults["ParentA"]
	if parentA == nil {
		t.Fatal("ParentA missing from mergedResults")
	}
	if len(parentA.ChildTestCaseResults) != 2 {
		t.Errorf("ParentA expected 2 children, got %d", len(parentA.ChildTestCaseResults))
	}
	if parentA.ChildTestCaseResults[0].TestCaseId.Value != "ParentA#Test1" ||
		parentA.ChildTestCaseResults[1].TestCaseId.Value != "ParentA#Test2" {
		t.Errorf("ParentA children unexpected. Got: %v", parentA.ChildTestCaseResults)
	}

	parentB := md.mergedResults["ParentB"]
	if parentB == nil {
		t.Fatal("ParentB missing from mergedResults")
	}
	if len(parentB.ChildTestCaseResults) != 1 {
		t.Errorf("ParentB expected 1 child, got %d", len(parentB.ChildTestCaseResults))
	}

	parentC := md.mergedResults["ParentC"]
	if parentC == nil {
		t.Fatal("ParentC missing from mergedResults")
	}
	if len(parentC.ChildTestCaseResults) != 1 {
		t.Errorf("ParentC expected 1 child, got %d", len(parentC.ChildTestCaseResults))
	}
}
