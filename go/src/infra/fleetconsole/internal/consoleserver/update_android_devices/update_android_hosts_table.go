// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func updateAndroidHostsTable(ctx context.Context, db *sql.DB, host *host) error {
	query := `
		INSERT INTO android_hosts
			(hostname, host_group, state)
		VALUES ($1, $2, $3)
		ON CONFLICT (hostname) DO UPDATE SET
			hostname=EXCLUDED.hostname,
			host_group=EXCLUDED.host_group,
			state=EXCLUDED.state
		`
	_, err := db.ExecContext(
		ctx,
		query,
		host.hostname,
		queryutils.ToPostgresArrayString(host.hostGroup),
		host.state,
	)
	if err != nil {
		return errors.Fmt("failed to update android hosts: %w", err)
	}
	return nil
}
