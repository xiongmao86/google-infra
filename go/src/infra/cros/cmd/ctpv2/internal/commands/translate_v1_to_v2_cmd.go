// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/durationpb"

	build_api "go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/commonbuilders"
	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/ctpv2/data"
)

const (
	// Enforce a max of 10 retries
	maxRetries = 10
)

// TranslateV1ToV2Cmd represents v1 to v2 translation cmd.
type TranslateV1ToV2Cmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	CtpV1Requests map[string]*test_platform.Request
	CtpV2Request  *api.CTPv2Request // This will be updated if isn't set by deps
	BuildState    *build.State

	// Updates
	RequestToTargetChainMap map[string]map[string]string
	CtpV2RequestMap         map[string]*api.CTPRequest
	DddTrackerMap           map[string]bool

	AlStateInfo *data.AlStateInfo

	IsPartnerRun bool
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *TranslateV1ToV2Cmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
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
func (cmd *TranslateV1ToV2Cmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
		err = cmd.updateLocalTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Fmt("error during updating for command %s: : %w", cmd.GetCommandType(), err)
	}

	return nil
}

func (cmd *TranslateV1ToV2Cmd) extractDepsFromFilterStateKeepr(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	cmd.BuildState = sk.BuildState
	if sk.CtpV2Request == nil || len(sk.CtpV2Request.GetRequests()) == 0 {
		if len(sk.CtpV1Requests) == 0 {
			return fmt.Errorf("cmd %q missing dependency: Either v1 or v2 request is required", cmd.GetCommandType())
		} else {
			cmd.CtpV1Requests = sk.CtpV1Requests
		}
	} else {
		cmd.CtpV2Request = sk.CtpV2Request
	}

	cmd.AlStateInfo = sk.AlStateInfo
	if cmd.AlStateInfo == nil {
		cmd.AlStateInfo = &data.AlStateInfo{
			IsAlRun:       false,
			WorkUnitTrees: map[string]*androidapi.WorkUnitTree{},
		}
	}

	cmd.IsPartnerRun = sk.IsPartnerRun

	return nil
}

func (cmd *TranslateV1ToV2Cmd) updateLocalTestStateKeeper(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	if cmd.CtpV2Request != nil {
		sk.CtpV2Request = cmd.CtpV2Request
	}

	if len(cmd.CtpV2RequestMap) > 0 {
		sk.V1KeyToCTPv2Req = cmd.CtpV2RequestMap
	}

	if len(cmd.RequestToTargetChainMap) > 0 {
		sk.RequestToTargetChainMap = cmd.RequestToTargetChainMap
	}

	if len(cmd.DddTrackerMap) > 0 {
		sk.DddTrackerMap = cmd.DddTrackerMap
	}

	if cmd.AlStateInfo != nil {
		sk.AlStateInfo = cmd.AlStateInfo
	}

	return nil
}

// getATPDeps reaches into the request to extract the parentWUID and invocation
// ID of the ATP run.
//
// NOTE: CTPv2 currently only supports one ATP request per builder. If we want
// to support multiple requests then we need to adjust this function to handle
// that.
func getATPDeps(reqs []*api.CTPRequest) (parentWUID, invocationID string) {
	// If the current request is an AL run then fetch the Invocation ID and the
	// ATP WU ID so that we can build our tree.
	for _, request := range reqs {
		if args := request.GetSuiteRequest().GetTestSuite().GetExecutionMetadata().GetArgs(); args != nil {
			for _, arg := range args {
				if arg.GetFlag() == "ants_invocation_id" {
					invocationID = arg.GetValue()
				}
				if arg.GetFlag() == "ants_work_unit_id" {
					parentWUID = arg.GetValue()
				}
			}

		}
	}

	return
}

// checkIsALRun returns whether or not the current run is on AL or not.
//
// NOTE: This works under the assumption that a run is either all AL or none. If
// we ever support mixed scheduling then we will need to update this.
func checkIsALRun(reqs []*api.CTPRequest) bool {
	for _, request := range reqs {
		if request.IsAlRun {
			return true
		}
	}

	return false
}

