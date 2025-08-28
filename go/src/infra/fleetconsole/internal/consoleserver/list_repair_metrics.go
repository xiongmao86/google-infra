// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"fmt"

	"go.chromium.org/luci/common/data/aip132"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androidrepairmetricsdb "go.chromium.org/infra/fleetconsole/internal/database/android_repair_metrics_db"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

// ListDevices lists devices from the db.
func (frontend *FleetConsoleFrontend) ListRepairMetrics(ctx context.Context, req *fleetconsolerpc.ListRepairMetricsRequest) (_ *fleetconsolerpc.ListRepairMetricsResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()

	offset, err := pageTokenToOffset(req.PageToken, req.Filter, req.OrderBy)
	if err != nil {
		logging.Errorf(ctx, "failed to extract page token: %s", err)
		return nil, err
	}

	pageSize := maxPageSize
	if req.PageSize != 0 {
		pageSize = min(int(req.PageSize), maxPageSize)
	}

	results, hasMoreData, err := queryDbListRepairMetrics(ctx, sqldb.MustGetDB(ctx), req.Filter, req.OrderBy, offset, pageSize)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, grpcutil.CanceledTag.Apply(errors.Fmt("failed to list repair metrics: %w", err))
		}
		logging.Errorf(ctx, "failed to list repair metrics: %s", err)
		return nil, err
	}

	var nextPageToken string
	if hasMoreData {
		nextPageToken, err = offsetToPageToken(offset+pageSize, req.Filter, req.OrderBy)
		if err != nil {
			logging.Errorf(ctx, "failed to encode next page token: %s", err)
			return nil, err
		}
	}

	totalSize, err := queryDbCountPlatformRepairMetrics(ctx, sqldb.MustGetDB(ctx), req.Filter)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, grpcutil.CanceledTag.Apply(errors.Fmt("failed to count repair metrics: %w", err))
		}
		logging.Errorf(ctx, "failed to count repair metrics: %s", err)
		return nil, err
	}

	return &fleetconsolerpc.ListRepairMetricsResponse{
		RepairMetrics: results,
		NextPageToken: nextPageToken,
		TotalSize:     totalSize,
	}, nil
}

func queryDbCountPlatformRepairMetrics(ctx context.Context, db *sql.DB, filters string) (int32, error) {
	query, err := buildQueryCountPlatformRepairMetrics(filters)
	if err != nil {
		return 0, err
	}

	var totalSize int32
	err = db.QueryRowContext(ctx, query.Statement, query.Parameters...).Scan(&totalSize)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, errors.Fmt("failed to execute count query: %w", err)
	}

	return totalSize, nil
}

func queryDbListRepairMetrics(ctx context.Context, db *sql.DB, filters string, orderby string, offset, pageSize int) ([]*fleetconsolerpc.RepairMetric, bool, error) {
	// Fetch one extra row to check whether there is more data available
	query, err := buildQueryListRepairMetrics(filters, orderby, offset, pageSize+1)
	if err != nil {
		return nil, false, err
	}
	rows, err := db.QueryContext(ctx, query.Statement, query.Parameters...)

	if err != nil {
		return nil, false, errors.Fmt("failed to execute query: %w", err)
	}
	defer rows.Close()

	var res []*fleetconsolerpc.RepairMetric
	var priority string
	for rows.Next() {
		rm := &fleetconsolerpc.RepairMetric{}

		err = rows.Scan(
			&priority,
			&rm.LabName,
			&rm.HostGroup,
			&rm.RunTarget,
			&rm.MinimumRepairs,
			&rm.DevicesOffline,
			&rm.TotalDevices,
			&rm.PeakUsage,
		)
		if err != nil {
			return nil, false, err
		}

		rm.Priority = fleetconsolerpc.RepairMetric_Priority(fleetconsolerpc.RepairMetric_Priority_value[priority])

		fmt.Printf("adding row rm: %v\n", rm)
		res = append(res, rm)
	}

	return res, len(res) > pageSize, nil
}

func override(orderBy *aip132.OrderBy) (string, bool) {
	column := orderBy.FieldPath.GetSegments()[0]

	if column == "devices_offline_percentage" {
		// need to cast as float otherwise we get integer division
		return "CAST(devices_offline AS FLOAT) / NULLIF(total_devices, 0)", true
	}
	if column == "devices_offline_ratio" {
		// need to cast as float otherwise we get integer division
		return "CAST(devices_offline AS FLOAT)", true
	}
	if column == "priority" {
		return `
		    CASE priority
				WHEN 'BREACHED' THEN 1
				WHEN 'WATCH' THEN 2
				WHEN 'NICE' THEN 3
				ELSE 4
			END
		`, true
	}

	return "", false
}

func buildQueryListRepairMetrics(filters string, orderby string, offset, pageSize int) (*queryutils.Query, error) {
	if filters != "" {
		filters += " AND "
	}
	filters += "host_group != \"\" AND run_target != \"\""

	qBuilder, err := queryutils.NewQueryBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).WithSelectAllClause().WithWhereClause(filters, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	if pageSize > 0 {
		qBuilder = qBuilder.WithOffsetPagination(offset, pageSize)
	}

	qBuilder, err = qBuilder.WithOrderByClauseWithOverride(orderby, "priority", override)
	if err != nil {
		return nil, utils.InvalidOrderByError(err)
	}

	query, err := qBuilder.Build(nil)
	if err != nil {
		return nil, errors.Fmt("failed to build query: %w", err)
	}

	return query, nil
}

func buildQueryCountPlatformRepairMetrics(filters string) (*queryutils.Query, error) {
	if filters != "" {
		filters += " AND "
	}
	filters += "host_group != \"\" AND run_target != \"\""

	qBuilder, err := queryutils.NewQueryBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).WithRawSelectClause("SELECT COUNT(*) AS totalRepairMetrics").WithWhereClause(filters, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	query, err := qBuilder.Build(nil)
	if err != nil {
		return nil, errors.Fmt("failed to build query: %w", err)
	}

	return query, nil
}
