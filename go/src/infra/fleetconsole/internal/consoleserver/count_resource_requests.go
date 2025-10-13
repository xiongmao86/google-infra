// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"time"

	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/bigqueryclient"
	"go.chromium.org/infra/fleetconsole/internal/consoleserver/rri"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func (frontend *FleetConsoleFrontend) CountResourceRequests(ctx context.Context, req *fleetconsolerpc.CountResourceRequestsRequest) (_ *fleetconsolerpc.CountResourceRequestsResponse, err error) {
	bqClient, err := bigqueryclient.NewBQClient(ctx, "chrome-fleet-analytics")
	if err != nil {
		logging.Infof(ctx, "Error instantiating a new BigQuery client")
		return nil, err
	}

	var total, ffInProgress, ffComplete, msInProgress, buildInProgress, qaInProgress, configInProgress any

	queryBuilder := queryutils.NewQueryBuilder(rri.GetResourceRequestsTable(frontend.IsProdEnvironment())).
		SetSqlLangType(queryutils.BigQueryLangType).
		WithCustomSelectClause(
			queryutils.CountAll(&total),
			queryutils.CountIf(rri.FulfillmentStatusColumn, &ffInProgress).Equals(rri.InProgressStatus),
			queryutils.CountIf(rri.FulfillmentStatusColumn, &ffComplete).Equals(rri.CompleteStatus),
			queryutils.CountIf(rri.MaterialSourcingStatusColumn, &msInProgress).Equals(rri.InProgressStatus),
			queryutils.CountIf(rri.BuildStatusColumn, &buildInProgress).Equals(rri.InProgressStatus),
			queryutils.CountIf(rri.QAStatusColumn, &qaInProgress).Equals(rri.InProgressStatus),
			queryutils.CountIf(rri.ConfigStatusColumn, &configInProgress).Equals(rri.InProgressStatus))

	queryBuilder, err = queryBuilder.WithWhereClause(req.GetFilter(), nil)

	if err != nil {
		logging.Errorf(ctx, "failed to build where clause: %v", err)
		return nil, err
	}

	query, reader, err := queryBuilder.ToBigQueryQuery(bqClient)

	if err != nil {
		logging.Errorf(ctx, "failed to build query: %v", err)
		return nil, err
	}

	ctx, cancel := context.WithDeadline(ctx, time.Now().Add(5*time.Second))
	defer cancel()
	it, err := query.Read(ctx)
	if err != nil {
		logging.Errorf(ctx, "fetching resource requests from big query failed: %v", err)
		return nil, err
	}

	err = reader.ReadNext(it)

	if err != nil {
		logging.Errorf(ctx, "fetching resource requests from big query failed: %v", err)
		return nil, err
	}

	return &fleetconsolerpc.CountResourceRequestsResponse{
		Total:            safeToInt32(total), // counts are expected to be nil when the result set was empty (e.g. due to disjoint filters)
		InProgress:       safeToInt32(ffInProgress),
		Completed:        safeToInt32(ffComplete),
		MaterialSourcing: safeToInt32(msInProgress),
		Build:            safeToInt32(buildInProgress),
		Qa:               safeToInt32(qaInProgress),
		Config:           safeToInt32(configInProgress),
	}, nil
}

func safeToInt32(v any) int32 {
	if v == nil {
		return 0
	}
	return int32(v.(int64))
}
