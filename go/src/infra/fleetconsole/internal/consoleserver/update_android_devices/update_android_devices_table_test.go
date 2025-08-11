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
)

// TODO b/425632753: Turn this in a proper integration test
// Instead of testing the exact "insert" queries being run we should
// Inspect the state of the db after the execution and checking
// That the rows we expect to find are really there
func TestUpdateAndroidDevicesTable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("Insert new devices", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoErr(t, err)

		mock.ExpectExec(regexp.QuoteMeta(`
			INSERT INTO android_devices
				(id, lab_name, host_group, run_target, state, hostname)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET
				lab_name=EXCLUDED.lab_name,
				host_group=EXCLUDED.host_group,
				run_target=EXCLUDED.run_target,
				state=EXCLUDED.state,
				hostname=EXCLUDED.hostname
			`)).WithArgs("device1", "lab1", "{hostgroup1, hostgroup2}", "runtarget1", "state1", "hostname1").WillReturnResult(sqlmock.NewResult(0, 1))

		mockDevices := []device{
			{
				id:        "device1",
				labName:   "lab1",
				hostGroup: []string{"hostgroup1", "hostgroup2"},
				runTarget: "runtarget1",
				state:     "state1",
				hostname:  "hostname1",
			},
		}
		err = updateAndroidDevicesTable(ctx, db, mockDevices)
		assert.NoErr(t, err)

		err = mock.ExpectationsWereMet()
		assert.NoErr(t, err)
	})
}
