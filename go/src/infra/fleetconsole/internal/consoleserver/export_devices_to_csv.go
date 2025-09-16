// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

func (frontend *FleetConsoleFrontend) ExportDevicesToCSV(ctx context.Context, req *fleetconsolerpc.ExportDevicesToCSVRequest) (*fleetconsolerpc.ExportDevicesToCSVResponse, error) {

	realms, err := devicesdb.GetUserRealms(ctx, frontend.cloudProject)
	if err != nil {
		return nil, errors.Fmt("failed to get user realms: %w", err)
	}

	csvData, err := chromeosdevicedb.ExportCSV(ctx, sqldb.MustGetDB(ctx), req.GetColumns(), req.GetFilter(), req.GetOrderBy(), req.GetIds(), realms)
	if err != nil {
		return nil, errors.Fmt("failed to export devices to CSV: %w", err)
	}

	return &fleetconsolerpc.ExportDevicesToCSVResponse{
		CsvData: csvData,
	}, nil

}
