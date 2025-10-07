// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servod

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/cros/recovery/docker"
	"go.chromium.org/infra/cros/satlab/common/satlabcommands"
	"go.chromium.org/infra/cros/satlab/common/services/ufs"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
)

// StartServodCmd is the command that will start a servod container
var StopServodCmd = &subcommands.Command{
	UsageLine: "stop -host <hostname> [options ...]",
	ShortDesc: "starts servod container",
	LongDesc:  "Starts servod container",
	CommandRun: func() subcommands.CommandRun {
		c := &stopServodRun{}
		c.commonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.Flags.StringVar(&c.host, "host", "", "Hostname of DUT")
		c.Flags.StringVar(&c.servodContainerName, "servod-container-name", "", "Optional: name of servod container; will be fetched from UFS if not provided")
		return c
	},
}

// stopServodRun struct contains the arguments for the servod command
type stopServodRun struct {
	subcommands.CommandRunBase
	commonFlags         site.CommonFlags
	envFlags            site.EnvFlags
	authFlags           authcli.Flags
	host                string
	servodContainerName string
}

// Run is what is called when a user inputs the stopServodRun command
func (c *stopServodRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// innerRun contains the actual logic of the stopServodRun command
func (c *stopServodRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, c.envFlags.GetNamespace())
	dhbSatlabID := c.commonFlags.SatlabID
	if dhbSatlabID == "" {
		var err error
		dhbSatlabID, err = satlabcommands.GetDockerHostBoxIdentifier(ctx, &executor.ExecCommander{})
		if err != nil {
			return err
		}
	}
	if err := c.validate(args); err != nil {
		return err
	}

	if err := c.setup(ctx, dhbSatlabID, createClient); err != nil {
		return err
	}

	d, err := docker.NewClient(ctx)
	if err != nil {
		return err
	}

	return c.runCmdWithClients(ctx, d)
}

// setup if a user provides the hostname without the `container name`, we will try to fetch the `container name` from UFS.
func (c *stopServodRun) setup(ctx context.Context, dhbSatlabID string, clientFactory func(context.Context, string, *authcli.Flags) (ufs.UFSClient, error)) error {
	if c.host != "" {
		c.host = site.GetFullyQualifiedHostname(c.commonFlags.SatlabID, dhbSatlabID, site.Satlab, c.host)

		ef := c.envFlags
		client, err := clientFactory(ctx, ef.GetUFSService(), &c.authFlags)
		if err != nil {
			return err
		}

		// if user specifies container name, trust them, otherwise go to UFS to check the expected container name
		containerName := c.servodContainerName
		if containerName == "" {
			ufsMetadata, err := fetchMetadataFromUFS(ctx, client, c.host)
			if err != nil {
				return err
			}
			c.servodContainerName = ufsMetadata.servodContainerName
		}

		if c.servodContainerName == "" {
			return fmt.Errorf("can't get the container name by the hostname %s from UFS or user input", c.host)
		}
	}

	return nil
}

// runCmdWithClients tried to stop the docker container by the given name.
func (c *stopServodRun) runCmdWithClients(ctx context.Context, d DockerClient) error {
	err := d.Remove(ctx, c.servodContainerName, true)
	return err
}

// validate validates input arguments
// We primarily care that a) host is not empty and b) host is in the right format (satlab-<dhb_id>-<host>)
func (c *stopServodRun) validate(positionalArgs []string) error {
	// ensures we did not receive positional args
	if len(positionalArgs) > 0 {
		return errors.New("Got unexpected positional args, for usage see: satlab servo help stop")
	}

	// Ensures the host or required field is provided.
	if c.host == "" && c.servodContainerName == "" {
		return errors.New("-host <hostname> is required")
	}

	return nil
}
