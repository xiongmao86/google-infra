// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"sort"
	"testing"

	build_api "go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/config/go/test/api"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

func TestBuildSuiteRequest(t *testing.T) {
	t.Parallel()
	ftt.Run(`TestSuiteRequest`, t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			PluginData: []*common.KeyValuesMessage{
				{Key: "ants_invocation_id", Values: []string{"I123"}},
				{Key: "ants_work_unit_id", Values: []string{"WU123"}},
			},
			ExtraBuilds: []*common.BuildMessage{
				{Branch: "foo"},
			},
			Test: &common.TestConfigMessage{
				Name: "test_suite",
				Args: []*common.KeyValuesMessage{
					{Key: "test_args", Values: []string{"-some-arg"}},
					{Key: "max_in_shard", Values: []string{"50"}},
					{Key: "coverage"},
				},
			},
		}

		suiteReq, err := buildSuiteRequest(context.Background(), testJobMsg, buildState)
		assert.NoErr(t, err)

		assert.Loosely(t, suiteReq.GetTestSuite().GetName(), should.Equal("test_suite"))
		assert.Loosely(t, suiteReq.GetTestArgs(), should.Equal("-some-arg"))
		assert.Loosely(t, suiteReq.GetMaxInShard(), should.Equal(50))

		gotArgs := suiteReq.GetTestSuite().GetExecutionMetadata().GetArgs()
		wantArgs := []*api.Arg{
			{Flag: "driverArg:coverage"},
			{Flag: "extra_branch", Value: "foo"},
			{Flag: "extra_build_flavor"},
			{Flag: "extra_build"},
			{Flag: "extra_target"},
			{Flag: "extra_build_type"},
			{Flag: "ants_invocation_id", Value: "I123"},
			{Flag: "ants_work_unit_id", Value: "WU123"},
			{Flag: "useSignedImage", Value: "false"},
		}
		assert.Loosely(t, gotArgs, should.Match(wantArgs))
	})
}

func TestBuildScheduleTargets_SingleDUT(t *testing.T) {
	t.Parallel()
	ftt.Run("Single DUT", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"models=redrix", "models=volmar", "swarming_dimensions=label-foo:bar"},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
				BuildType:   "ATP",
			},
		}

		targets, err := buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.NoErr(t, err)
		assert.Loosely(t, len(targets), should.Equal(2))

		var modelsFound []string
		for _, targetGroup := range targets {
			assert.Loosely(t, len(targetGroup.GetGroupedTargets()), should.Equal(1))
			scheduledTargets := targetGroup.GetGroupedTargets()[0].GetTargets()
			assert.Loosely(t, len(scheduledTargets), should.Equal(1))
			hwTarget := scheduledTargets[0].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, hwTarget.GetBoard(), should.Equal("brya"))
			modelsFound = append(modelsFound, hwTarget.GetModel())
			assert.Loosely(t, hwTarget.GetSwarmingDimensions(), should.Contain("label-foo:bar"))
		}
		assert.Loosely(t, modelsFound, should.Contain("redrix"))
		assert.Loosely(t, modelsFound, should.Contain("volmar"))
	})

	ftt.Run("Single DUT with OneOfModels", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"oneof_models=redrix", "oneof_models=volmar"},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
				BuildType:   "ATP",
			},
		}

		targets, err := buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.NoErr(t, err)
		// Should be one GroupedScheduleTargets for oneof_models
		assert.Loosely(t, len(targets), should.Equal(1))
		// This group should contain two ScheduleTargets, one for each model.
		groupedTargets := targets[0].GetGroupedTargets()
		assert.Loosely(t, len(groupedTargets), should.Equal(2))

		var modelsFound []string
		for _, target := range groupedTargets {
			scheduledTargets := target.GetTargets()
			assert.Loosely(t, len(scheduledTargets), should.Equal(1))

			primaryHwTarget := scheduledTargets[0].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, primaryHwTarget.GetBoard(), should.Equal("brya"))
			modelsFound = append(modelsFound, primaryHwTarget.GetModel())
		}
		assert.Loosely(t, modelsFound, should.Contain("redrix"))
		assert.Loosely(t, modelsFound, should.Contain("volmar"))
	})
}

