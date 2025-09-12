// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicesdb

import (
	"context"
	"fmt"
	"regexp"

	chromeostable "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

func BuildListDevicesQuery(ctx context.Context, table *queryutils.Table, offset, pageSize int, filter, orderby string, ids []string, realms []string) (*queryutils.Query, error) {
	q, err := queryutils.NewQueryBuilder(table).WithSelectAllClause(chromeostable.RealmColumn).WithFromClause().WithSpecificIdsFilter(ids).WithWhereClause(filter, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	if pageSize > 0 {
		q = q.WithOffsetPagination(offset, pageSize)
	}

	// As aip132 parser doesn't allow "-" in the identifiers
	// we need to add quotation marks for the dynamic labels as they may have it.
	re := regexp.MustCompile(`labels\.([^\s]+)`)
	orderby = re.ReplaceAllString(orderby, "labels.`$1`")

	q, err = q.WithOrderByClause(orderby, "id")
	if err != nil {
		return nil, utils.InvalidOrderByError(err)
	}

	return q.Build(realms)
}

func buildGetColumnQuery(ctx context.Context, distinct bool, sqlTransformFunc string, table *queryutils.Table, column *queryutils.Column, realms []string) (*queryutils.Query, error) {
	q, _ := queryutils.NewQueryBuilder(table).WithSelectClause(distinct, sqlTransformFunc, column).WithFromClause().Build(realms)
	return q, nil
}

// buildGetUnnestedLabelsQuery constructs a query to retrieve all unique label keys and their possible values.
//
// This function uses a raw SQL query with PostgreSQL's JSONB functions (`jsonb_each` and `jsonb_array_elements_text`)
// to unnest the labels on the database side. This approach is significantly more performant than fetching the entire
// JSONB object for each device and processing it in the application. By offloading the JSON parsing and extraction
// to the database, we minimize data transfer and reduce the computational load on the application server.
func buildGetUnnestedLabelsQuery(ctx context.Context, table *queryutils.Table, realms []string) (*queryutils.Query, error) {
	q, err := queryutils.NewQueryBuilder(table).
		WithRawSelectClause(`
	SELECT
		key,
		value`).
		WithRawFromClause(fmt.Sprintf(`
	FROM
		"%s",
		jsonb_each(labels) AS t(key, value_obj),
		jsonb_array_elements_text(value_obj->'Values') as value`, table.Name)).
		WithGroupByClause("key, value").
		Build(realms)
	if err != nil {
		return nil, err
	}
	return q, nil
}

func buildCountDevicesQuery(ctx context.Context, filter string, realms []string) (*queryutils.Query, error) {
	q, err := queryutils.NewQueryBuilder(chromeostable.DevicesTable).WithRawSelectClause(`SELECT
			COUNT(*) AS total,
			COUNT(CASE WHEN state = 'DEVICE_STATE_LEASED' THEN 1 ELSE NULL END) AS leased,
			COUNT(CASE WHEN state = 'DEVICE_STATE_AVAILABLE' THEN 1 ELSE NULL END) AS available,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'ready' THEN 1 ELSE NULL END) AS ready,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_manual_repair' THEN 1 ELSE NULL END) AS needs_manual_repair,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_repair' THEN 1 ELSE NULL END) AS needs_repair,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'repair_failed' THEN 1 ELSE NULL END) AS repair_failed,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_deploy' THEN 1 ELSE NULL END) AS needs_deploy,
			COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_replacement' THEN 1 ELSE NULL END) AS needs_replacement
		`).WithFromClause().WithWhereClause(filter, nil)

	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	return q.Build(realms)
}
