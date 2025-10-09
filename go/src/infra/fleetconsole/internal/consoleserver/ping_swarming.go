// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/logging"
	swarmingv2 "go.chromium.org/luci/swarming/proto/api_v2"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/swarmingclient"
)

// PingSwarming pings the swarming service.
func (frontend *FleetConsoleFrontend) PingSwarming(ctx context.Context, req *fleetconsolerpc.PingSwarmingRequest) (*fleetconsolerpc.PingSwarmingResponse, error) {
	host := req.Host
	if host == "" {
		host = swarmingclient.ChromeOSSwarmingURL
	}

	swarmingClient, err := frontend.swarmingClient(ctx, host)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create swarming client: %v", err)
	}

	resp, err := swarmingClient.ListBots(ctx, &swarmingv2.BotsRequest{Limit: 10})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list bots: %v", err)
	}

	logging.Infof(ctx, "found %d bots on %s", len(resp.Items), host)
	return &fleetconsolerpc.PingSwarmingResponse{}, nil
}