func (cmd *TranslateV1ToV2Cmd) initiateATPWorkUnits(ctx context.Context) error {
	// If we are inside of an AL run then begin building up the WU tree.
	// If the current run is an AL run then pull the ATP details out of the
	// request arguments.
	var parentWUID, invocationID string
	var isAlRun bool

	// CTPv2 request parsing
	if cmd.CtpV2Request != nil && len(cmd.CtpV2Request.GetRequests()) > 0 {
		parentWUID, invocationID = getATPDeps(cmd.CtpV2Request.GetRequests())
		isAlRun = checkIsALRun(cmd.CtpV2Request.GetRequests())
	} else {
		// CTPv1 request parsing.
		for _, req := range cmd.CtpV2RequestMap {
			if parentWUID != "" && invocationID != "" {
				break
			}
			if !isAlRun {
				isAlRun = checkIsALRun([]*api.CTPRequest{req})
			}
			parentWUID, invocationID = getATPDeps([]*api.CTPRequest{req})
		}
	}

	if parentWUID != "" && invocationID != "" {
		// Generate the top of the tree node to begin the ATP WU tree.
		top, err := androidapi.NewWorkUnitNode(ctx, parentWUID, invocationID, androidapi.WULayerTestJob, nil, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
		if err != nil {
			return err
		}
		// Save the top level WU so the Async runs can point back to the same parent run.
		cmd.AlStateInfo.Top = top
		logging.Infof(ctx, "TOP Node %s: %+v\n", top.GetWorkUnit().Id, top)
		logging.Infof(ctx, "parentWUID: %s\tinvocationID: %s\n", parentWUID, invocationID)
	} else if isAlRun {
		// If we are in an AL run but no ATP information was provided then
		// generate the invocation details in the during the suite run.
		logging.Infof(ctx, "In AL run but no ATP details provided, generate invocation at runtime.")
		cmd.AlStateInfo.GenerateInvocation = true
		cmd.AlStateInfo.WorkUnitsOnly = true
	}

	return nil
}

// Execute executes the command.
func (cmd *TranslateV1ToV2Cmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Translate v1 to v2 request (if required)")
	defer func() { step.End(err) }()

	// exit if v2 is already set
	if cmd.CtpV2Request != nil && len(cmd.CtpV2Request.GetRequests()) > 0 {
		step.SetSummaryMarkdown("V2 request already set so skipping translation...")

		// populate reqs
		for _, ctpReq := range cmd.CtpV2Request.GetRequests() {
			// do ATP msg to ctp request translation
			if ctpReq.GetEncodedAtpTestJobMsg() != "" {
				cmd.AlStateInfo.IsAlRun = true
				// if atp encoded test job msg is present, then decode it & construct CTP req from it
				err = cmd.constructCtpReqFromEncodedTestJobMsg(ctx, ctpReq)
				if err != nil {
					logging.Infof(ctx, "err while constructing ctp req from encoded atp test job msg: %s", err.Error())
					return err
				}
			}
		}

		return cmd.initiateATPWorkUnits(ctx)
	}
	common.WriteAnyObjectToStepLog(ctx, step, cmd.CtpV1Requests, "Received CtpV1 Request")
	v1KeysMap := cmd.CreateKeysForEachV1Request()
	common.WriteAnyObjectToStepLog(ctx, step, v1KeysMap, "RequestToBMVTargetKeyMap")
	newCTPV2FromV1, err := commonbuilders.NewCTPV2FromV1(ctx, cmd.CtpV1Requests, cmd.BuildState)
	if err != nil {
		logging.Infof(ctx, "err while constructing newCTPV2FromV1: %s", err.Error())
		return err
	}
	v2RequestMap, requestChainMap, dddTrackerMap := newCTPV2FromV1.BuildRequest()
	common.WriteAnyObjectToStepLog(ctx, step, requestChainMap, "RequestChainMap")
	common.WriteAnyObjectToStepLog(ctx, step, dddTrackerMap, "DddTrackerMap")
	cmd.CtpV2RequestMap = v2RequestMap // will be used to propagate the request key to each invocation
	cmd.DddTrackerMap = dddTrackerMap  // will be used to process test results differently in summarize step

	finalMap := cmd.CreateKeyToBMVTargetChain(v1KeysMap, requestChainMap)
	common.WriteAnyObjectToStepLog(ctx, step, finalMap, "FinalMap")
	cmd.RequestToTargetChainMap = finalMap
	step.SetSummaryMarkdown("Translation succeeded")
	common.WriteAnyObjectToStepLog(ctx, step, cmd.CtpV2RequestMap, "Translated CtpV2 Request Map")

	err = cmd.initiateATPWorkUnits(ctx)

	return err
}

func (cmd *TranslateV1ToV2Cmd) CreateKeyToBMVTargetChain(v1KeysMap map[string]string, requestChainMap map[string][]string) map[string]map[string]string {
	finalMap := map[string]map[string]string{}
	for key, chainedKeys := range requestChainMap {
		bmvToKeyMap := map[string]string{}
		for _, chainedKey := range chainedKeys {
			bmvToKeyMap[v1KeysMap[chainedKey]] = chainedKey
		}
		finalMap[key] = bmvToKeyMap
	}
	return finalMap
}

func (cmd *TranslateV1ToV2Cmd) CreateKeysForEachV1Request() map[string]string {
	if len(cmd.CtpV1Requests) == 0 {
		return nil
	}
	reqToTargetMap := map[string]string{}
	for reqName, req := range cmd.CtpV1Requests {
		// At this point, there should be one target for each request.
		reqToTargetMap[reqName] = createBoardModelVariantKeyForRequest(req)
	}

	return reqToTargetMap
}

func createBoardModelVariantKeyForRequest(req *test_platform.Request) string {
	board := req.GetParams().GetSoftwareAttributes().GetBuildTarget().GetName()
	model := req.GetParams().GetHardwareAttributes().GetModel()
	variant := commonbuilders.GetVariant(req.GetParams().GetSoftwareDependencies())

	return common.ConstructKey(board, model, variant)
}

func (cmd *TranslateV1ToV2Cmd) constructCtpReqFromEncodedTestJobMsg(ctx context.Context, ctpReq *api.CTPRequest) error {
	var err error
	step, ctx := build.StartStep(ctx, "Ctp Req From TestJobMsg")
	defer func() { step.End(err) }()
	common.WriteStringToStepLog(ctx, step, ctpReq.GetEncodedAtpTestJobMsg(), "received encoded atp test job msg")

	// Decode the Base64 string
	testJobMsg, err := common.DecodeTestJobMsg(ctx, ctpReq.GetEncodedAtpTestJobMsg())
	if err != nil {
		return err
	}
	logging.Infof(ctx, "successfully decoded test job msg!")
	common.WriteAnyObjectToStepLog(ctx, step, testJobMsg, "decoded atp test job msg")

	cmd.AlStateInfo.BuildID = testJobMsg.Build.BuildId

	// populate the fields from received atp test job msg
	err = populateCtpRequest(ctx, ctpReq, testJobMsg, cmd.BuildState)
	if err != nil {
		step.SetSummaryMarkdown(err.Error())
		return errors.Fmt("err while populating ctp request from testJobMsg: %s: %w", err.Error(), err)
	}
	common.WriteProtoToStepLog(ctx, step, ctpReq, "populated_ctp_req")

	return nil
}

func getQsAccountFromArgs(testJobMsg *common.TestJobMessage) (string, error) {
	if testJobMsg.Test != nil {
		for _, arg := range testJobMsg.Test.Args {
			if arg.Key == "qs_account" {
				// qs_account should have exactly one value.
				if len(arg.Values) != 1 {
					return "", fmt.Errorf("exactly one value is expected for qs_account, found %d", len(arg.Values))
				}
				return arg.Values[0], nil
			}
		}
	}
	return "", nil
}

func populateCtpRequest(ctx context.Context, ctpReq *api.CTPRequest, testJobMsg *common.TestJobMessage, buildState *build.State) error {
	var err error
	triggerType := getTriggerType(testJobMsg)
	ctpReq.SuiteRequest, err = buildSuiteRequest(ctx, testJobMsg, buildState)
	if err != nil {
		return errors.Fmt("build suite request err: %s: %w", err.Error(), err)
	}
	ctpReq.GroupedScheduleTargets, err = buildScheduleTargets(ctx, testJobMsg, buildState)
	if err != nil {
		return errors.Fmt("build schedule targets err: %s: %w", err.Error(), err)
	}
	ctpReq.Pool = getSchedulingPool(testJobMsg)
	if ctpReq.Pool == "" {
		// Default to dut_pool_quota
		ctpReq.Pool = common.DefaultQuotaPool
	}
	ctpReq.SchedulerInfo, err = buildSchedulerInfo(testJobMsg, ctpReq.Pool, triggerType)
	if err != nil {
		return errors.Fmt("build scheduler info err: %s: %w", err.Error(), err)
	}
	ctpReq.KarbonFilters = getKarbonFilters(testJobMsg)
	ctpReq.RunDynamic = true
	variantCategory, err := getVariantCategoryFromArgs(testJobMsg)
	if err != nil {
		return errors.Fmt("variant category info err: %s: %w", err.Error(), err)
	}
	// Only generate DDDInfo for the request if variant_category exists in testJobMsg
	if variantCategory != "" {
		ctpReq.DddInfo = &api.DDDInfo{VariantCategory: variantCategory}
	}

	return nil
}

func buildSuiteRequest(ctx context.Context, testJobMsg *common.TestJobMessage, buildState *build.State) (*api.SuiteRequest, error) {
	// Default values
	suiteName := "adhoc"
	testCaseTagCriteria := &api.TestSuite_TestCaseTagCriteria{}
	totalShards := 0
	retryCount := int64(-1)
	maxDuration := &durationpb.Duration{Seconds: 40 * 3600}
	maxInShard := 10
	dddSuite := false
	testType := common.OSTestType // default to OS type testing if not provided by ATP
	plan := ""
	testArgs := ""
	skipProvisioning := false
	useSignedImage := false
	driverArgsExcludeList := []string{"noskip_provisioning", "nouse_signed_image", "qs_account", "karbon_filter_binary_args", "karbon_filter_binary_names", "multi_dut_secondary_boards", "multi_dut_secondary_models", "multi_dut_secondary_build_targets"}

	executionMetadata := &api.ExecutionMetadata{}
	if testJobMsg.Test != nil {
		if testJobMsg.Test.Name != "" {
			suiteName = testJobMsg.Test.Name
		}

		for _, arg := range testJobMsg.Test.Args {
			if arg.Key == "tag_include_list" {
				testCaseTagCriteria.Tags = append(testCaseTagCriteria.Tags, arg.Values...)
			} else if arg.Key == "tag_exclude_list" {
				testCaseTagCriteria.TagExcludes = append(testCaseTagCriteria.TagExcludes, arg.Values...)
			} else if arg.Key == "test_names_include_list" {
				testCaseTagCriteria.TestNames = append(testCaseTagCriteria.TestNames, arg.Values...)
			} else if arg.Key == "test_names_exclude_list" {
				testCaseTagCriteria.TestNameExcludes = append(testCaseTagCriteria.TestNameExcludes, arg.Values...)
			} else if arg.Key == "retry_count" {
				// retry_count should have exactly one value.
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for retry_count, found %d", len(arg.Values))
				}
				var err error
				retryCount, err = strconv.ParseInt(arg.Values[0], 10, 64)
				if err != nil {
					return nil, err
				}

				if retryCount > int64(maxRetries) {
					retryCount = maxRetries
				}
			} else if arg.Key == "max_in_shard" {
				// max_in_shard should have exactly one value.
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for max_in_shard, found %d", len(arg.Values))
				}
				maxInShard, _ = strconv.Atoi(arg.Values[0])
			} else if arg.Key == "test-type" {
				// test-type should have exactly one value.
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for test-type, found %d", len(arg.Values))
				}
				testType = common.TestType(arg.Values[0])
				executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "test-type", Value: arg.Values[0]})
			} else if arg.Key == "plan" {
				// plan should have exactly one value.
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for plan, found %d", len(arg.Values))
				}
				plan = arg.Values[0]
				executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "plan", Value: plan})
			} else if arg.Key == "test_args" {
				testArgs = arg.Values[0]
			} else if arg.Key == "timeout_minutes" {
				// timeout_minutes should have exactly one value.
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for timeout_minutes, found %d", len(arg.Values))
				}
				timeoutMinutes, err := strconv.ParseInt(arg.Values[0], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid value for timeout_minutes: %w", err)
				}
				maxDuration = &durationpb.Duration{Seconds: timeoutMinutes * 60}
			} else if arg.Key == "use_signed_image" {
				// The key being present means the boolean is considered true,
				// otherwise defaults to false.
				useSignedImage = true
			} else if arg.Key == "skip_provisioning" {
				// The key being present means the boolean is considered true, otherwise defaults to false.
				skipProvisioning = true
			} else if arg.Key == "variant_category" {
				if len(arg.Values) != 1 {
					return nil, fmt.Errorf("exactly one value is expected for variant_category, found %d", len(arg.Values))
				}
				variantCategory := arg.Values[0]
				if variantCategory != "" {
					dddSuite = true
				}
			} else {
				// Check for args with empty values
				if arg.Values == nil {
					executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: fmt.Sprintf("driverArg:%s", strings.TrimSpace(arg.Key)), Value: ""})
				}
				for _, value := range arg.Values {
					// add each value separately since we don't wanna enforce any parsing rule for downstream
					if arg.Key == "exclude_filters" {
						executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "cts-params", Value: excludeFormatting(value)})
						continue
					} else if slices.Contains(common.KnownTestArgsToExecutionMetadata, arg.Key) {
						executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: arg.Key, Value: value})
						continue
					}
					if slices.Contains(driverArgsExcludeList, arg.Key) {
						// Certain args should be ignored (rather than parsed as driverArgs by default), see b/445572208.
						continue
					}
					// directly plumb through any other args
					otherArg := &api.Arg{
						Flag:  fmt.Sprintf("driverArg:%s", strings.TrimSpace(arg.Key)),
						Value: strings.TrimSpace(value),
					}
					executionMetadata.Args = append(executionMetadata.Args, otherArg)
				}
			}
		}

		totalShards = int(testJobMsg.Test.Shards)

		// If retry count is still the default -1 use runCount.
		if retryCount <= 0 {
			retryCount = int64(testJobMsg.Test.RunCount) - 1 // RunCount represents total count
		}

	}

	// we want dev and staging tests to pick up latest prod build (through al filter) and hence not providing these intentionally
	if common.IsProd(buildState.Build().GetBuilder()) {
		switch testType {
		case common.KernelTestType:
			// For kernel test configs, primary build is kernel build. extraBuild[0] is OS and extraBuild[1] is testSuites.
			populateKernelBuildInfo(testJobMsg.Build, executionMetadata)
			if len(testJobMsg.ExtraBuilds) == 2 { // For kernel tests we expect exactly 2 extra builds
				populatePrimaryBuildInfo(testJobMsg.ExtraBuilds[0], executionMetadata)
				populateExtraBuildInfo(testJobMsg.ExtraBuilds[1], executionMetadata)
			} else {
				return nil, fmt.Errorf("for %s test-type, exactly 2 extra builds are expected, found %d", testType, len(testJobMsg.ExtraBuilds))
			}
		case common.OSTestType:
			// For OS test configs, primary build is OS, extraBuild[0] is testSuites.
			populatePrimaryBuildInfo(testJobMsg.Build, executionMetadata)
			if len(testJobMsg.ExtraBuilds) > 0 { // For OS tests we expect at least 1 extra build
				populateExtraBuildInfo(testJobMsg.ExtraBuilds[0], executionMetadata)
			} else {
				return nil, fmt.Errorf("for %s test-type, at least 1 extra build is expected, found %d", testType, len(testJobMsg.ExtraBuilds))
			}
		}
	}

	// add ants info
	antsInvID, antsWuID := populateAntsInfo(testJobMsg, executionMetadata, buildState)

	// pass usedSignedImage flag into the executionMetadata
	executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "useSignedImage", Value: fmt.Sprintf("%t", useSignedImage)})

	// Validations
	if antsInvID == "" {
		return nil, fmt.Errorf("no ants invocation id found")
	}
	if antsWuID == "" {
		return nil, fmt.Errorf("no ants workunit id found")
	}

	if !testCaseTagCriteria.ProtoReflect().IsValid() {
		return nil, fmt.Errorf("no test case tag criteria found")
	}

	testSuite := &api.TestSuite{
		Name:              suiteName,
		Spec:              &api.TestSuite_TestCaseTagCriteria_{TestCaseTagCriteria: testCaseTagCriteria},
		ExecutionMetadata: executionMetadata,
		TotalShards:       int64(totalShards)}

	return &api.SuiteRequest{
		SuiteRequest:    &api.SuiteRequest_TestSuite{TestSuite: testSuite},
		TestArgs:        testArgs,
		MaximumDuration: maxDuration,
		MaxInShard:      int64(maxInShard),
		DddSuite:        dddSuite,
		RetryCount:      retryCount,
		SkipProvision:   skipProvisioning}, nil
}

