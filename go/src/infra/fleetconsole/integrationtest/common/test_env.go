// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
)

var DbConnectionString string

// testEnv holds the environment for a single test case ("Before Each").
type testEnv struct {
	Ctx      context.Context
	Frontend *consoleserver.FleetConsoleFrontend
	MockCtl  *gomock.Controller
	Db       *sql.DB
}

func NewTestEnv(t *testing.T) *testEnv {
	ctx := context.Background()
	db, err := sql.Open("pgx", DbConnectionString)
	require.NoError(t, err)

	// Truncate all tables to ensure a clean state for each test.
	// This is done inside a DO block to perform it in a single query.
	truncateQuery := `
		DO $$
		DECLARE
			tbl_name text;
		BEGIN
			FOR tbl_name IN
				SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename != 'alembic_version'
			LOOP
				EXECUTE 'TRUNCATE TABLE ' || quote_ident(tbl_name) || ' RESTART IDENTITY CASCADE';
			END LOOP;
		END;
		$$;`
	_, err = db.ExecContext(ctx, truncateQuery)
	require.NoError(t, err)

	env := &testEnv{
		Ctx:      sqldb.UseDB(ctx, db),
		Frontend: consoleserver.NewFleetConsoleFrontend().(*consoleserver.FleetConsoleFrontend),
		MockCtl:  gomock.NewController(t),
		Db:       db,
	}
	consoleserver.SetCloudProject(env.Frontend, "test-project")

	// t.Cleanup() registers an "After Each" function.
	t.Cleanup(func() {
		// This will verify that all mock expectations were met for this test.
		env.MockCtl.Finish()
		db.Close()
	})

	return env
}
