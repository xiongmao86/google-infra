// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/site"
)

// PingSwarmingCommand pings swarming, via the Console UI server by default.
var PingSwarmingCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "ping-swarming [options...] [host...]",
	ShortDesc: "ping swarming through a fleet console instance",
	LongDesc:  "Ping swarming through a fleet console instance.",
	CommandRun: func() subcommands.CommandRun {
		c := &pingSwarmingCommand{}
		c.Init()
		return c
	},
}

type pingSwarmingCommand struct {
	site.Subcommand
}

// Run is the main entrypoint to the ping.
func (c *pingSwarmingCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *pingSwarmingCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, _ subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Fmt("ping: %w", err)
	}
	client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Second)
	if err != nil {
		return errors.Fmt("ping: %w", err)
	}

	hosts := args
	if len(hosts) == 0 {
		hosts = []string{""}
	}

	successes := []string{}
	failures := make(map[string]error)

	for _, h := range hosts {
		_, err := client.PingSwarming(ctx, &fleetconsolerpc.PingSwarmingRequest{Host: h})
		pingHost := h
		if h == "" {
			pingHost = "chromeos-swarming.appspot.com"
		}

		if err != nil {
			failures[pingHost] = err
		} else {
			successes = append(successes, pingHost)
		}
	}

	fmt.Println("--- Ping Results ---")
	for _, h := range successes {
		fmt.Printf("OK:   %s\n", h)
	}
	for h, err := range failures {
		fmt.Printf("FAIL: %s (%s)\n", h, err)
	}

	if len(failures) > 0 {
		return errors.New("one or more pings failed")
	}
	return nil
}
