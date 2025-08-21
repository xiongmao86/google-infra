// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc_services

import (
	"context"
	"fmt"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/satlab/common/services/android_services"
	"go.chromium.org/infra/cros/satlab/common/utils/collection"
)

const MaxBuilds = 10

// ListAndroidBuilds retrieves intersecting Android build IDs for specific targets and branching criteria.
func (s *SatlabRpcServiceServer) ListAndroidBuilds(ctx context.Context, in *pb.ListAndroidBuildsRequest) (*pb.ListAndroidBuildsResponse, error) {
	rt := &android_services.PartnerType{}

	branch := in.GetBranch()
	if branch == "" {
		branch = fmt.Sprintf("partner-%s-temp-main-throttled-fs", in.GetBoard())
	}

	req := androidapi.BuildGetRequest{
		Branch:             branch,
		BuildAttemptStatus: "complete",
		BuildType:          "submitted",
		MaxResults:         "100",
		SortingType:        "creationTimestamp",
		Successful:         "true",
		TargetType:         in.GetTargets(),
	}

	logging.Infof(ctx, "calling `list_builds` for android desktop request: %v", req)

	buildApi := androidapi.AndroidBuildFactory()
	resp, err := buildApi.ListBuilds(rt, req)
	if err != nil {
		return nil, err
	}

	temp := make(map[string][]string)
	for _, item := range resp.Builds {
		for _, target := range in.GetTargets() {
			if item.Target.Target == target {
				temp[target] = append(temp[target], item.BuildID)
			}
		}
	}

	var res []string
	for _, v := range temp {
		if len(res) == 0 {
			res = v
		} else {
			res = collection.Intersection(res, v)
		}
	}

	if len(res) > MaxBuilds {
		res = res[:MaxBuilds]
	}

	return &pb.ListAndroidBuildsResponse{Builds: res}, nil
}

// ListAndroidSuites retrieves a filtered list of Android test suite artifacts based on the provided request criteria.
func (s *SatlabRpcServiceServer) ListAndroidSuites(ctx context.Context, in *pb.ListAndroidSuitesRequest) (*pb.ListAndroidSuitesResponse, error) {
	req := android_services.SuiteGetRequest{
		BuildID:    in.GetBuildId(),
		Target:     in.GetTarget(),
		NameRegexp: "-tests_list.zip$",
	}

	resp, err := android_services.ListSuites(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidSuitesResponse{Suites: resp}, nil
}

// ListAndroidBranches retrieves a list of Android branches based on the specified board.
func (s *SatlabRpcServiceServer) ListAndroidBranches(ctx context.Context, in *pb.ListAndroidBranchesRequest) (*pb.ListAndroidBranchesResponse, error) {
	req := android_services.BranchGetRequest{Board: in.GetBoard()}

	resp, err := android_services.ListBranches(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidBranchesResponse{Branches: resp}, nil
}

// ListAndroidTargets retrieves a list of Android build targets for a specified branch using the provided request data.
func (s *SatlabRpcServiceServer) ListAndroidTargets(ctx context.Context, in *pb.ListAndroidTargetsRequest) (*pb.ListAndroidTargetsResponse, error) {
	req := android_services.TargetGetRequest{Branch: in.GetBranch()}

	resp, err := android_services.ListTargets(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidTargetsResponse{Targets: resp}, nil
}

// ListAndroidTestModules retrieves a list of Android test modules based on the requested build ID, target, and suite criteria.
func (s *SatlabRpcServiceServer) ListAndroidTestModules(ctx context.Context, in *pb.ListAndroidTestModulesRequest) (*pb.ListAndroidTestModulesResponse, error) {
	req := android_services.TestModulesGetRequest{BuildID: in.GetBuildId(), Target: in.GetTarget(), Suite: in.GetSuite()}

	resp, err := android_services.ListTestModules(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidTestModulesResponse{Modules: resp}, nil
}

// ValidateAndroidBuild verifies the validity of a specific Android build using the provided branch, targets, and build ID.
func (s *SatlabRpcServiceServer) ValidateAndroidBuild(ctx context.Context, in *pb.ValidateAndroidBuildRequest) (*pb.ValidateAndroidBuildResponse, error) {
	rt := &android_services.PartnerType{}

	branch := in.GetBranch()
	if branch == "" {
		branch = fmt.Sprintf("partner-%s-temp-main-throttled-fs", in.GetBoard())
	}

	req := androidapi.BuildGetRequest{
		Branch:             branch,
		BuildAttemptStatus: "complete",
		BuildType:          "submitted",
		MaxResults:         "100",
		SortingType:        "creationTimestamp",
		Successful:         "true",
		TargetType:         in.GetTargets(),
		BuildID:            in.GetBuild(),
	}

	logging.Infof(ctx, "calling `validate_android_build` for android desktop request: %v", req)

	buildApi := androidapi.AndroidBuildFactory()
	resp, err := buildApi.ListBuilds(rt, req)
	if err != nil {
		return nil, err
	}

	return &pb.ValidateAndroidBuildResponse{
		IsValid: len(resp.Builds) > 0,
	}, nil
}