func populatePrimaryBuildInfo(build *common.BuildMessage, executionMetadata *api.ExecutionMetadata) {
	if build == nil {
		return
	}

	localExecMetadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "branch", Value: build.Branch},
			{Flag: "build_flavor", Value: build.BuildTarget}, // Use buildTarget as buildFlavor since buildFlavor sometimes can hold incorrectly formatted value (context: b/379696736)
			{Flag: "build_id", Value: build.BuildId},
			{Flag: "build_target", Value: build.BuildTarget},
			{Flag: "build_type", Value: build.BuildType},
		},
	}

	executionMetadata.Args = append(executionMetadata.Args, localExecMetadata.Args...)
}

func populateExtraBuildInfo(extraBuild *common.BuildMessage, executionMetadata *api.ExecutionMetadata) {
	if extraBuild == nil {
		return
	}

	localExecMetadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "extra_branch", Value: extraBuild.Branch},
			{Flag: "extra_build_flavor", Value: extraBuild.BuildTarget}, // Use buildTarget as buildFlavor since buildFlavor sometimes can hold incorrectly formatted value (context: b/379696736)
			{Flag: "extra_build", Value: extraBuild.BuildId},
			{Flag: "extra_target", Value: extraBuild.BuildTarget},
			{Flag: "extra_build_type", Value: extraBuild.BuildType},
		},
	}

	executionMetadata.Args = append(executionMetadata.Args, localExecMetadata.Args...)
}

