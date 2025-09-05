// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package e2etests

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	ufsmodel "go.chromium.org/infra/unifiedfleet/api/v1/models"
)

const (
	LOCAL_DB_CONNECTION_URL = "pgx://postgres@localhost:5432/postgres"
)

func EnsureNoNilValuesInDb(ctx context.Context) error {
	fmt.Println("Running EnsureNoNilValuesInDb test...")

	db, err := connectToDB()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()
	fmt.Println("Successfully connected to the database.")

	defer cleanupDB(ctx, db)

	// Create a mock DeviceLabels struct with a nil value.
	d := &ufsmodel.DeviceLabels{
		Name: "test_device:EnsureNoNilValues",
		Labels: map[string]*ufsmodel.DeviceLabelValues{
			"valid": {
				LabelValues: []string{
					"label-1",
					"value-1",
				},
			},
			"invalid": {
				LabelValues: nil,
			},
		},
	}

	deviceDAO := devicesdb.FromUfsDevice(d, "THIS IS A TEST")
	consoleserver.SaveDevices(ctx, db, []*devicesdb.DeviceDAO{deviceDAO})

	_, err = devicesdb.GetLabels(ctx, db, nil)
	if err != nil {
		return err
	}

	fmt.Printf("Test run successfully")
	return nil
}

func connectToDB() (*sql.DB, error) {
	dbURI := "postgresql://postgres:password@localhost:5432/postgres"
	// dbURI := "postgres@localhost:5432/postgres via null@pietroscutta.c.googlers.com"
	return sql.Open("pgx", dbURI)
}

func cleanupDB(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `delete from "Devices" where id = 'test_device:EnsureNoNilValues'`)
	if err != nil {
		fmt.Printf("Failed to cleanupDB: %s", err.Error())
	}

	return err
}
