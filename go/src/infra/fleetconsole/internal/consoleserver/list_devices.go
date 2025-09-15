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
	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

const maxPageSize int = 1000

// ListDevices lists devices from the db.
func (frontend *FleetConsoleFrontend) ListDevices(ctx context.Context, req *fleetconsolerpc.ListDevicesRequest) (_ *fleetconsolerpc.ListDevicesResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()

	offset, err := pageTokenToOffset(req.PageToken, req.Filter, req.OrderBy)
	if err != nil {
		logging.Errorf(ctx, "failed to extract page token: %w", err)
		return nil, err
	}

	pageSize := maxPageSize
	if req.PageSize != 0 {
		pageSize = min(int(req.PageSize), maxPageSize)
	}

	var devices []*fleetconsolerpc.Device
	var hasMoreData bool
	var total int32

	switch req.Platform {
	case fleetconsolerpc.Platform_UNSPECIFIED, fleetconsolerpc.Platform_CHROMEOS:
		realms, err := devicesdb.GetUserRealms(ctx, frontend.cloudProject)
		if err != nil {
			return nil, err
		}

		devices, hasMoreData, err = chromeosdevicedb.List(ctx, sqldb.MustGetDB(ctx), req.Filter, req.OrderBy, offset, pageSize, realms)
		if err != nil {
			return nil, err
		}

		total, err = devicesdb.TotalCount(ctx, sqldb.MustGetDB(ctx), chromeosdevicetable.DevicesTable, req.Filter, realms)
		if err != nil {
			return nil, err
		}

	case fleetconsolerpc.Platform_ANDROID:
		devices, hasMoreData, err = androiddevicedb.List(ctx, sqldb.MustGetDB(ctx), req.Filter, req.OrderBy, offset, pageSize)
		if err != nil {
			return nil, err
		}

		total, err = devicesdb.TotalCount(ctx, sqldb.MustGetDB(ctx), androiddevicedb.AndroidDevicesTable, req.Filter, nil)
		if err != nil {
			return nil, err
		}

	default:
		return nil, errors.WrapIf(err, "Unsupported platoform")
	}

	var nextPageToken string
	if hasMoreData {
		nextPageToken, err = offsetToPageToken(offset+pageSize, req.Filter, req.OrderBy)
		if err != nil {
			logging.Errorf(ctx, "failed to encode next page token: %w", err)
			return nil, err
		}
	}

	return &fleetconsolerpc.ListDevicesResponse{
		Devices:       devices,
		NextPageToken: nextPageToken,
		TotalSize:     total,
	}, nil
}
