// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
)

func TestUpdateAndroidRepairMetricsTable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("UpdateAndroidRepairMetricsTable", t, func(t *ftt.Test) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)
		defer db.Close()

		mock.ExpectBegin()

		// Mock data for getSLOData
		sloDataCols := []string{"lab_name", "host_group", "run_target", "offline_count", "total_count", "max_allocated"}
		mock.ExpectQuery(regexp.QuoteMeta(`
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
	`)).WillReturnRows(sqlmock.NewRows(sloDataCols).
			AddRow("test-lab", "test-group", "test-target", 10, 100, 10).
			AddRow("test-lab-2", "test-group-2", "test-target-2", 0, 100, 20))

		// Mock for the insert
		mock.ExpectExec(regexp.QuoteMeta(`
			INSERT INTO "android_repair_metrics" (
				priority,
				lab_name,
				host_group,
				run_target,
				minimum_repairs,
				devices_offline,
				total_devices,
				peak_usage
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8), ($9, $10, $11, $12, $13, $14, $15, $16)
			ON CONFLICT (lab_name, host_group, run_target) DO UPDATE SET
				priority = EXCLUDED.priority,
				lab_name = EXCLUDED.lab_name,
				host_group = EXCLUDED.host_group,
				run_target = EXCLUDED.run_target,
				minimum_repairs = EXCLUDED.minimum_repairs,
				devices_offline = EXCLUDED.devices_offline,
				total_devices = EXCLUDED.total_devices,
				peak_usage = EXCLUDED.peak_usage;
			`)).WithArgs(
			fleetconsolerpc.RepairMetric_WATCH.String(),
			"test-lab",
			"test-group",
			"test-target",
			"3",
			"10",
			"100",
			"10",
			fleetconsolerpc.RepairMetric_NICE.String(),
			"test-lab-2",
			"test-group-2",
			"test-target-2",
			"0",
			"0",
			"100",
			"20",
		).WillReturnResult(sqlmock.NewResult(1, 1))

		tx, err := db.BeginTx(ctx, nil)
		assert.NoErr(t, err)

		err = UpdateAndroidRepairMetricsTable(ctx, tx)
		assert.NoErr(t, err)

		err = mock.ExpectationsWereMet()
		assert.NoErr(t, err)
	})
}
