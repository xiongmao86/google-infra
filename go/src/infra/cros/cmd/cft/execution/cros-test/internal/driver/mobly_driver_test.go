// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package driver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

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

// TestBuildMoblyCommand verifies the construction of the Mobly command.
func TestBuildMoblyCommand(t *testing.T) {
	l := new(log.Logger)

	t.Run("missing executable", func(t *testing.T) {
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
	})

	baseTest := &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Name: "test_name",
		},
		TestCaseInfo: &api.TestCaseInfo{
			ExtraInfo: map[string]string{
				"executable_name": "my_mobly_test",
			},
		},
	}

	t.Run("success", func(t *testing.T) {
		cmd, err := buildMoblyCommand(context.Background(), l, baseTest)
		if err != nil {
			t.Fatalf("buildMoblyCommand failed: %v", err)
		}

		expectedPath := "/usr/local/mobly/my_mobly_test"
		if cmd.Path != expectedPath {
			t.Errorf("Expected command path %q, got %q", expectedPath, cmd.Path)
		}

		expectedArgs := []string{
			"/usr/local/mobly/my_mobly_test",
			"--",
			"-c", "/usr/local/mobly/test_config.yml",
			"--tests", "test_name",
		}
		if diff := cmp.Diff(cmd.Args, expectedArgs); diff != "" {
			t.Errorf("Unexpected command arguments (-got +want):\n%s", diff)
		}
	})

	t.Run("custom separator", func(t *testing.T) {
		testWithSep := &api.TestCaseMetadata{
			TestCase: &api.TestCase{
				Name: "test_with_sep",
			},
			TestCaseInfo: &api.TestCaseInfo{
				ExtraInfo: map[string]string{
					"executable_name": "custom_sep_test",
					"separator":       "---",
				},
			},
		}

		cmd, err := buildMoblyCommand(context.Background(), l, testWithSep)
		if err != nil {
			t.Fatalf("buildMoblyCommand failed: %v", err)
		}

		expectedPath := "/usr/local/mobly/custom_sep_test"
		if cmd.Path != expectedPath {
			t.Errorf("Expected command path %q, got %q", expectedPath, cmd.Path)
		}

		expectedArgs := []string{
			"/usr/local/mobly/custom_sep_test",
			"---",
			"-c", "/usr/local/mobly/test_config.yml",
			"--tests", "test_with_sep",
		}
		if diff := cmp.Diff(cmd.Args, expectedArgs); diff != "" {
			t.Errorf("Unexpected command arguments (-got +want):\n%s", diff)
		}
	})
}

// TestRunTests_ContinueOnError verifies that all tests are executed even if some fail.
func TestRunTests_ContinueOnError(t *testing.T) {
	// Mock runMoblyTest to simulate a failure for a specific test.
	runMoblyTestOriginal := runMoblyTest
	defer func() { runMoblyTest = runMoblyTestOriginal }()
	runMoblyTestCallCount := 0
	runMoblyTest = func(ctx context.Context, logger *log.Logger, test *api.TestCaseMetadata, serials []string, metadata []*api.Arg, devices []*labapi.Dut, lsnexues map[string]string) error {
		runMoblyTestCallCount++
		fmt.Println("runMoblyTest called", test.GetTestCase().GetName())
		// The real implementation would create this directory.
		resDir := filepath.Join("/tmp", "test", "results", "mobly", test.GetTestCase().GetName())
		if err := os.MkdirAll(resDir, 0755); err != nil {
			t.Fatalf("failed to create test result dir: %v", err)
		}
		if test.TestCase.Name == "test3_run_fail" {
			return errors.New("simulated run error")
		}
		return nil
	}

	l := log.New(io.Discard, "", 0)
	md := NewMoblyDriver(l)
	req := &api.CrosTestRequest{} // Simplified request, as we mock the execution.

	tests := []*api.TestCaseMetadata{
		{
			TestCase:     &api.TestCase{Name: "test1_success"},
			TestCaseInfo: &api.TestCaseInfo{ExtraInfo: map[string]string{"module_name": "Module.Success"}},
		},
		{
			TestCase:     &api.TestCase{Name: "test2_process_fail"},
			TestCaseInfo: &api.TestCaseInfo{ExtraInfo: map[string]string{}},
		},
		{
			TestCase: &api.TestCase{Name: "test3_run_fail"},
		},
	}

	// Setup filesystem for processMoblyResults to use.
	// Test 1: Successful run, valid results.
	resDir1 := filepath.Join("/tmp", "test", "results", "mobly", "test1_success")
	latestDir1 := filepath.Join(resDir1, "LocalTestBed", "latest")
	if err := os.MkdirAll(latestDir1, 0755); err != nil {
		t.Fatalf("failed to create latest dir for test1: %v", err)
	}
	summary1 := `
Summary:
    Passed: 1
Test Cases:
    - Test Name: test_pass
      Result: PASS
`
	if err := os.WriteFile(filepath.Join(latestDir1, "test_summary.yaml"), []byte(summary1), 0644); err != nil {
		t.Fatalf("failed to write summary for test1: %v", err)
	}

	// Test 2: Successful run, but results processing fails (invalid yaml).
	resDir2 := filepath.Join("/tmp", "test", "results", "mobly", "test2_process_fail")
	latestDir2 := filepath.Join(resDir2, "LocalTestBed", "latest")
	if err := os.MkdirAll(latestDir2, 0755); err != nil {
		t.Fatalf("failed to create latest dir for test2: %v", err)
	}
	if err := os.WriteFile(filepath.Join(latestDir2, "test_summary.yaml"), []byte("invalid yaml content"), 0644); err != nil {
		t.Fatalf("failed to write summary for test2: %v", err)
	}

	// The results dir passed to RunTests is not used in the logic we are testing,
	// but we pass a temp dir for correctness.
	resultsDir := t.TempDir()
	resp, err := md.RunTests(context.Background(), resultsDir, req, "", tests)

	// --- Assertions ---

	if runMoblyTestCallCount != 3 {
		t.Errorf("expected runMoblyTest to be called 3 times, but got %d", runMoblyTestCallCount)
	}

	if err == nil {
		t.Fatal("expected an error from RunTests, but got nil")
	}
	// Check that we got errors for both failing tests.
	if !strings.Contains(err.Error(), "test3_run_fail") {
		t.Errorf("expected error message to contain failure for 'test3_run_fail', but it was missing. Got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "test2_process_fail") {
		t.Errorf("expected error message to contain failure for 'test2_process_fail', but it was missing. Got: %s", err.Error())
	}

	// Check that we have results from the successful test.
	if len(resp.GivenTestResults) != 1 {
		t.Errorf("expected 1 GivenTestResult, but got %d", len(resp.GivenTestResults))
	}
	if resp.GivenTestResults[0].ParentTest != "Module.Success" {
		t.Errorf("expected result from 'Module.Success', but got %s", resp.GivenTestResults[0].ParentTest)
	}
	if len(resp.TestCaseResults) != 1 {
		t.Errorf("expected 1 TestCaseResult, but got %d", len(resp.TestCaseResults))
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
