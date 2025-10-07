// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devboard

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/maruel/subcommands"
	"google.golang.org/genproto/protobuf/field_mask"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/shivas/cmdhelp"
	"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	chromeosLab "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// Regexp to enforce the input format
var servoHostPortRegexp = regexp.MustCompile(`^[a-zA-Z0-9\-\.]+:[0-9]+$`)

// defaultPools contains the list of pools used by default.
var defaultPools = []string{"DUT_POOL_QUOTA"}

// AddDevboardLSECmd adds a MachineLSE to the database.
var AddDevboardLSECmd = &subcommands.Command{
	UsageLine: "devboard-lse [options ...]",
	ShortDesc: "Add a devboard LSE",
	LongDesc:  cmdhelp.AddDevboardLSELongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &addDevboard{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		// Asset location fields
		c.Flags.StringVar(&c.zone, "zone", "", "Zone that the asset is in. "+cmdhelp.ZoneFilterHelpText)
		c.Flags.StringVar(&c.rack, "rack", "", "Rack that the asset is in.")

		// Devboard/MachineLSE common fields
		c.Flags.StringVar(&c.name, "name", "", "unique name for the devboard.")
		// Machine fields
		// crbug.com/1188488 showed us that it might be wise to add model/board during deployment if required.
		c.Flags.StringVar(&c.model, "model", "", "model of the DUT undergoing deployment. If not given, HaRT data is used. Fails if model is not known for the DUT")
		c.Flags.StringVar(&c.board, "board", "", "board of the DUT undergoing deployment. If not given, HaRT data is used. Fails if board is not known for the DUT")
		c.Flags.StringVar(&c.asset, "asset", "", "asset name for the machine.")
		c.Flags.Var(utils.CSVString(&c.pools), "pools", "comma separated pools to replace any existing ones assigned to the devboard.")
		c.Flags.StringVar(&c.state, "state", "", cmdhelp.StateHelp)
		c.Flags.StringVar(&c.description, "desc", "", "description for the machine.")
		c.Flags.StringVar(&c.logicalZone, "logicalzone", "", "Logical zone. "+cmdhelp.LogicalZoneHelpText)
		c.Flags.StringVar(&c.deploymentTicket, "ticket", "", "the deployment ticket for this machine.")
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Name(s) of tag(s). Can be specified multiple times.")
		c.Flags.StringVar(&c.hive, "hive", "", "Hive that the DUT belongs to. Example: satlab-abc123. If not provided, it will be inferred from the hostname.")

		// Devboard fields
		c.Flags.StringVar(&c.gscSerial, "gsc-serial", "", "serial number for the GSC.")
		c.Flags.StringVar(&c.debuggerSerial, "debugger-serial", "", "serial number for the debugger.")
		return c
	},
}

type addDevboard struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	// Asset location fields
	zone string
	rack string

	// Devboard/MachineLSE common fields
	board            string
	model            string
	deploymentTicket string
	tags             []string

	name           string
	asset          string
	gscSerial      string
	debuggerSerial string
	pools          []string
	state          string
	description    string
	logicalZone    string
	hive           string
}

// devboardDeployUFSParams contains all the data that are needed for deployment of a single devboard.
type devboardDeployUFSParams struct {
	Devboard *ufspb.MachineLSE // MachineLSE of the devboard to be updated
	Asset    *ufspb.Asset      // Asset underlying the Devboard being updated
	Paths    []string          // Update paths for the Asset being updated
}

func (c *addDevboard) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addDevboard) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, ufsUtil.OSNamespace)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s \n", e.UnifiedFleetService)
	}

	devboardParams, err := c.parseArgs()
	if err != nil {
		return err
	}

	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions(c.envFlags),
	})

	for _, param := range devboardParams {
		if len(param.Devboard.GetMachines()) == 0 {
			fmt.Printf("Failed to add devboard %s to UFS. It is not linked to any Asset(Machine).\n", param.Devboard.GetName())
			continue
		}
		if err := c.addDevboardToUFS(ctx, ic, param); err != nil {
			fmt.Printf("Failed to add devboard %s to UFS. %s\n", param.Devboard.GetName(), err.Error())
			// skip deployment
			continue
		}
	}
	return nil
}

func (c addDevboard) validateArgs() error {
	if c.asset == "" {
		return cmdlib.NewQuietUsageError(c.Flags, "Need asset name to create a devboard")
	}
	if err := validateDevboard(c.board, c.model, c.debuggerSerial, c.gscSerial); err != nil {
		return cmdlib.NewQuietUsageError(c.Flags, "%v", err.Error())
	}

	if c.zone != "" && !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(c.zone)) {
		return cmdlib.NewQuietUsageError(c.Flags, "Invalid zone %s", c.zone)
	}

	if c.logicalZone != "" && !ufsUtil.IsLogicalZone(c.logicalZone) {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid logical zone name, please check help info for '-logicalzone'.", c.logicalZone)
	}
	return nil
}