func populateKernelBuildInfo(kernelBuild *common.BuildMessage, executionMetadata *api.ExecutionMetadata) {
	if kernelBuild == nil {
		return
	}

	localExecMetadata := &api.ExecutionMetadata{
		Args: []*api.Arg{
			{Flag: "kernel_branch", Value: kernelBuild.Branch},
			{Flag: "kernel_build_flavor", Value: kernelBuild.BuildTarget}, // Use buildTarget as buildFlavor since buildFlavor sometimes can hold incorrectly formatted value (context: b/379696736)
			{Flag: "kernel_build", Value: kernelBuild.BuildId},
			{Flag: "kernel_target", Value: kernelBuild.BuildTarget},
			{Flag: "kernel_build_type", Value: kernelBuild.BuildType},
		},
	}

	executionMetadata.Args = append(executionMetadata.Args, localExecMetadata.Args...)
}

func populateAntsInfo(testJobMsg *common.TestJobMessage, executionMetadata *api.ExecutionMetadata, buildState *build.State) (string, string) {
	antsInvID := ""
	antsWuID := ""
	for _, data := range testJobMsg.PluginData {
		if data.Key == "ants_invocation_id" {
			if len(data.Values) != 0 && data.Values[0] != "" {
				antsInvID = data.Values[0]
				executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "ants_invocation_id", Value: antsInvID})
			}
		} else if data.Key == "ants_work_unit_id" {
			if len(data.Values) != 0 && data.Values[0] != "" {
				antsWuID = data.Values[0]
				executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "ants_work_unit_id", Value: antsWuID})
			}
		}
	}

	if common.IsProd(buildState.Build().GetBuilder()) {
		for _, option := range testJobMsg.RunnerOptions {
			if option.Key == "build_environment" {
				if len(option.Values) != 0 && option.Values[0] != "" {
					executionMetadata.Args = append(executionMetadata.Args, &api.Arg{Flag: "android-build-environment", Value: option.Values[0]})
				}
			}
		}
	}

	return antsInvID, antsWuID
}

