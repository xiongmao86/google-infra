// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/bbclient"
	"go.chromium.org/infra/libs/skylab/buildbucket"
)

func (frontend *FleetConsoleFrontend) ScheduleBuild(ctx context.Context, req *fleetconsolerpc.ScheduleBuildRequest) (_ *fleetconsolerpc.ScheduleBuildResponse, err error) {
	logging.Infof(ctx, "beginning of bb call")

	bbClient, clientErr := bbclient.CreateBBClient(ctx)
	if clientErr != nil {
		return nil, errors.Fmt("ScheduleBuild: failed to create bb client: %w", clientErr)
	}

	params := &buildbucket.ScheduleLabpackTaskParams{
		UnitID:         req.GetUnitId(),
		BuilderName:    req.GetBuilder(),
		BuilderBucket:  req.GetBucket(),
		BuilderProject: req.GetProject(),
	}

	buildURL, buildID, err := bbClient.CreateLabpackTask(ctx, params, nil)
	if err != nil {
		return nil, errors.Fmt("ScheduleBuild: failed to create labpack task: %w", err)
	}

	logging.Infof(ctx, "successfully scheduled build %d at %s", buildID, buildURL)

	return &fleetconsolerpc.ScheduleBuildResponse{
		BuildId:  buildID,
		BuildUrl: buildURL,
	}, nil
}
