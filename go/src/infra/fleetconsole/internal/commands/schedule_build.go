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

// ScheduleBuildCommand tries to ping the database.
var ScheduleBuildCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "schedule-build [options...]",
	ShortDesc: "schedule a build using Buildbucket",
	LongDesc:  "schedule a build using Buildbucket",
	CommandRun: func() subcommands.CommandRun {
		c := &scheduleBuildCommand{}
		c.Init()
		c.Flags.StringVar(&c.unitID, "unit-id", "", "Unit ID to schedule the build against.")
		c.Flags.StringVar(&c.builder, "builder", "labpack_builder", "Builder name.")
		c.Flags.StringVar(&c.bucket, "bucket", "labpack_runner", "Bucket name.")
		c.Flags.StringVar(&c.project, "project", "chromeos", "Project name.")
		return c
	},
}

type scheduleBuildCommand struct {
	site.Subcommand
	unitID  string
	builder string
	bucket  string
	project string
}

// Run is the main entrypoint to pinging the DB.
func (c *scheduleBuildCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *scheduleBuildCommand) innerRun(ctx context.Context, a subcommands.Application, _ []string, _ subcommands.Env) error {
	if c.unitID == "" {
		return errors.New("schedule build - unit-id is required")
	}
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.WrapIf(err, "schedule build - getting host")
	}
	client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Second)
	if err != nil {
		return errors.WrapIf(err, "schedule build - creating console client")
	}

	req := &fleetconsolerpc.ScheduleBuildRequest{
		UnitId:  c.unitID,
		Builder: c.builder,
		Bucket:  c.bucket,
		Project: c.project,
	}

	resp, err := client.ScheduleBuild(ctx, req)
	if err != nil {
		return errors.WrapIf(err, "schedule build - calling ScheduleBuild")
	}
	showProto(a.GetOut(), resp)
	return nil
}
