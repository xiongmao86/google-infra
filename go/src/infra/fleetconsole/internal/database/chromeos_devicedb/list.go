// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package chromeosdevicedb

import (
	"context"
	"database/sql"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

func List(ctx context.Context, dbConn *sql.DB, filter, orderby string, offset, pageSize int, cloudProject string) ([]*fleetconsolerpc.Device, bool, error) {
	realms, err := devicesdb.GetUserRealms(ctx, cloudProject)
	if err != nil {
		return nil, false, errors.Fmt("failed to get user realms: %w", err)
	}
	query, err := devicesdb.BuildListDevicesQuery(ctx, chromeosdevicetable.DevicesTable, offset, pageSize, filter, orderby, nil, realms)
	if err != nil {
		return nil, true, errors.Fmt("failed to build query: %w", err)
	}

	rows, err := dbConn.QueryContext(ctx, query.Statement, query.Parameters...)
	if err != nil {
		return nil, true, errors.Fmt("failed to read devices: %w", err)
	}
	defer rows.Close()

	var results []*fleetconsolerpc.Device
	for rows.Next() {
		device, err := FromDbRows(rows)
		if err != nil {
			return nil, false, err
		}

		results = append(results, device.ToListDevicesDevice())
	}

	var hasMoreData bool
	if len(results) > pageSize {
		hasMoreData = true
		results = results[:pageSize]
	}

	return results, hasMoreData, nil
}