func excludeFormatting(exclude string) string {
	return fmt.Sprintf("--compatibility:exclude-filter,\"%s\"", exclude)
}

func buildScheduleTargets(ctx context.Context, testJobMsg *common.TestJobMessage, buildState *build.State) ([]*api.GroupedScheduleTargets, error) {
	primaryBoard := ""
	multiDutSecondaryBoards := []string{}
	multiDutSecondaryModels := []string{}
	multiDutSecondaryBuildTargets := []string{}
	multiDutSecondaryBuilds := []*common.BuildMessage{}
	models := []string{}
	oneOfModelsList := []string{}
	swarmingDims := []string{}

	// build related
	buildID := ""
	buildTarget := ""
	buildType := "ATP"

	if testJobMsg.TestBench != nil {
		for _, attr := range testJobMsg.TestBench.Attributes {
			kv := strings.Split(attr, "=")
			if len(kv) == 2 { // needs to be exactly 2
				key := kv[0]
				value := kv[1]
				if value != "" {
					if key == "models" {
						models = append(models, value)
					} else if key == "swarming_dimensions" {
						swarmingDims = append(swarmingDims, value)
					} else if key == "oneof_models" {
						oneOfModelsList = append(oneOfModelsList, value)
					}
				}
			}
		}

		primaryBoard = testJobMsg.TestBench.RunTarget
	}

	if testJobMsg.Test != nil {
		for _, arg := range testJobMsg.Test.Args {
			if arg.Key == "multi_dut_secondary_boards" {
				multiDutSecondaryBoards = append(multiDutSecondaryBoards, arg.Values[0])
			} else if arg.Key == "multi_dut_secondary_models" {
				multiDutSecondaryModels = append(multiDutSecondaryModels, arg.Values[0])
			} else if arg.Key == "multi_dut_secondary_build_targets" {
				multiDutSecondaryBuildTargets = append(multiDutSecondaryBuildTargets, arg.Values[0])
			}
		}
	}

	if testJobMsg.Build != nil {
		buildID = testJobMsg.Build.BuildId
		buildTarget = testJobMsg.Build.BuildTarget
		buildType = testJobMsg.Build.BuildType
	}

	// Validations
	if len(multiDutSecondaryModels) > 0 && len(multiDutSecondaryBoards) == 0 {
		return nil, fmt.Errorf("secondary models provided without secondary boards")
	}
	if len(multiDutSecondaryModels) > 0 && len(multiDutSecondaryModels) != len(multiDutSecondaryBoards) {
		return nil, fmt.Errorf("secondary models and boards must be the same length")
	}
	if len(multiDutSecondaryBoards) > 0 && len(multiDutSecondaryBoards) != len(multiDutSecondaryBuildTargets) {
		return nil, fmt.Errorf("every board must have an associated build target in order to match to the extra build entry")
	}

	if len(multiDutSecondaryBuildTargets) > 0 {
		// Received ExtraBuilds is de-duped before being passed to CTP. Therefore, use the list of build target's to
		// identify relevant extra builds and add them to multiDutSecondaryBuilds. There should be one multiDutSecondaryBuild
		// per secondary board/model.
		for _, secondary_build_target := range multiDutSecondaryBuildTargets {
			foundMatch := false
			for _, extra_build := range testJobMsg.ExtraBuilds[1:] {
				if extra_build.BuildTarget == secondary_build_target {
					multiDutSecondaryBuilds = append(multiDutSecondaryBuilds, extra_build)
					foundMatch = true
					break
				}
			}
			if !foundMatch {
				return nil, fmt.Errorf("no matching build found for secondary build target: %s", secondary_build_target)
			}
		}
		logging.Infof(ctx, "Extra Builds Received: %v", testJobMsg.ExtraBuilds)
		logging.Infof(ctx, "Multi Dut Secondary Boards: %v", multiDutSecondaryBoards)
		logging.Infof(ctx, "Multi Dut Secondary Models: %v", multiDutSecondaryModels)
		logging.Infof(ctx, "Multi Dut Secondary Build Targets: %v", multiDutSecondaryBuildTargets)
		logging.Infof(ctx, "Populated Multi Dut Secondary Builds: %v", multiDutSecondaryBuilds)
	}

	if primaryBoard == "" {
		return nil, fmt.Errorf("no board info found")
	}
	if buildID == "" {
		return nil, fmt.Errorf("no buildid found")
	}
	if buildTarget == "" {
		return nil, fmt.Errorf("no buildTarget found")
	}

	// Default values
	if len(swarmingDims) == 0 {
		swarmingDims = []string{"label-servo_state:WORKING", "label-servo_usb_state:NORMAL"}
	}

	// Models takes priority. If models list isn't empty, use it.
	// so, force make oneOfModelsList empty.
	if len(models) > 0 {
		oneOfModelsList = []string{}
	}

	// If both models and oneOfModelsList is empty, then just schedule on the board.
	if len(models) == 0 && len(oneOfModelsList) == 0 {
		// add empty models so that request with board moves forward
		models = append(models, "")
	}

	isStaging := common.IsStaging(buildState.Build().GetBuilder())

	groupedScheduleTargetsList := buildGroupedScheduleTargetsList(models, oneOfModelsList, primaryBoard, multiDutSecondaryBoards, multiDutSecondaryModels, swarmingDims, buildType, getInstallPath(isStaging, buildID, buildTarget, primaryBoard), multiDutSecondaryBuilds, isStaging)
	return groupedScheduleTargetsList, nil
}

