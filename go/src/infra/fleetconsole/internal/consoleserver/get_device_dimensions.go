// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

// GetDeviceDimensions returns dimensions of all devices
func (frontend *FleetConsoleFrontend) GetDeviceDimensions(ctx context.Context, req *fleetconsolerpc.GetDeviceDimensionsRequest) (_ *fleetconsolerpc.GetDeviceDimensionsResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()

	var labels map[string]*fleetconsolerpc.LabelValues
	var baseDimensions map[string]*fleetconsolerpc.LabelValues

	switch req.Platform {
	case fleetconsolerpc.Platform_ANDROID:
		labels, err = androiddevicedb.GetLabels(ctx, sqldb.MustGetDB(ctx), nil)
		if err != nil {
			return nil, errors.WrapIf(err, "failed to fetch android labels")
		}
		baseDimensions, err = androiddevicedb.GetBaseDimensions(ctx, sqldb.MustGetDB(ctx), nil)
		if err != nil {
			return nil, errors.WrapIf(err, "failed to fetch android base dimensions")
		}
	case fleetconsolerpc.Platform_CHROMEOS, fleetconsolerpc.Platform_UNSPECIFIED:
		var realms []string
		realms, err = devicesdb.GetUserRealms(ctx, frontend.cloudProject)
		if err != nil {
			return nil, errors.WrapIf(err, "failed to fetch user realms")
		}
		labels, err = chromeosdevicedb.GetLabels(ctx, sqldb.MustGetDB(ctx), realms)
		if err != nil {
			return nil, errors.WrapIf(err, "failed to fetch labels")
		}
		baseDimensions, err = chromeosdevicedb.GetBaseDimensions(ctx, sqldb.MustGetDB(ctx), realms)
		if err != nil {
			return nil, errors.WrapIf(err, "failed to fetch base dimensions")
		}
	default:
		return nil, utils.PlatformNotSupportedError(req.Platform)
	}

	return &fleetconsolerpc.GetDeviceDimensionsResponse{
		BaseDimensions: baseDimensions,
		Labels:         labels,
	}, nil
}
