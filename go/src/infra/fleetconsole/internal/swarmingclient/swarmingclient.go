// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package swarmingclient provides a client for interacting with the swarming API.
package swarmingclient

import (
	"context"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	swarmingv2 "go.chromium.org/luci/swarming/proto/api_v2"
	swarminggrpcpb "go.chromium.org/luci/swarming/proto/api_v2/grpcpb"
)

const (
	// ChromeOSSwarmingURL is the URL for the chromeos swarming service.
	ChromeOSSwarmingURL = "chromeos-swarming.appspot.com"
	// ChromiumSwarmURL is the URL for the chromium swarm service.
	ChromiumSwarmURL = "chromium-swarm.appspot.com"
	// ChromeSwarmingURL is the URL for the chrome swarming service.
	ChromeSwarmingURL = "chrome-swarming.appspot.com"
)

// Client is a client for the swarming service.
type Client = swarminggrpcpb.BotsClient

// NewClient returns a new swarming client.
func NewClient(ctx context.Context, host string, authFlags *authcli.Flags) (Client, error) {
	authOpts, err := authFlags.Options()
	if err != nil {
		return nil, err
	}
	httpClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts).Client()
	if err != nil {
		return nil, err
	}
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: host,
		Options: &prpc.Options{
			Insecure:  false,
			UserAgent: "fleet-console",
		},
	}
	return swarminggrpcpb.NewBotsClient(prpcClient), nil
}

// GetAllBots gets all the bots from the swarming service.
func GetAllBots(ctx context.Context, client Client, dimensions []*swarmingv2.StringPair) ([]*swarmingv2.BotInfo, error) {
	var bots []*swarmingv2.BotInfo
	cursor := ""
	for {
		resp, err := client.ListBots(ctx, &swarmingv2.BotsRequest{
			Dimensions: dimensions,
			Cursor:     cursor,
			Limit:      1000,
		})
		if err != nil {
			return nil, errors.WrapIf(err, "failed to list bots")
		}
		bots = append(bots, resp.Items...)
		cursor = resp.Cursor
		if cursor == "" {
			break
		}
	}
	return bots, nil
}
