// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/mallet/internal/site"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// SendHeartbeat subcommand: Send heartbeat for a device.
var SendHeartbeat = &subcommands.Command{
	UsageLine: "send-heartbeat <hostname>",
	ShortDesc: "Send heartbeat.",
	LongDesc:  `Send heartbeat.`,
	CommandRun: func() subcommands.CommandRun {
		c := &sendHeartbeatRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type sendHeartbeatRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
}

func (c *sendHeartbeatRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *sendHeartbeatRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 0 {
		return errors.New("send heartbeat doesn't take any positional arguments")
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "failed to create http client").Err()
	}

	uc := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    c.envFlags.Env().UFSService,
		Options: site.UFSPRPCOptions,
	})

	if _, err := uc.SendHeartbeat(ctx, &ufsAPI.SendHeartbeatRequest{}); err != nil {
		return errors.Annotate(err, "failed to send heartbeat").Err()
	}

	fmt.Fprintf(a.GetOut(), "Successfully sent heartbeat")
	return nil
}
