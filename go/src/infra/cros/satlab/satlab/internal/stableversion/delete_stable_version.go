// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "go.chromium.org/infra/appengine/crosskylabadmin/api/fleet/v1"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	"go.chromium.org/infra/cros/recovery/models"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/common/utils/misc"
)

// DeleteStableVersionCmd deletes a stable version entry.
var DeleteStableVersionCmd = &subcommands.Command{
	UsageLine: `delete-stable-version`,
	ShortDesc: `Delete the stable version using {board, model} or {hostname}. This only deletes satlab entries.`,
	CommandRun: func() subcommands.CommandRun {
		r := &deleteStableVersionRun{}

		r.authFlags.Register(&r.Flags, site.DefaultAuthOptions)
		r.envFlags.Register(&r.Flags)
		r.commonFlags.Register(&r.Flags)

		r.Flags.StringVar(&r.board, "board", "", `the board or build target (used with model)`)
		r.Flags.StringVar(&r.model, "model", "", `the model (used with board)`)
		r.Flags.StringVar(&r.hostname, "hostname", "", `the hostname (used by itself)`)
		r.Flags.BoolVar(&r.isDesktop, "desktop", false, `weather to delete Desktop OS version)`)
		r.Flags.BoolVar(&r.deleteFile, "all", false, `weather to remove all stable versions for given board/model)`)
		r.Flags.StringVar(&r.osType, "os-type", site.ChromeOSType, "type of operating system on the DUT")

		return r
	},
}

// DeleteStableVersionRun is the command for adminclient set-stable-version.
type deleteStableVersionRun struct {
	subcommands.CommandRunBase

	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	board      string
	model      string
	hostname   string
	isDesktop  bool
	deleteFile bool
	osType     string
}

// Run runs the command, prints the error if there is one, and returns an exit status.
func (c *deleteStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun calls a deleteStableVersion function based on whether the user is internal or external.
func (c *deleteStableVersionRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	if site.IsPartner() {
		return c.deleteStableVersionPartner()
	}
	return c.deleteStableVersionInternal(ctx, a)
}

// DeleteStableVersionPartner deletes local stable version.
func (c *deleteStableVersionRun) deleteStableVersionPartner() error {
	c.osType = preprocessOSType(c.osType, c.isDesktop)
	if err := c.validateBoardModelArgs(); err != nil {
		return err
	}
	if c.deleteFile {
		if err := c.deleteStableVersionBoardModelFile(); err != nil {
			return errors.Fmt("remove whole stable version file: %s", err)
		}
		fmt.Println("Successfully deleted local stable version file!")
		return nil
	}
	rvs, err := readStableVersionsFile(c.board, c.model)
	if err != nil {
		return err
	}
	if len(rvs.Versions) < 2 {
		if err := c.deleteStableVersionBoardModelFile(); err != nil {
			return errors.Fmt("remove whole stable version file: %w", err)
		}
		fmt.Println("Successfully deleted local stable version!")
		return nil
	}
	deleted_rv := false
	for i, rv := range rvs.Versions {
		if rv.DeviceType == c.osType {
			rvs.Versions = slices.Delete(rvs.Versions, i, i+1)
			deleted_rv = true
			break
		}
	}
	if !deleted_rv {
		return errors.Fmt("cannot find stable version for os-type: %s", c.osType)
	}
	fname := fmt.Sprintf("%s%s-%s.json", site.RecoveryVersionDirectory, rvs.Versions[0].Board, rvs.Versions[0].Model)
	if err := misc.WriteLocalStableVersionList(rvs, fname); err != nil {
		return errors.Fmt("re-write remaining stable versions: %w", err)
	}

	return nil
}

func (c *deleteStableVersionRun) deleteStableVersionBoardModelFile() error {
	if err := c.validateBoardModelArgs(); err != nil {
		return err
	}
	fname := fmt.Sprintf("%s%s-%s.json", site.RecoveryVersionDirectory, c.board, c.model)
	if err := os.Remove(fname); err != nil {
		return err
	}

	return nil
}

// DeleteStableVersionInternal creates a client, sends a DeleteStableVersion request, and prints the response.
func (c *deleteStableVersionRun) deleteStableVersionInternal(ctx context.Context, a subcommands.Application) error {
	newHostname, err := preprocessHostname(ctx, c.commonFlags, c.hostname, nil, nil)
	if err != nil {
		return errors.Annotate(err, "set stable version").Err()
	}
	c.hostname = newHostname

	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "delete stable version").Err()
	}

	host := c.envFlags.GetCrosAdmService()

	options := site.DefaultPRPCOptions

	invWithSVClient := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    host,
			Options: options,
		},
	)

	req := &fleet.DeleteSatlabStableVersionRequest{}
	if c.hostname == "" {
		req.Strategy = &fleet.DeleteSatlabStableVersionRequest_SatlabBoardModelDeletionCriterion{
			SatlabBoardModelDeletionCriterion: &fleet.SatlabBoardModelDeletionCriterion{
				Board: c.board,
				Model: c.model,
			},
		}
	} else {
		req.Strategy = &fleet.DeleteSatlabStableVersionRequest_SatlabHostnameDeletionCriterion{
			SatlabHostnameDeletionCriterion: &fleet.SatlabHostnameDeletionCriterion{
				Hostname: c.hostname,
			},
		}
	}

	resp, err := invWithSVClient.DeleteSatlabStableVersion(ctx, req)
	if err != nil {
		return errors.Annotate(err, "delete stable version").Err()
	}
	out, err := protojson.MarshalOptions{
		Indent: "    ",
	}.Marshal(resp)
	if err != nil {
		return errors.Annotate(err, "delete stable version").Err()
	}
	fmt.Fprintf(a.GetOut(), "%s\n", out)
	return nil
}

func (c *deleteStableVersionRun) validateBoardModelArgs() error {
	if c.board == "" {
		return errors.Reason("Please provide -board").Err()
	}
	if c.model == "" {
		return errors.Reason("Please provide -model").Err()
	}
	return nil
}

func readStableVersionsFile(board, model string) (*models.RecoveryVersionList, error) {
	fname := fmt.Sprintf("%s%s-%s.json", site.RecoveryVersionDirectory, board, model)
	fdata, err := os.ReadFile(fname)
	if err != nil {
		return &models.RecoveryVersionList{}, errors.Fmt("read stable version file: %w", err)
	}
	rvs := &models.RecoveryVersionList{}
	if err := json.Unmarshal(fdata, rvs); err != nil {
		return &models.RecoveryVersionList{}, errors.Fmt("unmarshal recovery version list: %w", err)
	}
	return rvs, nil
}
