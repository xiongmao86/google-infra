// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package integrationtest

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"go.chromium.org/luci/common/testing/citest"

	"go.chromium.org/infra/fleetconsole/integrationtest/common"
)

// TestMain serves as the "Before All" and "After All" for the entire test package.
// It sets up the database container once before any tests are run.
func TestMain(m *testing.M) {
	ctx := context.Background()
	if citest.IsRunningInCI() {
		return
	}
	dbName := "postgres"
	dbUser := "postgres"
	dbPassword := "password"

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithInitScripts(filepath.Join("..", "alembic", "sql", "init.sql")),
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		postgres.BasicWaitStrategies(),
		postgres.WithSQLDriver("pgx"),
		testcontainers.WithReuseByName("postgres"),
	)
	if err != nil {
		log.Fatalf("could not start postgres container: %s", err)
	}

	connectionString, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("could not get connection string: %s", err)
	}
	common.DbConnectionString = connectionString

	// Run all tests in the package.
	code := m.Run()

	// Terminate the container after all tests are done.
	// postgresContainer.Terminate(ctx)
	os.Exit(code)
}
