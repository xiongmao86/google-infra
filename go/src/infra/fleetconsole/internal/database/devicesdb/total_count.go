// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicesdb

import (
	"context"
	"database/sql"

	"go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func TotalCount(ctx context.Context, dbConn *sql.DB, filter string, realms []string) (int32, error) {
	q, err := queryutils.NewQueryBuilder(chromeosdevicetable.DevicesTable).WithCustomSelectClause(
		queryutils.CountAll(nil),
	).WithFromClause().WithWhereClause(filter, nil)
	if err != nil {
		return 0, err
	}

	query, err := q.Build(realms)
	if err != nil {
		return 0, err
	}

	var total int32
	err = dbConn.QueryRowContext(ctx, query.Statement, query.Parameters...).
		Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}
