// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

const FIELDS_PER_DEVICE = 6

func updateAndroidDevicesTable(ctx context.Context, db *sql.DB, devices []device) error {
	if len(devices) == 0 {
		return nil
	}

	query := fmt.Sprintf(`
		INSERT INTO android_devices
			(id, lab_name, host_group, run_target, state, hostname)
		VALUES %s
		ON CONFLICT (id) DO UPDATE SET
			lab_name=EXCLUDED.lab_name,
			host_group=EXCLUDED.host_group,
			run_target=EXCLUDED.run_target,
			state=EXCLUDED.state,
			hostname=EXCLUDED.hostname
		`,
		queryutils.ValuesString(len(devices)*FIELDS_PER_DEVICE, FIELDS_PER_DEVICE),
	)

	values := make([]any, len(devices)*FIELDS_PER_DEVICE)
	for i, device := range devices {
		values[i*FIELDS_PER_DEVICE] = device.id
		values[i*FIELDS_PER_DEVICE+1] = device.labName
		values[i*FIELDS_PER_DEVICE+2] = queryutils.ToPostgresArrayString(device.hostGroup)
		values[i*FIELDS_PER_DEVICE+3] = device.runTarget
		values[i*FIELDS_PER_DEVICE+4] = device.state
		values[i*FIELDS_PER_DEVICE+5] = device.hostname
	}

	_, err := db.ExecContext(
		ctx,
		query,
		values...,
	)
	if err != nil {
		return errors.Fmt("failed to update android device: %w", err)
	}

	return nil
}
