// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"testing"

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
		if err != nil {
			t.Fatalf("build.Start() failed unexpectedly: %v", err)
		}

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

		suiteReq, err := buildSuiteRequest(testJobMsg, buildState)
		assert.NoErr(t, err)

		assert.Loosely(t, suiteReq.GetTestSuite().GetName(), should.Equal("test_suite"))
		assert.Loosely(t, suiteReq.GetTestArgs(), should.Equal("-some-arg"))
		assert.Loosely(t, suiteReq.GetMaxInShard(), should.Equal(50))

		emArgs := suiteReq.GetTestSuite().GetExecutionMetadata().GetArgs()
		want := []*api.Arg{
			{Flag: "driverArg:coverage"},
			{Flag: "extra_branch", Value: "foo"},
			{Flag: "extra_build_flavor"},
			{Flag: "extra_build"},
			{Flag: "extra_target"},
			{Flag: "extra_build_type"},
			{Flag: "ants_invocation_id", Value: "I123"},
			{Flag: "ants_work_unit_id", Value: "WU123"},
		}
		assert.Loosely(t, emArgs, should.Match(want))
	})
}
