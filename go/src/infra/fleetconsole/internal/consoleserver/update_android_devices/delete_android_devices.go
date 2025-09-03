// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"fmt"

	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func deleteAndroidDevicesOfHostNotInList(ctx context.Context, db *sql.DB, hostName string, devices []*androiddevicedb.DeviceDAO) error {
	if len(devices) == 0 {
		q := "DELETE FROM android_devices WHERE hostname = $1"
		_, err := db.ExecContext(ctx, q, hostName)
		return err
	}

	q := fmt.Sprintf("DELETE FROM android_devices WHERE hostname = $1 AND id NOT IN %s", queryutils.ValuesStringWithOffset(len(devices), 0, 1))

	args := make([]any, len(devices)+1)
	args[0] = hostName
	for i, d := range devices {
		args[i+1] = d.Id
	}

	_, err := db.ExecContext(ctx, q, args...)
	return err
}
