// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/site"
)

// RpcUpdateAndroidDevicesCommand tries to ping the database.
var RpcUpdateAndroidDevicesCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "rpc-update-android-devices [options...]",
	ShortDesc: "rpc-update-android-devices the db",
	LongDesc:  "rpc-update-android-devices the db",
	CommandRun: func() subcommands.CommandRun {
		c := &rpcUpdateAndroidDevicesCommand{}
		c.Init()
		return c
	},
}

type rpcUpdateAndroidDevicesCommand struct {
	site.Subcommand
}

// Run is the main entrypoint to pinging the DB.
func (c *rpcUpdateAndroidDevicesCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *rpcUpdateAndroidDevicesCommand) innerRun(ctx context.Context, a subcommands.Application, _ []string, _ subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Fmt("update-android-devices - getting host: %w", err)
	}
	client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Second)
	if err != nil {
		return errors.Fmt("update-android-devices - creating console client: %w", err)
	}
	resp, err := client.UpdateAndroidDevices(ctx, &fleetconsolerpc.UpdateAndroidDevicesRequest{})
	if err != nil {
		return errors.Fmt("update-android-devices - calling PingDB: %w", err)
	}
	showProto(a.GetOut(), resp)
	return nil
}
