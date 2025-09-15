// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicesdb

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	chromeosdevicestable "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb/chromeosdevicetable"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

// GetLabels gets all the dynamic labels and their possible values
func GetLabels(ctx context.Context, dbConn *sql.DB, table *queryutils.Table, realms []string) (map[string]*fleetconsolerpc.LabelValues, error) {
	defer func(start time.Time) {
		logging.Infof(ctx, "GetLabels took %s", time.Since(start))
	}(time.Now())
	query, err := buildGetUnnestedLabelsQuery(ctx, table, realms)
	if err != nil {
		return nil, err
	}
	rows, err := dbConn.QueryContext(ctx, query.Statement, query.Parameters...)
	if err != nil {
		return nil, errors.Fmt("failed to read labels: %w", err)
	}
	defer rows.Close()

	results := map[string]utils.Set[string]{}
	for rows.Next() {
		var (
			key   string
			value string
		)
		err := rows.Scan(
			&key,
			&value,
		)

		if err != nil {
			return nil, errors.Fmt("GetLabels: %w", err)
		}

		if _, ok := results[key]; !ok {
			results[key] = utils.Set[string]{}
		}
		if value != "" {
			results[key].Add(value)
		}
	}

	if err := rows.Close(); err != nil {
		return nil, errors.Fmt("GetLabels: %w", err)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Fmt("GetLabels: %w", err)
	}

	return utils.ConvertMapValues(results, func(in utils.Set[string]) *fleetconsolerpc.LabelValues {
		out := make([]string, 0, len(in))
		for v := range in {
			out = append(out, v)
		}

		// Ordering to have deterministic results
		slices.SortFunc(out, func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		})
		return &fleetconsolerpc.LabelValues{Values: out}
	}), nil
}

// GetBaseDimensions gets all the base dimensions and their possible values
func GetBaseDimensions(ctx context.Context, dbConn *sql.DB, table *queryutils.Table, realms []string) (map[string]*fleetconsolerpc.LabelValues, error) {
	defer func(start time.Time) {
		logging.Infof(ctx, "GetBaseDimensions took %s", time.Since(start))
	}(time.Now())
	results := map[string]*LabelValuesDAO{}

	for _, column := range table.Columns {
		if column == chromeosdevicestable.RealmColumn || column.Type == queryutils.ColumnTypeJSONB {
			continue
		}

		sqlFunc := ""
		if column.Type == queryutils.ColumnTypeArray {
			sqlFunc = "UNNEST"
		}
		query, err := buildGetColumnQuery(ctx, true, sqlFunc, table, column, realms)
		if err != nil {
			return nil, err
		}

		rows, err := dbConn.QueryContext(ctx, query.Statement, query.Parameters...)
		if err != nil {
			return nil, errors.Fmt("failed to read base dimensions: %w", err)
		}
		defer rows.Close()

		results[column.ExternalName] = &LabelValuesDAO{}
		values := []string{}
		for rows.Next() {
			var (
				value string
			)
			err := rows.Scan(
				&value,
			)

			if err != nil {
				return nil, errors.Fmt("GetBaseDimensions: %w", err)
			}

			if value != "" && (column != chromeosdevicestable.PortColumn || value != "0") {
				values = append(values, value)
			}
		}

		if err := rows.Close(); err != nil {
			return nil, errors.Fmt("GetBaseDimensions: %w", err)
		}

		if err := rows.Err(); err != nil {
			return nil, errors.Fmt("GetBaseDimensions: %w", err)
		}

		if len(values) > 0 {
			results[column.ExternalName].Values = values
		}
	}

	return utils.ConvertMapValues(results, func(in *LabelValuesDAO) *fleetconsolerpc.LabelValues {
		out := make([]string, 0, len(in.Values))
		out = append(out, in.Values...)

		// Ordering to have deterministic results
		slices.SortFunc(out, func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		})
		return &fleetconsolerpc.LabelValues{Values: out}
	}), nil
}
