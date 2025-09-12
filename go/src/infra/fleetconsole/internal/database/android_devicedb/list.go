// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androiddevicedb

import (
	"context"
	"database/sql"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

func List(ctx context.Context, dbConn *sql.DB, filter, orderby string, offset, pageSize int) ([]*fleetconsolerpc.Device, bool, error) {
	query, err := devicesdb.BuildListDevicesQuery(ctx, AndroidDevicesTable, offset, pageSize, filter, orderby, nil, nil)
	if err != nil {
		return nil, true, errors.Fmt("failed to build query: %w", err)
	}

	fmt.Printf("ANDROID LIST query.Statement: %v\n", query.Statement)
	fmt.Printf("ANDROID LIST query.Parameters: %v\n", query.Parameters)

	rows, err := dbConn.QueryContext(ctx, query.Statement, query.Parameters...)
	if err != nil {
		return nil, true, errors.Fmt("failed to read devices: %w", err)
	}
	defer rows.Close()

	var results []*fleetconsolerpc.Device
	for rows.Next() {
		device, err := FromDbRows(rows)
		if err != nil {
			continue
			// return nil, false, err
		}

		results = append(results, device.ToListDevicesDevice())
	}
	fmt.Printf("len(results): %v\n", len(results))

	var hasMoreData bool
	if len(results) > pageSize {
		hasMoreData = true
		results = results[:pageSize]
	}

	return results, hasMoreData, nil

}
