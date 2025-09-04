// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"go.chromium.org/luci/common/testing/truth/assert"

	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
)

func TestDeleteAndroidDevicesOfHostNotInList(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("Delete devices", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM android_devices WHERE hostname = $1 AND id NOT IN ($2, $3)")).WithArgs(
			"host1", "device1", "device2",
		).WillReturnResult(sqlmock.NewResult(0, 1))

		devices := []*androiddevicedb.DeviceDAO{
			{Id: "device1"},
			{Id: "device2"},
		}

		err = deleteAndroidDevicesOfHostNotInList(ctx, db, "host1", devices)
		assert.NoErr(t, err)

		err = mock.ExpectationsWereMet()
		assert.NoErr(t, err)
	})
}
