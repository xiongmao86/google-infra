// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/cros_test_runner/data"
)

const (
	// FetchCoverageDataCmdName is the command name for fetching coverage data.
	FetchCoverageDataCmdName = "FetchCoverageData"

	// FetchCoverageDataCmdDescription is the command description for fetching coverage data.
	FetchCoverageDataCmdDescription = "Fetch coverage data from the DUT."

	// Kernel coverage data path in debugfs.
	kernelCoverageDataDir       = "/sys/kernel/debug/gcov"
	kernelCoverageDataFile      = "kernel.gcda.tar.xz"
	kernelCoverageDataPathOnDUT = "/tmp/kernel.gcda.tar.xz"
)

// FetchCoverageDataCmd represents fetch coverage data command.
type FetchCoverageDataCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	DutServerAddress *labapi.IpEndpoint
	buildState       *build.State
	dutClient        testapi.DutServiceClient
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *FetchCoverageDataCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)
	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Fmt("error during extracting dependencies for command %s: : %w", cmd.GetCommandType(), err)
	}

	return nil
}

// extractDepsFromHwTestStateKeeper extracts cmd deps from hw test state keeper.
func (cmd *FetchCoverageDataCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.BuildState == nil {
		return fmt.Errorf("sk.BuildState cannot be nil")
	}
	cmd.buildState = sk.BuildState
	cmd.DutServerAddress = &labapi.IpEndpoint{}
	common.LogWarningIfErr(ctx, common.InjectDependencies(cmd.DutServerAddress, sk.Injectables, []*testapi.DynamicDep{
		{
			Key:   "",
			Value: common.NewPrimaryDeviceIdentifier().GetCrosDutServer(),
		},
	}))
	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *FetchCoverageDataCmd) UpdateStateKeeper(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Fmt("error during updating for command %s: : %w", cmd.GetCommandType(), err)
	}

	return nil
}

func (cmd *FetchCoverageDataCmd) updateHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	return nil
}

// Execute executes the command.
func (cmd *FetchCoverageDataCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Fetch coverage data from DUT")
	defer func() { step.End(err) }()

	if cmd.DutServerAddress == nil || cmd.DutServerAddress.Port == 0 || cmd.DutServerAddress.Address == "" {
		logging.Infof(ctx, "CrosDut service not available")
		return nil
	}

	logging.Infof(ctx, "Fetching coverage data from DUT")
	serverAddress := common.GetServerAddress(cmd.DutServerAddress)
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with dut server at %s: %s", serverAddress, err.Error())
		return err
	}
	cmd.dutClient = testapi.NewDutServiceClient(conn)
	if cmd.dutClient == nil {
		return fmt.Errorf("DutServiceClient is nil")
	}

	err = cmd.fetchCoverageData(ctx)
	if err != nil {
		logging.Infof(ctx, "Failed to fetch coverage data %v", err)
	}

	return nil
}

func (cmd *FetchCoverageDataCmd) execCommandOnDut(ctx context.Context, command string, args []string) (testapi.ExecCommandResponse, error) {
	req := testapi.ExecCommandRequest{
		Command: command,
		Args:    args,
	}
	dutCmd, err := cmd.dutClient.ExecCommand(ctx, &req)
	if err != nil {
		return testapi.ExecCommandResponse{}, errors.Fmt("run ExecCommand: %w", err)
	}
	resp, err := dutCmd.Recv()
	if err != nil {
		return testapi.ExecCommandResponse{}, errors.Fmt("run ExecCommand.Recv: %w", err)
	}
	return resp, nil
}

func (cmd *FetchCoverageDataCmd) fetchCoverageData(ctx context.Context) error {
	// Check if the kernel supports coverage collection.
	resp, err := cmd.execCommandOnDut(ctx, "ls", []string{kernelCoverageDataDir})
	if err != nil {
		return err
	}
	logging.Infof(ctx, "ExecCommand response: %s", resp.Stdout)
	if strings.Contains(string(resp.Stdout), "No such file or directory") {
		logging.Infof(ctx, "Kernel does not support coverage collection. Skipping fetch.")
		return nil
	}
	// Tar the coverage data and fetch it from the DUT.
	resp, err = cmd.execCommandOnDut(ctx, "tar", []string{"cJf", kernelCoverageDataPathOnDUT, kernelCoverageDataDir})
	if err != nil {
		return err
	}
	logging.Infof(ctx, "ExecCommand response: %s", resp.Stdout)
	req := testapi.FetchFileRequest{
		File: kernelCoverageDataPathOnDUT,
	}
	fetchFileResp, err := cmd.dutClient.FetchFile(ctx, &req)
	if err != nil {
		return errors.Fmt("run FetchFile: %w", err)
	}
	resp, err := fetchFileResp.Recv()
	if err != nil {
		return errors.Fmt("run FetchFile.Recv: %w", err)
	}
	logging.Infof(ctx, "FetchFile response correctly")

	// Write the coverage data to the rdb artifacts directory.
	// First, ensure the directory exists.
	if err := os.MkdirAll(common.RdbPublishTestArtifactDir, 0755); err != nil {
		return errors.Fmt("failed to create rdb artifact dir %q: %w", common.RdbPublishTestArtifactDir, err)
	}
	// Write the coverage data to the rdb artifacts directory.
	coverageDataPath := filepath.Join(common.RdbPublishTestArtifactDir, kernelCoverageDataFile)
	logging.Infof(ctx, "Copying coverage data to %s", coverageDataPath)
	if err := os.WriteFile(coverageDataPath, resp.GetFile(), 0644); err != nil {
		return errors.Fmt("write coverage data to %s: %w", coverageDataPath, err)
	}
	logging.Infof(ctx, "Successfully copied coverage data to %s", coverageDataPath)

	logging.Infof(ctx, "Removing coverage data from DUT")
	// Remove the coverage data from the DUT.
	resp, err = cmd.execCommandOnDut(ctx, "rm", []string{kernelCoverageDataPathOnDUT})
	if err != nil {
		return err
	}
	logging.Infof(ctx, "ExecCommand response: %s", resp.Stdout)

	logging.Infof(ctx, "Completed successfully")
	return nil
}

// NewFetchCoverageDataCmd creates a new fetch coverage data command.
func NewFetchCoverageDataCmd() *FetchCoverageDataCmd {
	abstractCmd := interfaces.NewAbstractCmd(FetchCoverageDataCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &FetchCoverageDataCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
