// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	updateandroiddevices "go.chromium.org/infra/fleetconsole/internal/consoleserver/update_android_devices"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func (frontend *FleetConsoleFrontend) UpdateAndroidMetrics(ctx context.Context, req *fleetconsolerpc.UpdateAndroidMetricsRequest) (_ *fleetconsolerpc.UpdateAndroidMetricsResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	db := sqldb.MustGetDB(ctx)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to begin transaction")
	}
	defer func() {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			logging.Errorf(ctx, "failed to rollback transaction: %v", rollbackErr)
		}
	}()

	allRunTargetsLabNamesHostGroups, err := getAllRunTargetsLabNamesHostGroups(ctx, tx)
	if err != nil {
		return nil, err
	}

	//TODO (pietroscutta): make this run in parallel, they should all interact with different rows
	for _, runTargetLabNameHostGroup := range allRunTargetsLabNamesHostGroups {
		err = updateandroiddevices.UpdateLatestDailyMaxTable(ctx, tx, runTargetLabNameHostGroup)
		if err != nil {
			return nil, err
		}

		slo, minimumRepairs, devicesOffline, totalDevices, maxDevicesAllocatedIn24Hours := updateandroiddevices.CalculateSlo(ctx, tx, runTargetLabNameHostGroup)
		err = updateandroiddevices.UpdateAndroidRepairMetricsTable(ctx, tx,
			runTargetLabNameHostGroup,
			slo, minimumRepairs, devicesOffline, totalDevices, maxDevicesAllocatedIn24Hours,
		)
		if err != nil {
			return nil, err
		}
	}

	err = deleteOldAndroidRepairMetrics(ctx, tx, allRunTargetsLabNamesHostGroups)
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &fleetconsolerpc.UpdateAndroidMetricsResponse{}, nil
}

func getAllRunTargetsLabNamesHostGroups(ctx context.Context, tx *sql.Tx) ([]updateandroiddevices.RunTargetsLabNamesHostGroups, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT
			lab_name,
			unnest(host_group),
			run_target
		FROM
			android_devices;
	`)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to query for run targets, lab names, and host groups")
	}
	defer rows.Close()

	var res []updateandroiddevices.RunTargetsLabNamesHostGroups
	for rows.Next() {
		var rt updateandroiddevices.RunTargetsLabNamesHostGroups
		if err := rows.Scan(&rt.LabName, &rt.HostGroup, &rt.RunTarget); err != nil {
			return nil, errors.WrapIf(err, "failed to scan row")
		}
		res = append(res, rt)
	}

	return res, nil
}

func deleteOldAndroidRepairMetrics(ctx context.Context, tx *sql.Tx, allRunTargetsLabNamesHostGroups []updateandroiddevices.RunTargetsLabNamesHostGroups) error {
	if len(allRunTargetsLabNamesHostGroups) == 0 {
		// If len(allRunTargetsLabNamesHostGroups) == 0 we would try to delete all of the android_repair_metrics
		// This is almost certainly wrong and additionally the query below would just fail
		//
		// Instead we log a warning and move on
		logging.Warningf(ctx, "Trying to deleteOldAndroidRepairMetrics with allRunTargetsLabNamesHostGroups = 0")
		return nil
	}

	args := make([]any, len(allRunTargetsLabNamesHostGroups)*3)
	for i, runTargetsLabNamesHostGroup := range allRunTargetsLabNamesHostGroups {
		args[i*3] = runTargetsLabNamesHostGroup.RunTarget
		args[i*3+1] = runTargetsLabNamesHostGroup.LabName
		args[i*3+2] = runTargetsLabNamesHostGroup.HostGroup
	}
	q := fmt.Sprintf(`
		DELETE FROM android_repair_metrics
		WHERE (run_target, lab_name, host_group) not in (%s)
	`, queryutils.ValuesString(len(args), 3))

	_, err := tx.ExecContext(ctx, q, args...)
	return err
}
