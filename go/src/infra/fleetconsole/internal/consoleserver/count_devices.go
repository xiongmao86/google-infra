// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

func (frontend *FleetConsoleFrontend) CountDevices(ctx context.Context, req *fleetconsolerpc.CountDevicesRequest) (_ *fleetconsolerpc.CountDevicesResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	switch req.Platform {
	case fleetconsolerpc.Platform_UNSPECIFIED, fleetconsolerpc.Platform_CHROMEOS:
		return countDevicesChromeOS(ctx, frontend.cloudProject, req)
	case fleetconsolerpc.Platform_ANDROID:
		if frontend.IsProdEnvironment() {
			return nil, errors.Fmt("Invalid platform: %s", req.Platform.String())
		}

		return countDevicesAndroid(ctx, req)
	default:
		return nil, errors.Fmt("Invalid platform: %s", req.Platform.String())
	}
}

func countDevicesChromeOS(ctx context.Context, cloudProject string, req *fleetconsolerpc.CountDevicesRequest) (_ *fleetconsolerpc.CountDevicesResponse, err error) {
	realms, err := devicesdb.GetUserRealms(ctx, cloudProject)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, grpcutil.CanceledTag.Apply(errors.Fmt("failed to fetch user realms: %w", err))
		}

		logging.Errorf(ctx, "failed to fetch user realms: %s", err)
		return nil, err
	}

	result, err := devicesdb.CountDevices(ctx, sqldb.MustGetDB(ctx), req.GetFilter(), realms)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, grpcutil.CanceledTag.Apply(errors.Fmt("failed to count devices: %w", err))
		}

		logging.Errorf(ctx, "failed to count devices: %s", err)
		return nil, err
	}

	return result, nil
}

func countDevicesAndroid(ctx context.Context, req *fleetconsolerpc.CountDevicesRequest) (_ *fleetconsolerpc.CountDevicesResponse, err error) {
	qBuilder, err := queryutils.NewQueryBuilder(androiddevicedb.AndroidDevicesTable).
		WithCustomSelectClause(
			queryutils.CountAll(nil),

			queryutils.CountIf("LOWER(state)", nil).Equals("idle"),
			queryutils.CountIf("LOWER(state)", nil).Equals("busy"),
			queryutils.CountIf("LOWER(state)", nil).Equals("dying"),
			queryutils.CountIf("LOWER(state)", nil).Equals("prepping"),
			queryutils.CountIf("LOWER(state)", nil).Equals("missing"),
		).WithFromClause().WithWhereClause(req.Filter, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	q, err := qBuilder.Build(nil)
	if err != nil {
		logging.Errorf(ctx, "failed to construct the query: %s", err)
		return nil, err
	}

	var result fleetconsolerpc.AndroidCount
	err = sqldb.MustGetDB(ctx).QueryRowContext(ctx, q.Statement, q.Parameters...).Scan(
		&result.TotalDevices,
		&result.IdleDevices,
		&result.BusyDevices,
		&result.DyingDevices,
		&result.PreppingDevices,
		&result.MissingDevices,
	)
	if err != nil {
		logging.Errorf(ctx, "failed to execute the query: %s", err)
		return nil, err
	}

	return &fleetconsolerpc.CountDevicesResponse{
		Count: &fleetconsolerpc.CountDevicesResponse_AndroidCount{
			AndroidCount: &result,
		},
	}, nil
}
