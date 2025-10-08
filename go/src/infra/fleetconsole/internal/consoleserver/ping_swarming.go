// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"

	swarmingv2 "go.chromium.org/luci/swarming/proto/api_v2"
)

// PingSwarming pings the swarming service.
func (frontend *FleetConsoleFrontend) PingSwarming(ctx context.Context, req *fleetconsolerpc.PingSwarmingRequest) (_ *fleetconsolerpc.PingSwarmingResponse, err error) {
	swarmingClient, err := frontend.swarmingClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		return nil, errors.Fmt("ping swarming: %w", err)
	}

	resp, err2 := swarmingClient.ListBots(ctx, &swarmingv2.BotsRequest{Limit: 10})
	if err2 != nil {
		return nil, errors.Fmt("ping swarming: %w", err2)
	}
	logging.Infof(ctx, "found %d bots", len(resp.Items))
	return &fleetconsolerpc.PingSwarmingResponse{}, nil
}