func buildGroupedScheduleTargetsList(models []string, oneOfModelsList []string, primaryBoard string, multiDutSecondaryBoards []string, multiDutSecondaryModels []string, swarmingDims []string, buildType string, installPath string, multiDutSecondaryBuilds []*common.BuildMessage, isStaging bool) []*api.GroupedScheduleTargets {
	var groupedScheduleTargetsList []*api.GroupedScheduleTargets

	// swTarget is same for all models
	swTarget := &api.SWTarget{SwTarget: &api.SWTarget_LegacySw{LegacySw: &api.LegacySW{Build: buildType, GcsPath: installPath}}}

	isMultiDut := len(multiDutSecondaryBoards) > 0

	for _, model := range models {
		primaryTarget := getTarget(primaryBoard, model, swarmingDims, swTarget)
		if isMultiDut {
			scheduleTargets := buildMultiDutScheduleTargets(primaryTarget, multiDutSecondaryBoards, multiDutSecondaryModels, multiDutSecondaryBuilds, swarmingDims, isStaging)
			for _, st := range scheduleTargets {
				groupedScheduleTargetsList = append(groupedScheduleTargetsList, &api.GroupedScheduleTargets{GroupedTargets: []*api.ScheduleTargets{st}})
			}
		} else {
			// Single DUT case
			targets := []*api.Targets{primaryTarget}
			groupedScheduleTargetsList = append(groupedScheduleTargetsList, &api.GroupedScheduleTargets{GroupedTargets: []*api.ScheduleTargets{{Targets: targets}}})
		}
	}

	// return if we already have scheduleTargets that we need.
	if len(groupedScheduleTargetsList) > 0 {
		return groupedScheduleTargetsList
	}

	// If models list isn't provided, consider any models list
	// The main difference for the oneOfModels case is that we add all of the ScheduleTargets to a single GroupedScheduleTargets list, so that only a single target gets scheduled among them. (OR relation)
	var scheduleTargetsList []*api.ScheduleTargets
	for _, model := range oneOfModelsList {
		primaryTarget := getTarget(primaryBoard, model, swarmingDims, swTarget)
		if isMultiDut {
			multiDutTargets := buildMultiDutScheduleTargets(primaryTarget, multiDutSecondaryBoards, multiDutSecondaryModels, multiDutSecondaryBuilds, swarmingDims, isStaging)
			scheduleTargetsList = append(scheduleTargetsList, multiDutTargets...)
		} else {
			// Single DUT case
			scheduleTargetsList = append(scheduleTargetsList, &api.ScheduleTargets{Targets: []*api.Targets{primaryTarget}})
		}
	}
	groupedScheduleTargetsList = append(groupedScheduleTargetsList, &api.GroupedScheduleTargets{GroupedTargets: scheduleTargetsList})

	return groupedScheduleTargetsList
}

