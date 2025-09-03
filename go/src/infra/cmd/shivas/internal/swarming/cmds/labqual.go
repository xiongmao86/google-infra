// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/libs/fleet/admintask"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	"go.chromium.org/infra/libs/skylab/common/heuristics"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

type LabqualRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	latestVersion bool // uses the latest version of CIPD when scheduling. By default use prod.
	firmware      string
	os            string
	bbBuilder     string
	bbBucket      string
}

// LabqualCmd contains 'labqual' command specification
var LabqualCmd = &subcommands.Command{
	UsageLine: "labqual",
	ShortDesc: "Run Labqual on the DUT by name",
	LongDesc: `Run Labqual on the DUT by name.
	./shivas labqual <dut_name1> ...
	Schedule a swarming labqual task on the DUT to try to recover/labqual it.`,
	CommandRun: func() subcommands.CommandRun {
		c := &LabqualRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.latestVersion, "latest", false, "Use latest version of CIPD when scheduling. By default use prod.")
		c.Flags.StringVar(&c.firmware, "firmware", "", "Firmware image to use for qualification.")
		c.Flags.StringVar(&c.os, "os", "", "OS version to use for qualification.")
		c.Flags.StringVar(&c.bbBuilder, "builder", "labqual", "Buildbucket builder to use.")
		c.Flags.StringVar(&c.bbBucket, "bucket", "labpack_runner", "Buildbucket bucket to use.")
		return c
	},
}

// TODO: b/433569601 - Do-nothing method. Implement after crrev.com/c/6879127 is merged
func (c *LabqualRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *LabqualRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return errors.New("labqual: at least one host has to provided")
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := getNamespace(&c.envFlags)
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	e := c.envFlags.Env()
	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Fmt("labqual: %w", err)
	}
	bc, err := buildbucket.NewClient(ctx, hc, site.DefaultPRPCOptions(c.envFlags))
	if err != nil {
		return errors.Fmt("labqual: %w", err)
	}
	uc := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions(c.envFlags),
	})
	authOpts, err := c.authFlags.Options()
	if err != nil {
		return errors.Fmt("getting auth opts: %w", err)
	}
	sessionTag := fmt.Sprintf("admin-session:%s", uuid.New().String())
	for _, host := range args {
		host = heuristics.NormalizeBotNameToDeviceName(host)
		req := &admintask.LabqualTaskRequest{
			UnitName:  host,
			OsVersion: c.os,
			FwVersion: c.firmware,
			Task: admintask.Task{
				BuilderBucket: c.bbBucket,
				BuilderName:   c.bbBuilder,
				ExtraTags: []string{
					sessionTag,
					"task:labqual",
					utils.ShivasClientTag,
					"qs_account:unmanaged_p0",
				},
			},
		}
		var v buildbucket.CIPDVersion
		if c.latestVersion {
			v = buildbucket.CIPDLatest
		} else {
			v = buildbucket.CIPDProd
		}
		sc, err := utils.SchedukeClient(ctx, uc, authOpts, host)
		if err != nil {
			fmt.Fprintf(a.GetErr(), "Skipping %q because %s\n", host, err.Error())
			continue
		}
		client := &admintask.Client{
			AuthOptions:             &authOpts,
			SchedukeClient:          sc,
			BBClient:                bc,
			UFSClient:               uc,
			Version:                 v,
			AdminServiceAddress:     e.AdminService,
			InventoryServiceAddress: e.UnifiedFleetService,
		}
		res, err := client.ScheduleLabqualTask(ctx, req)
		if err != nil {
			fmt.Fprintf(a.GetErr(), "Skipping %q because %s\n", host, err.Error())
		} else {
			fmt.Fprintf(a.GetErr(), "%s: %s\n", host, res.TaskURL)
		}
	}
	utils.PrintTasksBatchLink(a.GetOut(), e.SwarmingService, sessionTag)
	return nil
}