func TestBuildScheduleTargets_MultiDUT(t *testing.T) {
	t.Parallel()

	ftt.Run("Multi DUT with multiple models", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"models=lazor", "models=redrix"},
			},
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "multi_dut_secondary_boards", Values: []string{"corsola"}},
					{Key: "multi_dut_secondary_models", Values: []string{"magneton"}},
					{Key: "multi_dut_secondary_build_targets", Values: []string{"corsola-release/R123-12345.0.0"}},
				},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
			},
			ExtraBuilds: []*common.BuildMessage{
				{},
				{
					BuildId:     "67890",
					BuildTarget: "corsola-release/R123-12345.0.0",
					BuildType:   "ATP",
				},
			},
		}

		targets, err := buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.NoErr(t, err)
		assert.Loosely(t, len(targets), should.Equal(2))

		var modelsFound []string
		for _, targetGroup := range targets {
			assert.Loosely(t, len(targetGroup.GetGroupedTargets()), should.Equal(1))
			scheduledTargets := targetGroup.GetGroupedTargets()[0].GetTargets()
			assert.Loosely(t, len(scheduledTargets), should.Equal(2))

			primaryHwTarget := scheduledTargets[0].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, primaryHwTarget.GetBoard(), should.Equal("brya"))
			modelsFound = append(modelsFound, primaryHwTarget.GetModel())

			secondaryHwTarget := scheduledTargets[1].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, secondaryHwTarget.GetBoard(), should.Equal("corsola"))
			assert.Loosely(t, secondaryHwTarget.GetModel(), should.Equal("magneton"))
		}
		assert.Loosely(t, modelsFound, should.Contain("lazor"))
		assert.Loosely(t, modelsFound, should.Contain("redrix"))
	})

	ftt.Run("Multi DUT with OneOfModels", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"oneof_models=modelA", "oneof_models=modelB"},
			},
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "multi_dut_secondary_boards", Values: []string{"corsola"}},
					{Key: "multi_dut_secondary_models", Values: []string{"magneton"}},
					{Key: "multi_dut_secondary_build_targets", Values: []string{"corsola-release/R123-12345.0.0"}},
				},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
			},
			ExtraBuilds: []*common.BuildMessage{
				{},
				{
					BuildId:     "67890",
					BuildTarget: "corsola-release/R123-12345.0.0",
					BuildType:   "ATP",
				},
			},
		}

		targets, err := buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.NoErr(t, err)
		// Should be one GroupedScheduleTargets for oneof_models
		assert.Loosely(t, len(targets), should.Equal(1))
		// This group should contain two ScheduleTargets, one for each model.
		groupedTargets := targets[0].GetGroupedTargets()
		assert.Loosely(t, len(groupedTargets), should.Equal(2))

		var modelsFound []string
		for _, target := range groupedTargets {
			scheduledTargets := target.GetTargets()
			assert.Loosely(t, len(scheduledTargets), should.Equal(2))

			primaryHwTarget := scheduledTargets[0].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, primaryHwTarget.GetBoard(), should.Equal("brya"))
			modelsFound = append(modelsFound, primaryHwTarget.GetModel())

			secondaryHwTarget := scheduledTargets[1].GetHwTarget().GetLegacyHw()
			assert.Loosely(t, secondaryHwTarget.GetBoard(), should.Equal("corsola"))
			assert.Loosely(t, secondaryHwTarget.GetModel(), should.Equal("magneton"))
		}
		assert.Loosely(t, modelsFound, should.Contain("modelA"))
		assert.Loosely(t, modelsFound, should.Contain("modelB"))
	})

	ftt.Run("Fail on secondary models without boards", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"models=lazor"},
			},
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "multi_dut_secondary_models", Values: []string{"magneton"}},
				},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
			},
		}

		_, err = buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.Loosely(t, err, should.ErrLike("secondary models provided without secondary boards"))
	})

	ftt.Run("Fail on mismatched secondary models and boards", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"models=lazor"},
			},
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "multi_dut_secondary_boards", Values: []string{"corsola"}},
					{Key: "multi_dut_secondary_models", Values: []string{"magneton"}},
					{Key: "multi_dut_secondary_models", Values: []string{"extra_model"}},
				},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
			},
		}

		_, err = buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.Loosely(t, err, should.ErrLike("secondary models and boards must be the same length"))
	})

	ftt.Run("Fail on mismatched secondary boards and build targets", t, func(t *ftt.Test) {
		initial := &bbpb.Build{
			Builder: &bbpb.BuilderID{Builder: "test"},
		}
		buildState, _, err := build.Start(context.Background(), initial)
		assert.NoErr(t, err)

		testJobMsg := &common.TestJobMessage{
			TestBench: &common.TestBenchMessage{
				RunTarget:  "brya",
				Attributes: []string{"models=lazor"},
			},
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "multi_dut_secondary_boards", Values: []string{"corsola"}},
					{Key: "multi_dut_secondary_boards", Values: []string{"extra_board"}},
					{Key: "multi_dut_secondary_models", Values: []string{"magneton"}},
					{Key: "multi_dut_secondary_models", Values: []string{"extra_model"}},
					{Key: "multi_dut_secondary_build_targets", Values: []string{"corsola-release/R123-12345.0.0"}},
				},
			},
			Build: &common.BuildMessage{
				BuildId:     "12345",
				BuildTarget: "brya-release/R123-12345.0.0",
			},
		}

		_, err = buildScheduleTargets(context.Background(), testJobMsg, buildState)
		assert.Loosely(t, err, should.ErrLike("every board must have an associated build target in order to match to the extra build entry"))
	})
}

