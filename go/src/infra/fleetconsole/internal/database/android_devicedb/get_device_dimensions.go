// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androiddevicedb

import (
	"context"
	"database/sql"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	devicedb "go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

// GetLabels gets all the dynamic labels and their possible values
func GetLabels(ctx context.Context, dbConn *sql.DB) (map[string]*fleetconsolerpc.LabelValues, error) {
	return devicedb.GetLabels(ctx, dbConn, AndroidDevicesTable, nil)
}

// GetBaseDimensions gets all the base dimensions and their possible values
func GetBaseDimensions(ctx context.Context, dbConn *sql.DB) (map[string]*fleetconsolerpc.LabelValues, error) {
	return devicedb.GetBaseDimensions(ctx, dbConn, AndroidDevicesTable, nil)
}
