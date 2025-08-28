// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
)

func TestCalculateSlo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// Enable loggs on stdout via the flag -test.v
	if testing.Verbose() {
		ctx = logging.SetLevel(gologger.StdConfig.Use(ctx), logging.Debug)
	}

	mockTarget := RunTargetsLabNamesHostGroups{
		RunTarget: "test-target",
		LabName:   "test-lab",
		HostGroup: "test-group",
	}

	deviceCountsCols := []string{"offline", "total"}
	maxAllocatedCols := []string{"max"}

	t.Run("Nice SLO", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectBegin()
		// 1 offline, 100 total
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			SUM(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 ELSE 0 END) AS v0,
			COUNT(*) AS v1
		FROM "android_devices"
		WHERE
			((lab_name = $1) AND
			(host_group @> ARRAY[$2]) AND
			(run_target = $3))
		;
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(deviceCountsCols).AddRow(0, 100))
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT MAX(max_devices_allocated)
		FROM android_daily_max_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3 AND
			period_start >= NOW() - INTERVAL '14 days'
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(maxAllocatedCols).AddRow(10))

		tx, err := db.BeginTx(ctx, nil)
		assert.NoErr(t, err)

		slo, minRepairs, offline, total, maxDevicesAllocatedIn24Hours := CalculateSlo(ctx, tx, mockTarget)

		assert.Loosely(t, slo, should.Equal(fleetconsolerpc.RepairMetric_NICE))
		assert.Loosely(t, minRepairs, should.Equal(0))
		assert.Loosely(t, offline, should.Equal(0))
		assert.Loosely(t, total, should.Equal(100))
		assert.Loosely(t, maxDevicesAllocatedIn24Hours, should.Equal(10))
		assert.Loosely(t, mock.ExpectationsWereMet(), should.BeNil)
	})

	t.Run("Watch SLO", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectBegin()
		// 11 offline, 100 total, 25 max allocated
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			SUM(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 ELSE 0 END) AS v0,
			COUNT(*) AS v1
		FROM "android_devices"
		WHERE
			((lab_name = $1) AND
			(host_group @> ARRAY[$2]) AND
			(run_target = $3))
		;
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(deviceCountsCols).AddRow(11, 100))
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT MAX(max_devices_allocated)
		FROM android_daily_max_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3 AND
			period_start >= NOW() - INTERVAL '14 days'
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(maxAllocatedCols).AddRow(25))

		tx, _ := db.BeginTx(ctx, nil)
		slo, minRepairs, offline, total, maxDevicesAllocatedIn24Hours := CalculateSlo(ctx, tx, mockTarget)

		assert.Loosely(t, slo, should.Equal(fleetconsolerpc.RepairMetric_WATCH))
		assert.Loosely(t, minRepairs, should.Equal(3))
		assert.Loosely(t, offline, should.Equal(11))
		assert.Loosely(t, total, should.Equal(100))
		assert.Loosely(t, maxDevicesAllocatedIn24Hours, should.Equal(25))
		assert.Loosely(t, mock.ExpectationsWereMet(), should.BeNil)
	})

	t.Run("Breached SLO", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectBegin()
		// 11 offline, 100 total, 80 max allocated
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			SUM(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 ELSE 0 END) AS v0,
			COUNT(*) AS v1
		FROM "android_devices"
		WHERE
			((lab_name = $1) AND
			(host_group @> ARRAY[$2]) AND
			(run_target = $3))
		;
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(deviceCountsCols).AddRow(11, 100))
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT MAX(max_devices_allocated)
		FROM android_daily_max_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3 AND
			period_start >= NOW() - INTERVAL '14 days'
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(maxAllocatedCols).AddRow(80))

		tx, _ := db.BeginTx(ctx, nil)
		slo, minRepairs, offline, total, maxDevicesAllocatedIn24Hours := CalculateSlo(ctx, tx, mockTarget)

		assert.Loosely(t, slo, should.Equal(fleetconsolerpc.RepairMetric_BREACHED))
		assert.Loosely(t, minRepairs, should.Equal(3))
		assert.Loosely(t, offline, should.Equal(11))
		assert.Loosely(t, total, should.Equal(100))
		assert.Loosely(t, maxDevicesAllocatedIn24Hours, should.Equal(80))
		assert.Loosely(t, mock.ExpectationsWereMet(), should.BeNil)
	})

	t.Run("Zero Total Devices", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			SUM(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 ELSE 0 END) AS v0,
			COUNT(*) AS v1
		FROM "android_devices"
		WHERE
			((lab_name = $1) AND
			(host_group @> ARRAY[$2]) AND
			(run_target = $3))
		;
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(deviceCountsCols).AddRow(0, 0))
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT MAX(max_devices_allocated)
		FROM android_daily_max_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3 AND
			period_start >= NOW() - INTERVAL '14 days'
		`)).WithArgs(mockTarget.LabName, mockTarget.HostGroup, mockTarget.RunTarget).
			WillReturnRows(sqlmock.NewRows(maxAllocatedCols).AddRow(0))

		tx, _ := db.BeginTx(ctx, nil)
		slo, minRepairs, offline, total, maxDevicesAllocatedIn24Hours := CalculateSlo(ctx, tx, mockTarget)

		assert.Loosely(t, slo, should.Equal(fleetconsolerpc.RepairMetric_NICE))
		assert.Loosely(t, minRepairs, should.Equal(0))
		assert.Loosely(t, offline, should.Equal(0))
		assert.Loosely(t, total, should.Equal(0))
		assert.Loosely(t, maxDevicesAllocatedIn24Hours, should.Equal(0))
		assert.Loosely(t, mock.ExpectationsWereMet(), should.BeNil)
	})
}

func TestUpdateAndroidRepairMetricsTable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("UpdateAndroidRepairMetricsTable", t, func(t *ftt.Test) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)
		defer db.Close()

		mockTarget := RunTargetsLabNamesHostGroups{
			RunTarget: "test-target",
			LabName:   "test-lab",
			HostGroup: "test-group",
		}

		mock.ExpectBegin()

		expectedSLO := fleetconsolerpc.RepairMetric_WATCH
		expectedMinimumRepairs := 0
		expectedDevicesOffline := 10
		expectedTotalDevices := 100
		peakUsage := 10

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
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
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
			expectedSLO.String(),
			mockTarget.LabName,
			mockTarget.HostGroup,
			mockTarget.RunTarget,
			strconv.Itoa(expectedMinimumRepairs),
			strconv.Itoa(expectedDevicesOffline),
			strconv.Itoa(expectedTotalDevices),
			strconv.Itoa(peakUsage),
		).WillReturnResult(sqlmock.NewResult(1, 1))

		tx, err := db.BeginTx(ctx, nil)
		assert.NoErr(t, err)

		err = UpdateAndroidRepairMetricsTable(ctx, tx, mockTarget,
			expectedSLO,
			expectedMinimumRepairs,
			expectedDevicesOffline,
			expectedTotalDevices,
			peakUsage,
		)
		assert.NoErr(t, err)

		err = mock.ExpectationsWereMet()
		assert.NoErr(t, err)
	})
}
