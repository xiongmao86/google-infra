// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	swarmingv2 "go.chromium.org/luci/swarming/proto/api_v2"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/swarmingclient"
)

// PingSwarming pings the swarming service.
func (frontend *FleetConsoleFrontend) PingSwarming(ctx context.Context, req *fleetconsolerpc.PingSwarmingRequest) (*fleetconsolerpc.PingSwarmingResponse, error) {
	hosts := []string{
		swarmingclient.ChromeOSSwarmingURL,
		swarmingclient.ChromiumSwarmURL,
		swarmingclient.ChromeSwarmingURL,
	}

	for _, host := range hosts {
		swarmingClient, err := frontend.swarmingClient(ctx, host)
		if err != nil {
			return nil, errors.WrapIf(err, "ping swarming %s", host)
		}

		resp, err2 := swarmingClient.ListBots(ctx, &swarmingv2.BotsRequest{Limit: 10})
		if err2 != nil {
			return nil, errors.WrapIf(err2, "ping swarming %s", host)
		}
		logging.Infof(ctx, "found %d bots on %s", len(resp.Items), host)
	}

	return &fleetconsolerpc.PingSwarmingResponse{}, nil
}
