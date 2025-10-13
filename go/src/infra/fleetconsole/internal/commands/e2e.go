// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
	"go.chromium.org/infra/fleetconsole/internal/site"
)

// These tests should be understood to only be an aid to local development and should not be relied upon.
// This is because they are not run in CI or really enywere else.
// A proper solution to implement end to end tests is still in the works and this must be considered
// a temporary work around
var E2ECommand *subcommands.Command = &subcommands.Command{
	UsageLine: "e2e [options...]",
	ShortDesc: "run an e2e test",
	LongDesc:  "Run an e2e test locally.",
	CommandRun: func() subcommands.CommandRun {
		c := &e2eCommand{}
		c.Init()
		c.Flags.StringVar(&c.name, "name", "", "name of the test to run")
		return c
	},
}

type e2eCommand struct {
	site.Subcommand
	name string
}

// Run is the main entrypoint
func (c *e2eCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx)
	return c.Done(ctx, err)
}

func (c *e2eCommand) innerRun(ctx context.Context) error {
	if c.name == "" {
		return errors.New("-name is required")
	}
	switch c.name {
	case "ensure-no-nil-values-in-db":
		return consoleserver.EnsureNoNilValuesInDb(ctx)
	default:
		return fmt.Errorf("unknown test: %s", c.name)
	}
}
