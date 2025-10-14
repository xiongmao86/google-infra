// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	c "go.chromium.org/infra/cros/cmd/cft/common/adb"
	"go.chromium.org/infra/cros/cmd/cft/execution/cros-test/internal/common"
	"go.chromium.org/infra/cros/cmd/cft/execution/cros-test/internal/device"
	"go.chromium.org/infra/cros/lib/duttopology"
)

// MoblyDriver runs Mobly tests.
type MoblyDriver struct {
	logger *log.Logger
	// mergedResults stores the aggregated test results, keyed by ParentTest,
	// to ensure unique grouping across multiple processed result files.
	mergedResults map[string]*api.CrosTestResponse_GivenTestResult
}

// NewMoblyDriver creates a new Mobly driver.
func NewMoblyDriver(logger *log.Logger) *MoblyDriver {
	return &MoblyDriver{
		logger:        logger,
		mergedResults: make(map[string]*api.CrosTestResponse_GivenTestResult),
	}
}

// Name returns the name of the driver.
func (md *MoblyDriver) Name() string {
	return "mobly"
}

// buildMoblyCommand constructs the Mobly execution command.
func buildMoblyCommand(ctx context.Context, logger *log.Logger, test *api.TestCaseMetadata) (*exec.Cmd, error) {
	executable, ok := test.GetTestCaseInfo().GetExtraInfo()["executable_name"]
	if !ok {
		return nil, fmt.Errorf("missing 'executable_name' in test metadata")
	}

	executable = filepath.Join("/usr/local/mobly", executable)

	// Check if there is a test-specific separator defined.
	separator := "--"
	if s, ok := test.GetTestCaseInfo().GetExtraInfo()["separator"]; ok {
		separator = s
	}

	args := []string{
		separator, // Separator between global and test-specific arguments.
		"-c", "/usr/local/mobly/test_config.yml",
		"--tests", test.GetTestCase().GetName(),
	}

	// Check if the executable supports the ipv6 flag. if it does, we disable
	// enforcing kernel ipv6 support as our lab does not support this generally.
	// This is currently relevant for the g3 executable.
	// See b/390240237 for more details.
	helpCmd := exec.CommandContext(ctx, executable, "--helpfull")
	out, _ := helpCmd.CombinedOutput()
	flagRegex := regexp.MustCompile(`enforce_kernel_ipv6_support`)
	if flagRegex.MatchString(string(out)) {
		args = append([]string{"--enforce_kernel_ipv6_support=false"}, args...)
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	return cmd, nil
}

// runMoblyTestImpl executes a Mobly test.
// This is the internal implementation, wrapped by a function variable for testing.
func runMoblyTestImpl(ctx context.Context, logger *log.Logger, test *api.TestCaseMetadata,
	serials []string, metadata []*api.Arg, devices []*labapi.Dut, lsnexues map[string]string) error {
	config := duttopology.NewMoblyConfig(logger, serials, metadata, devices, lsnexues)
	if err := config.Write(logger, duttopology.MoblyConfigFullPath); err != nil {
		return fmt.Errorf("generating Mobly config: %w", err)
	}

	cmd, err := buildMoblyCommand(ctx, logger, test)
	if err != nil {
		return fmt.Errorf("building Mobly command: %w", err)
	}

	logger.Printf("Running Mobly: %s", cmd.String())
	return launchAndReadMobly(cmd, logger)
}

// runMoblyTest is a function variable that can be swapped out for testing.
var runMoblyTest = runMoblyTestImpl

// groupTestResultsByParentTest groups test results by parent test.
func (md *MoblyDriver) groupTestResultsByParentTest(givenTestCaseResults []*api.CrosTestResponse_GivenTestResult) {
	for _, newResult := range givenTestCaseResults {
		if existingGroup, ok := md.mergedResults[newResult.ParentTest]; ok {
			existingGroup.ChildTestCaseResults = append(
				existingGroup.ChildTestCaseResults,
				newResult.ChildTestCaseResults...,
			)
		} else {
			md.mergedResults[newResult.ParentTest] = newResult
		}
	}
}

// processMoblyResults processes the results of a Mobly test.
func (md *MoblyDriver) processMoblyResults(resultsDir, testName string, resp *api.CrosTestResponse, extraInfo map[string]string) error {
	defer func() {
		if r := recover(); r != nil {
			md.logger.Printf("Panic during Mobly result processing: %v\n%s", r, debug.Stack())
		}
	}()

	rd := filepath.Join(resultsDir, "LocalTestBed")
	resultsPath := filepath.Join(rd, "latest", "test_summary.yaml")

	moblyResultBytes, err := os.ReadFile(resultsPath)
	if err != nil {
		return fmt.Errorf("reading Mobly results: %w", err)
	}

	moduleName, ok := extraInfo["module_name"]
	if !ok {
		moduleName = ""
	}

	allTestCaseResults, givenTestCaseResults, err := common.TranslateMoblyResults(moblyResultBytes, rd, moduleName)
	if err != nil {
		return fmt.Errorf("translating Mobly results: %w", err)
	}
	resp.TestCaseResults = append(resp.TestCaseResults, allTestCaseResults...)
	md.groupTestResultsByParentTest(givenTestCaseResults)
	return nil
}

// RunTests executes Mobly tests.
func (md *MoblyDriver) RunTests(ctx context.Context, resultsDir string, req *api.CrosTestRequest, tlwAddr string, tests []*api.TestCaseMetadata) (*api.CrosTestResponse, error) {
	resp := &api.CrosTestResponse{}

	serials, err := device.DerviceSerials(req)
	if err != nil {
		return nil, fmt.Errorf("getting device serials: %w", err)
	}

	metadata, _, err := common.UnpackMetadata(req)
	if err != nil {
		return nil, fmt.Errorf("unpacking metadata: %w", err)
	}
	metadata = append(metadata, common.ExtraArgs(req)...)

	if err := c.SetupAdbConnections(md.logger, serials); err != nil {
		return nil, fmt.Errorf("setting up ADB connections: %w", err)
	}
	defer func() {
		for _, s := range serials {
			if err := c.TeardownAdb(md.logger, s); err != nil {
				md.logger.Printf("Tearing down ADB connection to %s: %s", s, err)
			}
		}
	}()
	exit := make(chan struct{})
	defer close(exit)
	c.KeepAdbAlive(md.logger, serials, exit)

	var testErrors []error
	for _, test := range tests {
		resDir := filepath.Join("/tmp", "test", "results", "mobly", test.GetTestCase().GetName())
		os.Setenv("MOBLY_LOGPATH", resDir)

		testName := test.GetTestCase().GetName()
		if err := runMoblyTest(ctx, md.logger, test, serials, metadata,
			device.Devices(req), device.LSNexus(req)); err != nil {
			testErrors = append(testErrors, fmt.Errorf("failed to run mobly test %q: %w", testName, err))
			continue
		}

		if err := md.processMoblyResults(resDir, testName, resp, test.GetTestCaseInfo().GetExtraInfo()); err != nil {
			testErrors = append(testErrors, fmt.Errorf("failed to process mobly results for test %q: %w", testName, err))
		}
	}

	if len(testErrors) > 0 {
		md.logger.Println("Encountered errors during Mobly test execution:")
		errorMessages := make([]string, len(testErrors))
		for i, err := range testErrors {
			md.logger.Printf("- %v", err)
			errorMessages[i] = err.Error()
		}
		return resp, fmt.Errorf("multiple errors occurred during Mobly test execution: %s", strings.Join(errorMessages, "; "))
	}

	resp.GivenTestResults = make([]*api.CrosTestResponse_GivenTestResult, 0, len(md.mergedResults))
	for _, result := range md.mergedResults {
		resp.GivenTestResults = append(resp.GivenTestResults, result)
	}

	return resp, nil
}

// launchAndReadMobly launches a Mobly command and reads its output.
func launchAndReadMobly(cmd *exec.Cmd, logger *log.Logger) error {
	// Create a new environment slice without "LD_LIBRARY_PATH"
	var newEnv []string
	for _, envVar := range os.Environ() {
		if !strings.HasPrefix(envVar, "LD_LIBRARY_PATH=") {
			newEnv = append(newEnv, envVar)
		}
	}
	cmd.Env = newEnv // Assign the modified environment to the command

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("getting stderr pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("getting stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting Mobly command: %w", err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		common.TestScanner(stderr, logger, "Mobly")
	}()
	go func() {
		defer wg.Done()
		common.TestScanner(stdout, logger, "Mobly")
	}()
	wg.Wait()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("waiting for Mobly command: %w", err)
	}
	return nil
}
