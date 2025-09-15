// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicesdb

import (
	"context"
	"reflect"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/testutils"
)

func TestBuildListDevicesQuery(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name               string
		offset             int
		pageSize           int
		filter             string
		orderby            string
		ids                []string
		realms             []string
		expectedStatement  string
		expectedParameters []any
	}{
		{
			name:     "list the first page with page size 10",
			offset:   0,
			pageSize: 10,
			filter:   "",
			orderby:  "",
			ids:      []string{},
			realms:   []string{},
			expectedStatement: `SELECT id, dut_id, host, port, type, state, labels FROM "Devices" ` +
				`WHERE (realm IS NULL) ` +
				`ORDER BY id ` +
				`LIMIT 10 ` +
				`OFFSET 0;`,
			expectedParameters: []any{},
		},
		{
			name:     "list all devices",
			offset:   0,
			pageSize: -1,
			filter:   "",
			orderby:  "",
			ids:      []string{},
			realms:   []string{},
			expectedStatement: `SELECT id, dut_id, host, port, type, state, labels FROM "Devices" ` +
				`WHERE (realm IS NULL) ` +
				`ORDER BY id;`,
			expectedParameters: []any{},
		},
		{
			name:     "list devices with particular ids and with user having particular realm",
			offset:   0,
			pageSize: -1,
			filter:   "",
			orderby:  "",
			ids:      []string{"device1", "device2"},
			realms:   []string{"default"},
			expectedStatement: `SELECT id, dut_id, host, port, type, state, labels FROM "Devices" ` +
				`WHERE (id IN ($1,$2)) AND (realm IN ($3) OR realm IS NULL) ` +
				`ORDER BY id;`,
			expectedParameters: []any{"device1", "device2", "default"},
		},
		{
			name:     "order by label's field",
			offset:   0,
			pageSize: -1,
			filter:   "",
			orderby:  "labels.label-pool",
			ids:      []string{},
			realms:   []string{},
			expectedStatement: `SELECT id, dut_id, host, port, type, state, labels FROM "Devices" ` +
				`WHERE (realm IS NULL) ` +
				`ORDER BY labels -> $1 -> $2, id;`,
			expectedParameters: []any{"label-pool", "Values"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q, err := BuildListDevicesQuery(ctx, chromeosdevicetable.DevicesTable, tt.offset, tt.pageSize, tt.filter, tt.orderby, tt.ids, tt.realms)

			assert.NoErr(t, err)

			if testutils.NormalizeSQL(q.Statement) != tt.expectedStatement {
				t.Errorf("Statement\ngot: %v\n\nexpected: %v", testutils.NormalizeSQL(q.Statement), tt.expectedStatement)
			}
			if !reflect.DeepEqual(q.Parameters, tt.expectedParameters) {
				t.Errorf("Parameters\ngot: %v\nexpected: %v", q.Parameters, tt.expectedParameters)
			}
		})
	}
}

func TestBuildCountDevicesQuery(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name               string
		filter             string
		realms             []string
		expectedStatement  string
		expectedParameters []any
	}{
		{
			name:   "count all devices",
			filter: "",
			realms: []string{},
			expectedStatement: `SELECT COUNT(*) AS total, ` +
				`COUNT(CASE WHEN state = 'DEVICE_STATE_LEASED' THEN 1 ELSE NULL END) AS leased, ` +
				`COUNT(CASE WHEN state = 'DEVICE_STATE_AVAILABLE' THEN 1 ELSE NULL END) AS available, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'ready' THEN 1 ELSE NULL END) AS ready, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_manual_repair' THEN 1 ELSE NULL END) AS needs_manual_repair, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_repair' THEN 1 ELSE NULL END) AS needs_repair, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'repair_failed' THEN 1 ELSE NULL END) AS repair_failed, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_deploy' THEN 1 ELSE NULL END) AS needs_deploy, ` +
				`COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_replacement' THEN 1 ELSE NULL END) AS needs_replacement ` +
				`FROM "Devices" ` +
				`WHERE (realm IS NULL);`,
			expectedParameters: []any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q, err := buildCountDevicesQuery(ctx, tt.filter, tt.realms)
			assert.NoErr(t, err)
			actualStatement := testutils.NormalizeSQL(q.Statement)
			assert.Loosely(t, actualStatement, should.Equal(tt.expectedStatement))
			assert.That(t, q.Parameters, should.Match(tt.expectedParameters))
		})
	}
}
