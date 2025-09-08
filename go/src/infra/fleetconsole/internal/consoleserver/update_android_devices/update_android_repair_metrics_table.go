// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"math"
	"strconv"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androidrepairmetricsdb "go.chromium.org/infra/fleetconsole/internal/database/android_repair_metrics_db"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func UpdateAndroidRepairMetricsTable(ctx context.Context, tx *sql.Tx) error {
	metricRows, err := CalculateSLOs(ctx, tx)
	if err != nil {
		return err
	}

	if len(metricRows) <= 0 {
		return nil
	}

	b := queryutils.NewInsertBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).
		AllColumns()

	for _, metricRow := range metricRows {
		b = b.Values(metricRow...)
	}
	b = b.OnConflict(
		queryutils.ConflictOn(
			androidrepairmetricsdb.LabName,
			androidrepairmetricsdb.HostGroup,
			androidrepairmetricsdb.RunTarget,
		).Replace(androidrepairmetricsdb.AndroidRepairMetricsTable.Columns...),
	)

	q, err := b.Build()
	if err != nil {
		return errors.WrapIf(err, "failed to build query")
	}

	_, err = tx.ExecContext(ctx, q.Statement, q.Parameters...)
	if err != nil {
		return errors.WrapIf(err, "failed to update repair metrics")
	}

	return nil
}

func CalculateSLOs(ctx context.Context, tx *sql.Tx) ([][]string, error) {
	sloData, err := getSLOData(ctx, tx)
	if err != nil {
		return nil, err
	}

	var metricRows [][]string
	for _, data := range sloData {
		priority := calculatePriority(ctx, data.Offline, data.Total, data.MaxAllocated)
		// Minimum number of repairs to have 8% of devices not offline
		minimumRepairs := int(math.Max(math.Ceil((data.Offline/data.Total-0.08)*data.Total), 0))

		metricRows = append(metricRows, []string{
			priority.String(),
			data.LabName,
			data.HostGroup,
			data.RunTarget,
			strconv.Itoa(minimumRepairs),
			strconv.Itoa(int(data.Offline)),
			strconv.Itoa(int(data.Total)),
			strconv.Itoa(int(data.MaxAllocated)),
		})
	}

	return metricRows, nil
}

func getSLOData(ctx context.Context, tx *sql.Tx) ([]sloData, error) {
	rows, err := tx.QueryContext(ctx, `
		WITH device_counts AS (
			SELECT
				lab_name,
				host_group,
				run_target,
				COUNT(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 END) AS offline_count,
				COUNT(*) AS total_count
			FROM (SELECT lab_name, unnest(host_group) as host_group, run_target, state
				  FROM android_devices) as temp
			GROUP BY
				lab_name, host_group, run_target
		),
		max_allocated AS (
			SELECT
				lab_name,
				host_group,
				run_target,
				MAX(max_devices_allocated) as max_allocated
			FROM
				android_daily_max_devices
			WHERE
				period_start >= NOW() - INTERVAL '14 day'
			GROUP BY
				lab_name, host_group, run_target
		)
		SELECT
			dc.lab_name,
			dc.host_group,
			dc.run_target,
			dc.offline_count,
			dc.total_count,
			COALESCE(ma.max_allocated, 0)
		FROM
			device_counts dc
		LEFT JOIN
			max_allocated ma ON dc.lab_name = ma.lab_name AND dc.host_group = ma.host_group AND dc.run_target = ma.run_target
	`)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to get SLO data")
	}
	defer rows.Close()

	var data []sloData
	for rows.Next() {
		var d sloData
		if err := rows.Scan(&d.LabName, &d.HostGroup, &d.RunTarget, &d.Offline, &d.Total, &d.MaxAllocated); err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

// Calculates the priority level used by flops to decide what should be fixed first.
// The specific formulas and numbers are used to replicate the functionality of go/las-explore
func calculatePriority(ctx context.Context, offline float64, total float64, maxDevicesAllocatedIn24Hours float64) fleetconsolerpc.RepairMetric_Priority {
	if total == 0 {
		logging.Warningf(ctx, "total = 0. This can never happen, so if it did then definitely something is wrong")
		return fleetconsolerpc.RepairMetric_MISSING_DATA
	}
	if offline/total >= 0.1 && offline/total+maxDevicesAllocatedIn24Hours/total >= 0.8 {
		return fleetconsolerpc.RepairMetric_BREACHED
	} else if offline/total > 0 {
		return fleetconsolerpc.RepairMetric_WATCH
	} else if offline/total == 1 && maxDevicesAllocatedIn24Hours/total < 0.2 {
		return fleetconsolerpc.RepairMetric_DEVICES_REMOVED
	} else {
		return fleetconsolerpc.RepairMetric_NICE
	}
}

type sloData struct {
	LabName      string
	HostGroup    string
	RunTarget    string
	Offline      float64
	Total        float64
	MaxAllocated float64
}
