// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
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
	t.Run("GetDeviceDimensions ChromeOS", func(t *testing.T) {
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
		ctx = sqldb.UseDB(ctx, db)
		csvFilePath := filepath.Join("mockdata", "devices.csv")
		labelsCsvFilePath := filepath.Join("mockdata", "labels.csv")
		mock.ExpectQuery(regexp.QuoteMeta(`
	SELECT
		key,
		value
	FROM
		"Devices",
		jsonb_each(labels) AS t(key, value_obj),
		jsonb_array_elements_text(value_obj->'Values') as value
	WHERE (realm IN ($1) OR realm IS NULL) GROUP BY key, value ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSV(t, labelsCsvFilePath, nil))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT id
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "id"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT dut_id
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "dut_id"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT host
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "host"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT port
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "port"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT type
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "type"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT state
			FROM "Devices"
			WHERE (realm IN ($1) OR realm IS NULL) ;`)).WithArgs("").WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "state"))
		response, err := consoleFrontend.GetDeviceDimensions(ctx, &fleetconsolerpc.GetDeviceDimensionsRequest{Platform: fleetconsolerpc.Platform_CHROMEOS})
		assert.NoErr(t, err)
		assert.Loosely(t, response, should.Match(&fleetconsolerpc.GetDeviceDimensionsResponse{
			BaseDimensions: map[string]*fleetconsolerpc.LabelValues{
				"id": {
					Values: []string{"device1", "device2", "device5"},
				},
				"dut_id": {
					Values: []string{"C111111", "C222222", "C555555"},
				},
				"host": {
					Values: []string{"1.1.1.1"},
				},
				"port": {
					Values: []string{"8888"},
				},
				"type": {
					Values: []string{},
				},
				"state": {
					Values: []string{"DEVICE_STATE_AVAILABLE", "DEVICE_STATE_LEASED"},
				},
			},
			Labels: map[string]*fleetconsolerpc.LabelValues{
				"model_name": {
					Values: []string{"Chromebook Plus", "LaptopPro X", "Random model"},
				},
				"storage_type": {
					Values: []string{"HDD", "SSD"},
				},
				"os_version": {
					Values: []string{"macOS Ventura"},
				},
				"memory_gb": {
					Values: []string{"8"},
				},
				"graphics_card": {
					Values: []string{"NVIDIA GeForce RTX 3060"},
				},
				"wifi_generation": {
					Values: []string{"Wi-Fi 5"},
				},
			},
		}))
	})

	t.Run("GetDeviceDimensions Android", func(t *testing.T) {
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

		ctx = sqldb.UseDB(ctx, db)
		csvFilePath := filepath.Join("mockdata", "android_devices.csv")
		labelsCsvFilePath := filepath.Join("mockdata", "android_labels.csv")
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			key,
			value
		FROM
			"android_devices",
			jsonb_each(labels) AS t(key, value_obj),
			jsonb_array_elements_text(value_obj->'Values') as value
	    GROUP BY key, value ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSV(t, labelsCsvFilePath, nil))

		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT id
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "id"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT lab_name
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "lab_name"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT UNNEST(host_group) AS host_group
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "host_group"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT run_target
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "run_target"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT state
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "state"))
		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT DISTINCT hostname
			FROM "android_devices" ;`)).WithArgs().WillReturnRows(
			testutils.MockSQLRowsFromCSVForCol(t, csvFilePath, true, "hostname"))

		response, err := consoleFrontend.GetDeviceDimensions(ctx, &fleetconsolerpc.GetDeviceDimensionsRequest{Platform: fleetconsolerpc.Platform_ANDROID})
		assert.NoErr(t, err)
		assert.Loosely(t, response, should.Match(&fleetconsolerpc.GetDeviceDimensionsResponse{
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
		}))
	})
}