func TestBuildSchedulerInfo(t *testing.T) {
	t.Parallel()
	ftt.Run("Scheduler Info with qs account", t, func(t *ftt.Test) {
		testJobMsg := &common.TestJobMessage{
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "qs_account", Values: []string{"test_account"}},
				},
			},
		}

		info, err := buildSchedulerInfo(testJobMsg, "pool", PresubmitBlocking)
		assert.NoErr(t, err)
		assert.Loosely(t, info.GetQsAccount(), should.Equal("test_account"))
		assert.Loosely(t, info.GetScheduler(), should.Equal(api.SchedulerInfo_SCHEDUKE))
	})

	ftt.Run("Scheduler Info without qs account", t, func(t *ftt.Test) {
		testJobMsg := &common.TestJobMessage{
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{},
			},
		}

		info, err := buildSchedulerInfo(testJobMsg, "pool", PresubmitBlocking)
		assert.NoErr(t, err)
		assert.Loosely(t, info.GetQsAccount(), should.Equal(common.ATPBlockingQuotaAccount))
		assert.Loosely(t, info.GetScheduler(), should.Equal(api.SchedulerInfo_SCHEDUKE))
	})

	ftt.Run("Scheduler Info with default pool", t, func(t *ftt.Test) {
		testJobMsg := &common.TestJobMessage{
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{},
			},
		}

		info, err := buildSchedulerInfo(testJobMsg, common.DefaultQuotaPool, PostsubmitBlocking)
		assert.NoErr(t, err)
		assert.Loosely(t, info.GetQsAccount(), should.Equal("postsubmit"))
		assert.Loosely(t, info.GetScheduler(), should.Equal(api.SchedulerInfo_SCHEDUKE))
	})
}

func TestGetKarbonFilters(t *testing.T) {
	t.Parallel()
	ftt.Run("Karbon Filters", t, func(t *ftt.Test) {
		testJobMsg := &common.TestJobMessage{
			Test: &common.TestConfigMessage{
				Args: []*common.KeyValuesMessage{
					{Key: "karbon_filter_binary_names", Values: []string{"filter1", "filter2"}},
					{Key: "karbon_filter_binary_args", Values: []string{"arg1\\x1farg2", "arg3"}},
				},
			},
		}

		filters := getKarbonFilters(testJobMsg)
		assert.Loosely(t, len(filters), should.Equal(6))

		expectedFilters := []*api.CTPFilter{
			{
				ContainerInfo: &api.ContainerInfo{
					Container: &build_api.ContainerImageInfo{
						Name: "filter1",
					},
					BinaryArgs: []string{"arg1", "arg2"},
				},
			},
			{
				ContainerInfo: &api.ContainerInfo{
					Container: &build_api.ContainerImageInfo{
						Name: "filter2",
					},
					BinaryArgs: []string{"arg3"},
				},
			},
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

		sort.Slice(filters, func(i, j int) bool {
			return filters[i].GetContainerInfo().GetContainer().GetName() < filters[j].GetContainerInfo().GetContainer().GetName()
		})
		sort.Slice(expectedFilters, func(i, j int) bool {
			return expectedFilters[i].GetContainerInfo().GetContainer().GetName() < expectedFilters[j].GetContainerInfo().GetContainer().GetName()
		})

		assert.Loosely(t, filters, should.Resemble(expectedFilters))
	})
}

func TestGetInstallPath(t *testing.T) {
	t.Parallel()
	ftt.Run("Staging environment", t, func(t *ftt.Test) {
		path := getInstallPath(true, "12345", "brya-release/R123-12345.0.0", "brya")
		assert.Loosely(t, path, should.Equal("gs://chromeos-image-archive/brya-release/R131-16063.0.0"))
	})

	ftt.Run("Prod environment", t, func(t *ftt.Test) {
		path := getInstallPath(false, "12345", "brya-release/R123-12345.0.0", "brya")
		assert.Loosely(t, path, should.Equal(common.GetABOTAPath("12345", "brya-release/R123-12345.0.0", "brya")))
	})
}
