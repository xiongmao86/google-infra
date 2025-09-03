// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"fmt"

	"go.chromium.org/luci/common/errors"

	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

const FIELDS_PER_DEVICE = 7

func updateAndroidDevicesTable(ctx context.Context, db *sql.DB, devices []*androiddevicedb.DeviceDAO) error {
	if len(devices) == 0 {
		return nil
	}

	query := fmt.Sprintf(`
		INSERT INTO android_devices
			(id, lab_name, host_group, run_target, state, hostname, labels)
		VALUES %s
		ON CONFLICT (id) DO UPDATE SET
			lab_name=EXCLUDED.lab_name,
			host_group=EXCLUDED.host_group,
			run_target=EXCLUDED.run_target,
			state=EXCLUDED.state,
			hostname=EXCLUDED.hostname,
			labels=EXCLUDED.labels
		`,
		queryutils.ValuesString(len(devices)*FIELDS_PER_DEVICE, FIELDS_PER_DEVICE),
	)

	args := utils.FlatMap(devices, func(d *androiddevicedb.DeviceDAO) []any { return d.DeviceAsDBArguments() })

	_, err := db.ExecContext(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return errors.Fmt("failed to update android device: %w", err)
	}

	return nil
}
