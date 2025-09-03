// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	updateandroiddevices "go.chromium.org/infra/fleetconsole/internal/consoleserver/update_android_devices"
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

	err = updateandroiddevices.UpdateLatestDailyMaxTable(ctx, tx)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to update latest daily max table")
	}

	err = updateandroiddevices.UpdateAndroidRepairMetricsTable(ctx, tx)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to calculate SLOs and update repair metrics")
	}

	err = deleteOldAndroidRepairMetrics(ctx, tx)
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &fleetconsolerpc.UpdateAndroidMetricsResponse{}, nil
}

func deleteOldAndroidRepairMetrics(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		DELETE FROM android_repair_metrics
		WHERE (run_target, lab_name, host_group) NOT IN (
			SELECT DISTINCT
				run_target,
				lab_name,
				unnest(host_group)
			FROM
				android_devices
		)
	`)
	return err
}
