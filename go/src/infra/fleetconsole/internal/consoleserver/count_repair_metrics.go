// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androidrepairmetricsdb "go.chromium.org/infra/fleetconsole/internal/database/android_repair_metrics_db"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

// CountDevices lists devices from the db.
func (frontend *FleetConsoleFrontend) CountRepairMetrics(ctx context.Context, req *fleetconsolerpc.CountRepairMetricsRequest) (_ *fleetconsolerpc.CountRepairMetricsResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()

	result, err := queryDbCountRepairMetrics(ctx, sqldb.MustGetDB(ctx), req.Filter)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, grpcutil.CanceledTag.Apply(errors.Fmt("failed to count repair metrics: %w", err))
		}
		logging.Errorf(ctx, "failed to Count repair metrics: %s", err)
		return nil, err
	}

	return result, nil
}

func queryDbCountRepairMetrics(ctx context.Context, db *sql.DB, filters string) (*fleetconsolerpc.CountRepairMetricsResponse, error) {
	if filters != "" {
		filters += " AND "
	}
	filters += "host_group != \"\" AND run_target != \"\""

	qBuilder, err := queryutils.NewQueryBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).
		WithRawSelectClause(`
			SELECT
				ARRAY_AGG(DISTINCT lab_name ORDER BY lab_name) as lab_names,
				ARRAY_AGG(DISTINCT host_group ORDER BY host_group) as host_groups,
				ARRAY_AGG(DISTINCT run_target ORDER BY run_target) as run_targets
		`).WithWhereClause(filters, nil)
	if err != nil {
		return nil, err
	}

	aggTableQuery, err := qBuilder.Build(nil)
	if err != nil {
		return nil, err
	}

	qBuilder, err = queryutils.NewQueryBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).
		WithRawSelectClause(`
			SELECT
				COUNT(*) as total_repair_group,
				COUNT(CASE WHEN priority = 'BREACHED' THEN 1 END) AS breached_repair_group,
				COUNT(CASE WHEN priority = 'WATCH' THEN 1 END) AS watch_repair_group,
				COUNT(CASE WHEN priority = 'NICE' THEN 1 END) AS nice_repair_group
		`).WithWhereClause(filters, nil)
	if err != nil {
		return nil, err
	}
	repairGroupTableQuery, err := qBuilder.Build(nil)
	if err != nil {
		return nil, err
	}

	actualQuery := fmt.Sprintf(`
		with agg_table as (
			%s
		),
		repair_group_table as (
			%s
		),
		devices_count as (
			SELECT
				COUNT(*) as total_devices,
				COUNT(CASE WHEN state = 'MISSING' THEN 1 END) AS offline_devices
			FROM android_devices WHERE
				lab_name in (SELECT unnest(lab_names) FROM agg_table)
				AND host_group && (SELECT host_groups::text[] FROM agg_table)
				AND run_target in (SELECT unnest(run_targets) FROM agg_table)
		),
		host_count as (
			SELECT
				COUNT(*) as total_hosts,
				COUNT(CASE WHEN state = 'LAB_MISSING' THEN 1 END) AS offline_hosts
			FROM android_hosts WHERE
				host_group && (SELECT host_groups::text[] FROM agg_table)
		)

		SELECT
			r.total_repair_group,
			r.breached_repair_group,
			r.watch_repair_group,
			r.nice_repair_group,
			d.total_devices,
			d.offline_devices,
			h.total_hosts,
			h.offline_hosts
		FROM repair_group_table AS r
		CROSS JOIN devices_count AS d
		CROSS JOIN host_count AS h
		`,
		strings.TrimSuffix(aggTableQuery.Statement, ";"),
		strings.TrimSuffix(repairGroupTableQuery.Statement, ";"),
	)
	fmt.Printf("actualQuery: %v\n", actualQuery)

	var res fleetconsolerpc.CountRepairMetricsResponse
	// no need to pass repairGroupTableQuery.Parameters since they are going to be the same and the already share the ${NUMBER}
	err = db.QueryRowContext(ctx, actualQuery, aggTableQuery.Parameters...).Scan(
		&res.TotalRepairGroup,
		&res.BreachedRepairGroup,
		&res.WatchRepairGroup,
		&res.NiceRepairGroup,
		&res.TotalDevices,
		&res.OfflineDevices,
		&res.TotalHosts,
		&res.OfflineHosts,
	)
	if err != nil {
		return nil, err
	}

	return &res, nil
}