func validateDevboard(board string, model string, debugger string, gsc string) error {
	if debugger == "" {
		return fmt.Errorf("-debugger-serial must be specified")
	}
	if gsc == "" {
		return fmt.Errorf("-gsc-serial must be specified")
	}
	if _, err := ufsUtil.ToChromeosLabDevboardType(board); err != nil {
		return err
	}
	return nil
}

func (c *addDevboard) parseArgs() ([]*devboardDeployUFSParams, error) {
	// command line parameters
	devboardParams, err := c.initializeLSEAndAsset()
	if err != nil {
		return nil, err
	}
	return []*devboardDeployUFSParams{devboardParams}, nil
}

func (c *addDevboard) addDevboardToUFS(ctx context.Context, ic ufsAPI.FleetClient, param *devboardDeployUFSParams) error {
	// Attempt to update the changes to asset first.
	if err := c.updateAssetToUFS(ctx, ic, param.Asset, param.Paths); err != nil {
		return err
	}
	if !ufsUtil.ValidateTags(param.Devboard.Tags) {
		return fmt.Errorf("%s", ufsAPI.InvalidTags)
	}
	res, err := ic.CreateMachineLSE(ctx, &ufsAPI.CreateMachineLSERequest{
		MachineLSE:   param.Devboard,
		MachineLSEId: param.Devboard.GetName(),
	})
	if err != nil {
		fmt.Printf("Failed to add devboard %s to UFS. UFS add failed %s\n", param.Devboard.GetName(), err)
		return err
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
	fmt.Printf("Successfully added devboard to UFS: %s \n", res.GetName())
	return nil
}

func (c *addDevboard) initializeLSEAndAsset() (*devboardDeployUFSParams, error) {
	devboard := &ufspb.ChromeOSDeviceLSE_Devboard{
		Devboard: &chromeosLab.Devboard{},
	}
	lse := &ufspb.MachineLSE{
		Lse: &ufspb.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
				ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufspb.ChromeOSDeviceLSE{
						Device: devboard,
					},
				},
			},
		},
	}
	var name, board, model, debugger, gsc string
	var pools, machines []string

	// command line parameters
	name = c.name
	machines = []string{c.asset}
	pools = c.pools
	model = c.model
	board = c.board
	debugger = c.debuggerSerial
	gsc = c.gscSerial

	if model == "" {
		model = board
	}

	lse.Name = name
	// Hostname must be set to validate the proto even though
	// devboards don't have hostnames.
	lse.Hostname = name
	lse.GetChromeosMachineLse().GetDeviceLse().GetDevboard().Debugger = debugger
	lse.GetChromeosMachineLse().GetDeviceLse().GetDevboard().Gsc = gsc
	lse.GetChromeosMachineLse().GetDeviceLse().GetDevboard().DevboardType, _ = ufsUtil.ToChromeosLabDevboardType(board)

	lse.Machines = machines

	// Use the input params if available for all the options.
	lse.Description = c.description
	lse.DeploymentTicket = c.deploymentTicket
	lse.Tags = c.tags
	lse.ResourceState = ufsUtil.ToUFSState(c.state)
	lse.LogicalZone = ufsUtil.ToLogicalZone(c.logicalZone)

	if len(pools) > 0 && pools[0] != "" {
		lse.GetChromeosMachineLse().GetDeviceLse().GetDevboard().Pools = pools
	}

	// Get the updated asset and update paths
	asset, paths := utils.GenerateAssetUpdate(machines[0], model, board, c.zone, c.rack)
	return &devboardDeployUFSParams{
		Devboard: lse,
		Asset:    asset,
		Paths:    paths,
	}, nil
}

func parseServoHostnamePort(servo string) (string, int32, error) {
	var servoHostname string
	var servoPort int32
	servoHostnamePort := strings.Split(servo, ":")
	if len(servoHostnamePort) == 2 {
		servoHostname = servoHostnamePort[0]
		port, err := strconv.ParseInt(servoHostnamePort[1], 10, 32)
		if err != nil {
			return "", int32(0), err
		}
		servoPort = int32(port)
	} else {
		servoHostname = servoHostnamePort[0]
	}
	return servoHostname, servoPort, nil
}

func appendServoSetupPrefix(servoSetup string) string {
	return fmt.Sprintf("SERVO_SETUP_%s", servoSetup)
}

// updateAssetToUFS calls UpdateAsset API in UFS with asset and partial paths
func (c *addDevboard) updateAssetToUFS(ctx context.Context, ic ufsAPI.FleetClient, asset *ufspb.Asset, paths []string) error {
	if len(paths) == 0 {
		// If no update is available. Skip doing anything
		return nil
	}
	mask := &field_mask.FieldMask{
		Paths: paths,
	}
	_, err := ic.UpdateAsset(ctx, &ufsAPI.UpdateAssetRequest{
		Asset:      asset,
		UpdateMask: mask,
	})
	return err
}
