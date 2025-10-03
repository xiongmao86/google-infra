// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"container/list"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/ctpv2/data"
)

// PrepareFilterContainersInfoCmd represents prepare filter containers info cmd.
type PrepareFilterContainersInfoCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	CtpReq       *testapi.CTPRequest
	CredsFile    string
	CTPversion   string
	Environment  string
	Experiments  []string
	IsAlRun      bool
	IsPartnerRun bool
	HasAshChrome bool
	// Updates
	FiltersQueue *list.List
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *PrepareFilterContainersInfoCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.extractDepsFromFilterStateKeepr(ctx, sk)

	default:
		return fmt.Errorf("stateKeeper '%T' is not supported by cmd type %s", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Fmt("error during extracting dependencies for command %s: : %w", cmd.GetCommandType(), err)
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *PrepareFilterContainersInfoCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.updateLocalTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Fmt("error during updating for command %s: : %w", cmd.GetCommandType(), err)
	}

	return nil
}

func (cmd *PrepareFilterContainersInfoCmd) extractDepsFromFilterStateKeepr(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if sk.CtpReq == nil {
		return fmt.Errorf("cmd %q missing dependency: CtpV2Req", cmd.GetCommandType())
	}
	cmd.Experiments = sk.BuildState.Build().Input.Experiments
	cmd.CTPversion = sk.CTPversion
	cmd.CredsFile = sk.DockerKeyFile
	cmd.CtpReq = sk.CtpReq
	cmd.IsAlRun = sk.IsAlRun
	cmd.IsPartnerRun = sk.IsPartnerRun
	cmd.HasAshChrome = sk.HasAshChrome
	cmd.Environment = sk.Environment
	return nil
}

func (cmd *PrepareFilterContainersInfoCmd) updateLocalTestStateKeeper(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if cmd.FiltersQueue != nil {
		sk.FiltersQueue = cmd.FiltersQueue
	}

	return nil
}

// hasArg checks if a specific argument exists in a slice of arguments.
func hasArg(args []string, argToFind string) bool {
	for _, arg := range args {
		if arg == argToFind {
			return true
		}
	}
	return false
}

// addEnableTFPluginFlag adds the -use-tf-plugin flag to binary arguments if conditions are met.
func addEnableTFPluginFlag(ctx context.Context, filter *testapi.CTPFilter, experiments []string) {
	if filter.GetContainerInfo().GetContainer().GetName() == "ants-publish-filter" && experiments != nil {
		for _, experiment := range experiments {
			if strings.Contains(experiment, "chromeos.cros_infra_config.tfplugin_enabled") {
				logging.Infof(ctx, "Enabling TF plugin for ants-publish-filter due to experiment flag.")
				filter.GetContainerInfo().BinaryArgs = append(filter.GetContainerInfo().BinaryArgs, "-use-tf-plugin", "true")
				break
			}
		}
	}
}

// Execute executes the command.
func (cmd *PrepareFilterContainersInfoCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Prepare containers for filters")
	defer func() { step.End(err) }()

	logging.Infof(ctx, "ctpreq:", cmd.CtpReq)

	defaultFilters := common.MakeDefaultFilters(ctx, cmd.CtpReq.GetSuiteRequest(), cmd.Experiments, cmd.IsPartnerRun, cmd.IsAlRun, cmd.HasAshChrome)

	ctpFilters := common.ConstructCtpFilters(ctx, defaultFilters, cmd.CtpReq.GetKarbonFilters())

	// -- Create container info queue --
	filtersQueue := list.New()

	firestoreDB := common.TestPlatformFireStore
	if cmd.IsPartnerRun {
		firestoreDB = common.PartnerTestPlatformFireStore
	}

	logging.Infof(ctx, "ctpreq:", cmd.CtpReq)
	for _, filter := range ctpFilters {
		if filter.ContainerInfo.Container.Name == "al-provision-filter" {
			jsonFMT, err := json.MarshalIndent(filter, "", "  ")
			if err != nil {
				return err
			}
			logging.Infof(ctx, "Filter: \n%s", jsonFMT)
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			filter.ContainerInfo.BinaryArgs = append(filter.ContainerInfo.BinaryArgs, "-env", "juahurta-test")
			filtersQueue.PushBack(filter)
			continue
		}

		if cmd.IsPartnerRun {
			filter.GetContainerInfo().BinaryArgs = append(filter.GetContainerInfo().BinaryArgs, "-firestore", firestoreDB)
		}

		if !hasArg(filter.GetContainerInfo().BinaryArgs, "-env") {
			filter.GetContainerInfo().BinaryArgs = append(filter.GetContainerInfo().BinaryArgs, "-env", cmd.Environment)
		}
		// Enable TF plugin in production for internal jobs when LUCI experimental flag is set.
		if !cmd.IsPartnerRun {
			addEnableTFPluginFlag(ctx, filter, cmd.Experiments)
		}
		filtersQueue.PushBack(filter)
	}

	for _, filter := range ctpFilters {

		jsonFMT, err := json.MarshalIndent(filter, "", "  ")
		if err != nil {
			return err
		}
		logging.Infof(ctx, "Filter: \n%s", jsonFMT)
		if filter.ContainerInfo.Container.Name == "al-provision-filter" {
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			logging.Infof(ctx, "**************************************************")
			continue
		}
	}

	common.WriteStringToStepLog(ctx, step, string(common.ListToJSON(filtersQueue)), "Filters Queue")

	cmd.FiltersQueue = filtersQueue

	filterData, err := json.MarshalIndent(ctpFilters, "", "\t")
	if err != nil {
		logging.Infof(
			ctx,
			"error during writing ctp filters to log: %s",
			err.Error())
	}
	common.WriteStringToStepLog(ctx, step, string(filterData), "Final Ctp filters list")

	return nil
}

func NewPrepareFilterContainersInfoCmd() *PrepareFilterContainersInfoCmd {
	abstractCmd := interfaces.NewAbstractCmd(PrepareFilterContainersCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &PrepareFilterContainersInfoCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
