// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc_services

import (
	"context"
	"fmt"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/satlab/common/run"
	"go.chromium.org/infra/cros/satlab/common/site"
)

func (s *SatlabRpcServiceServer) Run(ctx context.Context, in *pb.RunRequest) (*pb.RunResponse, error) {

	suite := ""
	test := ""
	args := ""
	plan := ""

	switch v := in.GetTask().(type) {
	case *pb.RunRequest_Suite_:
		suite = v.Suite.GetName()
	case *pb.RunRequest_Test_:
		test = v.Test.GetName()
		args = v.Test.GetArgs()
	case *pb.RunRequest_Plan:
		plan = v.Plan.GetName()
	default:
		return nil, fmt.Errorf("unsupport case :%v", v)
	}

	if err := validate(in); err != nil {
		return nil, err
	}

	r := &run.Run{
		Suite:            suite,
		Tests:            []string{test},
		TestArgs:         args,
		Testplan:         plan,
		Model:            in.GetModel(),
		Board:            in.GetBoard(),
		Milestone:        in.GetMilestone(),
		Build:            in.GetBuild(),
		Pool:             in.GetPool(),
		AddedDims:        parseDims(in.GetDims()),
		TimeoutMins:      site.MaxIshCTPTimeoutMins,
		Local:            true,
		CFT:              in.GetSettings().GetCft(),
		TRV2:             in.GetSettings().GetTrv2(),
		UploadToCpcon:    in.GetSettings().GetUploadToCpcon(),
		TagIncludes:      in.GetTagIncludes(),
		TagExcludes:      in.GetTagExcludes(),
		TestNameIncludes: in.GetTestNameIncludes(),
		TestNameExcludes: in.GetTestNameExcludes(),
		Desktop:          in.GetOs() == "android",
		TargetType:       in.GetTargetType(),
		MaxInShard:       in.GetSettings().GetMaxInShard(),
	}
	logging.Infof(ctx, "trigger a job: %v", r)
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		logging.Errorf(ctx, "gRPC Service error: triggering a job: %v", err)
		return nil, err
	}
	return &pb.RunResponse{Link: buildLink}, nil
}

func validate(in *pb.RunRequest) error {
	if in.GetOs() != "android" && in.GetOs() != "chromeos" {
		return fmt.Errorf("un-support OS type: %v", in.GetOs())
	}

	if in.GetBoard() == "" {
		return fmt.Errorf("board can't be empty")
	}

	if in.GetPool() == "" {
		return fmt.Errorf("pool can't be empty")
	}

	if in.GetBuild() == "" {
		return fmt.Errorf("build can't be empty")
	}

	if in.GetOs() == "android" {
		if in.GetTargetType() == "" {
			return fmt.Errorf("target type can't be empty")
		}
	} else if in.GetOs() == "chromeos" {
		if in.GetModel() == "" {
			return fmt.Errorf("model can't be empty")
		}

		if in.GetMilestone() == "" {
			return fmt.Errorf("milestone can't be empty")
		}

	}

	return nil
}
