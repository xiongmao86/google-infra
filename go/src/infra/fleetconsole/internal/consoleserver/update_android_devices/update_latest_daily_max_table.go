// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

const INSERT_COLUMNS_NUMBER = 4

func UpdateLatestDailyMaxTable(ctx context.Context, tx *sql.Tx) error {
	dailyMaxData, err := getDailyMaxData(ctx, tx)
	if err != nil {
		return err
	}

	var newRows [][]any

	var updateIds []int
	var updateMaxAllocated []int

	for _, data := range dailyMaxData {
		maxAllocated := data.MaxDevicesAllocated
		if maxAllocated < data.CurrentAllocated {
			maxAllocated = data.CurrentAllocated
		}

		if !data.ID.Valid || data.PeriodStart.Before(time.Now().UTC().Add(-24*time.Hour)) {
			newRows = append(newRows, []any{data.LabName, data.HostGroup, data.RunTarget, strconv.Itoa(maxAllocated)})
		} else {
			// If they are the same there is nothing to update
			if data.CurrentAllocated > data.MaxDevicesAllocated {
				updateIds = append(updateIds, int(data.ID.Int32))
				updateMaxAllocated = append(updateMaxAllocated, maxAllocated)
			}
		}
	}

	if len(newRows) > 0 {
		q := `
			INSERT INTO android_daily_max_devices (
				lab_name,
				host_group,
				run_target,
				max_devices_allocated
			) VALUES `

		var args []any
		for _, row := range newRows {
			args = append(args, row...)
		}

		q += queryutils.ValuesString(len(args), INSERT_COLUMNS_NUMBER)

		_, err = tx.ExecContext(ctx, q, args...)
		if err != nil {
			return errors.WrapIf(err, "failed to insert new daily max devices")
		}

		_, err = tx.ExecContext(ctx, `
		DELETE FROM android_daily_max_devices
		WHERE period_start < NOW() - INTERVAL '14 day'
	`)
		if err != nil {
			logging.Errorf(ctx, "failed to delete old android daily max devices: %v", err)
		}
	}

	if len(updateIds) > 0 {
		q := `
			UPDATE android_daily_max_devices AS t
			SET max_devices_allocated = c.max_devices_allocated
			FROM (
				SELECT unnest($1::int[]) AS id,
					   unnest($2::int[]) AS max_devices_allocated
			) as c
			WHERE t.id = c.id`

		_, err = tx.ExecContext(ctx, q, updateIds, updateMaxAllocated)
		if err != nil {
			return errors.WrapIf(err, "failed to update daily max devices")
		}
	}

	return nil
}

func getDailyMaxData(ctx context.Context, tx *sql.Tx) ([]androidDailyMaxData, error) {
	rows, err := tx.QueryContext(ctx, `
		WITH current_counts AS (
			SELECT
				lab_name,
				host_group,
				run_target,
				COUNT(CASE WHEN LOWER(state) = 'busy' THEN 1 END) as current_allocated
			FROM (SELECT lab_name, unnest(host_group) as host_group, run_target, state
				  FROM android_devices) as temp
			GROUP BY
				lab_name, host_group, run_target
		),
		latest_maxes AS (
			SELECT DISTINCT ON (lab_name, host_group, run_target)
				id,
				lab_name,
				host_group,
				run_target,
				max_devices_allocated,
				period_start
			FROM
				android_daily_max_devices
			ORDER BY
				lab_name, host_group, run_target, period_start DESC
		)
		SELECT
			cc.lab_name,
			cc.host_group,
			cc.run_target,
			cc.current_allocated,
			lm.id,
			COALESCE(lm.max_devices_allocated, cc.current_allocated),
			COALESCE(lm.period_start, '1970-01-01 00:00:00Z')
		FROM
			current_counts cc
		LEFT JOIN
			latest_maxes lm ON cc.lab_name = lm.lab_name AND cc.host_group = lm.host_group AND cc.run_target = lm.run_target
	`)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to get combined daily max data")
	}
	defer rows.Close()

	var data []androidDailyMaxData
	for rows.Next() {
		var d androidDailyMaxData
		if err := rows.Scan(&d.LabName, &d.HostGroup, &d.RunTarget, &d.CurrentAllocated, &d.ID, &d.MaxDevicesAllocated, &d.PeriodStart); err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

type androidDailyMaxData struct {
	LabName             string
	HostGroup           string
	RunTarget           string
	CurrentAllocated    int
	ID                  sql.NullInt32
	MaxDevicesAllocated int
	PeriodStart         time.Time
}
