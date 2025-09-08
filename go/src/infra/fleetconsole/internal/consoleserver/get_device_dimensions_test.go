// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql/driver"
	"fmt"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/testutils"
)

func TestGetDeviceDimensions(t *testing.T) {
	t.Parallel()

	ctx := auth.WithState(context.Background(), &authtest.FakeState{
		FakeDB: authtest.NewFakeDB(),
	})
	consoleFrontend := NewFleetConsoleFrontend().(*FleetConsoleFrontend)
	SetCloudProject(consoleFrontend, "test")

	testCases := []struct {
		name              string
		platform          fleetconsolerpc.Platform
		devicesCsvPath    string
		labelsCsvPath     string
		tableName         string
		baseDimensionCols []string
		expectedResponse  *fleetconsolerpc.GetDeviceDimensionsResponse
		isRealmFiltered   bool
	}{
		{
			name:              "CHROMEOS",
			platform:          fleetconsolerpc.Platform_CHROMEOS,
			devicesCsvPath:    filepath.Join("mockdata", "devices.csv"),
			labelsCsvPath:     filepath.Join("mockdata", "labels.csv"),
			tableName:         "Devices",
			baseDimensionCols: []string{"id", "dut_id", "host", "port", "type", "state"},
			isRealmFiltered:   true,
			expectedResponse: &fleetconsolerpc.GetDeviceDimensionsResponse{
				BaseDimensions: map[string]*fleetconsolerpc.LabelValues{
					"id":     {Values: []string{"device1", "device2", "device5"}},
					"dut_id": {Values: []string{"C111111", "C222222", "C555555"}},
					"host":   {Values: []string{"1.1.1.1"}},
					"port":   {Values: []string{"8888"}},
					"type":   {Values: []string{}},
					"state":  {Values: []string{"DEVICE_STATE_AVAILABLE", "DEVICE_STATE_LEASED"}},
				},
				Labels: map[string]*fleetconsolerpc.LabelValues{
					"model_name":      {Values: []string{"Chromebook Plus", "LaptopPro X", "Random model"}},
					"storage_type":    {Values: []string{"HDD", "SSD"}},
					"os_version":      {Values: []string{"macOS Ventura"}},
					"memory_gb":       {Values: []string{"8"}},
					"graphics_card":   {Values: []string{"NVIDIA GeForce RTX 3060"}},
					"wifi_generation": {Values: []string{"Wi-Fi 5"}},
				},
			},
		},
		{
			name:              "ANDROID",
			platform:          fleetconsolerpc.Platform_ANDROID,
			devicesCsvPath:    filepath.Join("mockdata", "android_devices.csv"),
			labelsCsvPath:     filepath.Join("mockdata", "android_labels.csv"),
			tableName:         "android_devices",
			baseDimensionCols: []string{"id", "lab_name", "host_group", "run_target", "state", "hostname"},
			isRealmFiltered:   false,
			expectedResponse: &fleetconsolerpc.GetDeviceDimensionsResponse{
				BaseDimensions: map[string]*fleetconsolerpc.LabelValues{
					"id":         {Values: []string{"device-a", "device-b", "device-c"}},
					"lab_name":   {Values: []string{"lab-a", "lab-b"}},
					"host_group": {Values: []string{"group-a", "group-c"}},
					"run_target": {Values: []string{"target-a", "target-b", "target-c"}},
					"state":      {Values: []string{"BUSY", "MISSING"}},
					"hostname":   {Values: []string{"host-a", "host-b", "host-c"}},
				},
				Labels: map[string]*fleetconsolerpc.LabelValues{
					"driver": {Values: []string{"driver1", "driver2"}},
					"model":  {Values: []string{"model1", "model2"}},
					"brand":  {Values: []string{"The brand"}},
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()
			ctx := sqldb.UseDB(ctx, db)

			realmFilter := ""
			var args []driver.Value
			if tc.isRealmFiltered {
				realmFilter = `
WHERE (realm IN ($1) OR realm IS NULL)`
				args = append(args, "")
			}

			mock.ExpectQuery(regexp.QuoteMeta(fmt.Sprintf(`
	SELECT
		key,
		value
`+`
	FROM
		"%s",
		jsonb_each(labels) AS t(key, value_obj),
		jsonb_array_elements_text(value_obj->'Values') as value
`+realmFilter+` GROUP BY key, value`+`
;`, tc.tableName))).WithArgs(args...).WillReturnRows(
				testutils.MockSQLRowsFromCSV(t, tc.labelsCsvPath, nil))

			for _, col := range tc.baseDimensionCols {
				selectCol := col
				if col == "host_group" {
					selectCol = "UNNEST(host_group) AS host_group"
				}

				query := fmt.Sprintf(`
			SELECT DISTINCT %s
			FROM "%s"`, selectCol, tc.tableName)
				if tc.isRealmFiltered {
					query += realmFilter
				}

				query += " ;"

				mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs(args...).WillReturnRows(
					testutils.MockSQLRowsFromCSVForCol(t, tc.devicesCsvPath, true, col))
			}

			response, err := consoleFrontend.GetDeviceDimensions(ctx, &fleetconsolerpc.GetDeviceDimensionsRequest{Platform: tc.platform})
			assert.NoErr(t, err)
			assert.Loosely(t, response, should.Match(tc.expectedResponse))
		})
	}
}