// buildMultiDutScheduleTargets is a helper function to build multi-DUT schedule targets.
func buildMultiDutScheduleTargets(
	primaryTarget *api.Targets,
	secondaryBoards []string,
	secondaryModels []string,
	multiDutSecondaryBuilds []*common.BuildMessage,
	swarmingDims []string,
	isStaging bool) []*api.ScheduleTargets {

	var scheduleTargetsList []*api.ScheduleTargets
	for idx, board := range secondaryBoards {
		var model string
		if len(secondaryModels) > idx {
			// secondaryModels and secondaryBoards have already been previously validated to be the same length.
			model = secondaryModels[idx]
		}
		secondaryBuild := *multiDutSecondaryBuilds[idx]
		secondaryInstallPath := getInstallPath(isStaging, secondaryBuild.BuildId, secondaryBuild.BuildTarget, board)
		secondarySwTarget := &api.SWTarget{SwTarget: &api.SWTarget_LegacySw{LegacySw: &api.LegacySW{Build: secondaryBuild.BuildType, GcsPath: secondaryInstallPath}}}
		secondaryTarget := getTarget(board, model, swarmingDims, secondarySwTarget)
		targets := []*api.Targets{primaryTarget, secondaryTarget}
		scheduleTargetsList = append(scheduleTargetsList, &api.ScheduleTargets{Targets: targets})
	}
	return scheduleTargetsList
}

func getInstallPath(isStaging bool, buildId string, buildTarget string, board string) string {
	// Do not set AL gcs path for staging
	// so that the filter grabs the latest build from prod
	if isStaging {
		// These are set to avoid validation errors down the line
		// but these won't really be used anywhere
		crosBuild := "brya-release/R131-16063.0.0"
		crosBuildGcsBucket := "chromeos-image-archive"
		return fmt.Sprintf("gs://%s/%s", crosBuildGcsBucket, crosBuild)
	}
	return common.GetABOTAPath(buildId, buildTarget, board)
}

func getTarget(board string, model string, swarmingDims []string, swTarget *api.SWTarget) *api.Targets {
	hwTarget := &api.HWTarget{Target: &api.HWTarget_LegacyHw{LegacyHw: &api.LegacyHW{Board: board, Model: model, SwarmingDimensions: swarmingDims}}}
	return &api.Targets{HwTarget: hwTarget, SwTarget: swTarget}
}

func getDefaultKarbonFilters() []*api.CTPFilter {
	return []*api.CTPFilter{
		{
			ContainerInfo: &api.ContainerInfo{
				Container: &build_api.ContainerImageInfo{
					Name: "al-provision-filter",
				},
			},
		},
		{
			ContainerInfo: &api.ContainerInfo{
				Container: &build_api.ContainerImageInfo{
					Name: "foil-filter",
				},
			},
		},
		{
			ContainerInfo: &api.ContainerInfo{
				Container: &build_api.ContainerImageInfo{
					Name: "test-finder",
				},
			},
		},
		{
			ContainerInfo: &api.ContainerInfo{
				Container: &build_api.ContainerImageInfo{
					Name: "ants-publish-filter",
				},
			},
		},
	}
}

