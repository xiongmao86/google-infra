// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package acl

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
)

const (
	// Based on the package name and RPC service name in
	// go.chromium.org/infra/unifiedfleet/api/v1/cron/cron.proto
	dumperServiceName = "unifiedfleet.api.v1.cron.Cron"

	// Based on the package name and RPC service name in
	// go.chromium.org/infra/unifiedfleet/api/v1/rpc/fleet.proto
	ufsServiceName = "unifiedfleet.api.v1.rpc.Fleet"
)

// CheckCronAccessInterceptor verifies that the request is from an authorized user for the dumper service.
func CheckCronAccessInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	methodSlice := strings.Split(info.FullMethod, "/")
	serviceName := methodSlice[1]
	rpcName := methodSlice[2]
	// Only check UFS Cron RPCs.
	// LUCI server includes some RPCs that perform their own authentication.
	if serviceName == dumperServiceName {
		// Only we trigger the cron jobs.
		// Distributed fleet temporarily allowed during read realms rollout.
		group := []string{"mdb/chrome-fleet-software-team", "mdb/chromeos-distributed-fleet-platform"}
		if err := checkAccess(ctx, rpcName, group); err != nil {
			return nil, err
		}
	}
	return handler(ctx, req)
}

// CheckAccessInterceptor verifies that the request is from an authorized user for the UFS service.
func CheckAccessInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	methodSlice := strings.Split(info.FullMethod, "/")
	serviceName := methodSlice[1]
	rpcName := methodSlice[2]
	logging.Warningf(ctx, "echoyang info.Server: %v serviceName: %v rpcName: %v", info.Server, serviceName, rpcName)
	// Only check UFS Fleet RPCs.
	// LUCI server includes some RPCs that perform their own authentication.
	if serviceName == ufsServiceName {
		group := Resolve(rpcName)
		if err := checkAccess(ctx, rpcName, group); err != nil {
			return nil, err
		}
	}
	return handler(ctx, req)
}

// CheckAccessWithPath verifies that the requests is from an authorized user for the UFS service.
// Used for non PRPC handlers that are otherwise not captured by the interceptor.
func CheckAccessWithPath(ctx context.Context, rpcName string) error {
	group := Resolve(rpcName)
	return checkAccess(ctx, rpcName, group)
}

// checkAccess verifies that the request is from an authorized user for the given rpc name and group.
func checkAccess(ctx context.Context, rpcName string, group []string) error {
	logging.Debugf(ctx, "Check access for %s", rpcName)
	// Everyone can call the RPC to check fleet test policy
	if rpcName == "CheckFleetTestsPolicy" {
		return nil
	}
	allow, err := auth.IsMember(ctx, group...)
	if err != nil {
		logging.Errorf(ctx, "Check group %q membership failed: %s", group, err.Error())
		return status.Errorf(codes.Internal, "can't check access group membership: %s", err)
	}
	if !allow {
		return status.Errorf(codes.PermissionDenied, "%s is not a member of %s", auth.CurrentIdentity(ctx), group)
	}
	logging.Infof(ctx, "%s is a member of %s", auth.CurrentIdentity(ctx), group)
	return nil
}