func parseKarbonFilters(testJobMsg *common.TestJobMessage) []*api.CTPFilter {
	var karbonFilterBinaryNames []string
	var karbonFilterBinaryArgs []string
	var filters []*api.CTPFilter

	if testJobMsg.Test != nil {
		for _, arg := range testJobMsg.Test.Args {
			if arg.Key == "karbon_filter_binary_names" {
				karbonFilterBinaryNames = arg.Values
			} else if arg.Key == "karbon_filter_binary_args" {
				karbonFilterBinaryArgs = arg.Values
			}
		}
	}

	for i, binaryName := range karbonFilterBinaryNames {
		var binaryArgs []string
		if i < len(karbonFilterBinaryArgs) && karbonFilterBinaryArgs[i] != "" {
			binaryArgs = strings.Split(karbonFilterBinaryArgs[i], "\\x1f")
		}

		filters = append(filters, &api.CTPFilter{
			ContainerInfo: &api.ContainerInfo{
				Container: &build_api.ContainerImageInfo{
					Name: binaryName,
				},
				BinaryArgs: binaryArgs,
			},
		})
	}

	return filters
}

func getKarbonFilters(testJobMsg *common.TestJobMessage) []*api.CTPFilter {
	defaultFilters := getDefaultKarbonFilters()
	userDefinedFilters := parseKarbonFilters(testJobMsg)
	userDefinedFilterNames := make(map[string]struct{})
	for _, filter := range userDefinedFilters {
		userDefinedFilterNames[filter.GetContainerInfo().GetContainer().GetName()] = struct{}{}
	}

	// Add default filters that are not already defined by the user.
	for _, filter := range defaultFilters {
		if _, ok := userDefinedFilterNames[filter.GetContainerInfo().GetContainer().GetName()]; !ok {
			userDefinedFilters = append(userDefinedFilters, filter)
		}
	}

	return userDefinedFilters
}

func buildSchedulerInfo(testJobMsg *common.TestJobMessage, pool string, triggerType ATPTriggerType) (*api.SchedulerInfo, error) {
	qsAccount, err := getQsAccountFromArgs(testJobMsg)
	if err != nil {
		return nil, err
	}

	// If no qs_account is provided, derive it based on pool and trigger type.
	if qsAccount == "" {
		if pool == common.DefaultQuotaPool {
			// For mainpool, run through Scheduke with QSaccount specified for different priority
			switch triggerType {
			case PresubmitBlocking:
				qsAccount = common.ATPBlockingQuotaAccount
			case PostsubmitBlocking:
				qsAccount = "postsubmit"
			default:
				qsAccount = "unmanaged_p1"
			}
		} else {
			// In non-mainpool, everything runs with highest pri now
			qsAccount = common.ATPBlockingQuotaAccount
		}
	}

	return &api.SchedulerInfo{
		QsAccount: qsAccount,
		Scheduler: api.SchedulerInfo_SCHEDUKE,
	}, nil
}

func getSchedulingPool(testJobMsg *common.TestJobMessage) string {
	pool := ""

	if testJobMsg.TestBench != nil {
		for _, attr := range testJobMsg.TestBench.Attributes {
			kv := strings.Split(attr, "=")
			if len(kv) == 2 { // needs to be exactly 2
				key := kv[0]
				value := kv[1]
				if key == "pool" {
					pool = value
				}
			}
		}
	}

	return pool
}

type ATPTriggerType int

const (
	PresubmitBlocking ATPTriggerType = iota
	PresubmitWarn                    // not used yet
	PostsubmitBlocking
	PostsubmitWarn // not used yet
	Cron
)

func getTriggerType(testJobMsg *common.TestJobMessage) ATPTriggerType {
	// default is cron
	retVal := Cron
	for _, eachVal := range testJobMsg.Context {
		if eachVal.Key == "trigger" {
			if len(eachVal.Values) == 0 {
				return retVal
			}

			// Currently we don't know which is presubmit blocking and which is warning;
			// Considering all presubmit to be blocking for now.
			switch eachVal.Values[0] {
			case "WORK_NODE":
				return PresubmitBlocking
			case "BUILD":
				// this actually means that run was created by build trigger type
				// we still don't know if this was blocking or info/warning
				// Considering all as BVT blocking for now.
				return PostsubmitBlocking
			case "CRON":
				return Cron
			}
		}
	}

	return retVal
}

// NewTranslateV1toV2Cmd returns a new TranslateV1ToV2Cmd
func NewTranslateV1toV2Cmd() *TranslateV1ToV2Cmd {
	abstractCmd := interfaces.NewAbstractCmd(TranslateV1toV2RequestType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &TranslateV1ToV2Cmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}

func getVariantCategoryFromArgs(testJobMsg *common.TestJobMessage) (string, error) {
	if testJobMsg.Test != nil {
		for _, arg := range testJobMsg.Test.Args {
			if arg.Key == "variant_category" {
				// variant_category should have exactly one value.
				if len(arg.Values) != 1 {
					return "", fmt.Errorf("exactly one value is expected for variant_category, found %d", len(arg.Values))
				}
				return arg.Values[0], nil
			}
		}
	}
	return "", nil
}
