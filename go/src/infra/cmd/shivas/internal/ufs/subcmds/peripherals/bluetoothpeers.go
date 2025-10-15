// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package peripherals

import (
	"fmt"
	"strings"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/shivas/cmdhelp"
	"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	lab "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
	rpc "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

var (
	AddBluetoothPeersCmd     = btpsCmd(actionAdd)
	ReplaceBluetoothPeersCmd = btpsCmd(actionReplace)
	DeleteBluetoothPeersCmd  = btpsCmd(actionDelete)
)

type action int

// btpsCmd creates command for adding, removing, or completely replacing Bluetooth peers on a DUT.
func btpsCmd(mode action) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "bluetooth-peers -dut {DUT name} -hostname {BTP hostname} [-hostname {BTP hostname}...]",
		ShortDesc: "Manage Bluetooth peers connect to a DUT",
		LongDesc:  cmdhelp.ManageBTPsLongDesc,
		CommandRun: func() subcommands.CommandRun {
			c := manageBTPsCmd{mode: mode}
			c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
			c.envFlags.Register(&c.Flags)
			c.commonFlags.Register(&c.Flags)

			c.Flags.StringVar(&c.dutName, "dut", "", "DUT name to update")
			c.Flags.Var(flag.StringSlice(&c.hostnames), "hostname", "hostname for Bluetooth peer, can be specified multiple times")
			c.Flags.StringVar(&c.newSpecsFile, "f", "", "File path to json file. Note: Can only use in replace action.")

			return &c
		},
	}
}

// manageBTPsCmd supports adding, replacing, or deleting BTPs.
type manageBTPsCmd struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	dutName   string
	hostnames []string
	hostsMap  map[string]*lab.BluetoothPeer // set of BluetoothPeer

	newSpecsFile string
	mode         action
}

// Run executed the BTP management subcommand. It cleans up passed flags and validates them.
func (c *manageBTPsCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.run(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// run implements the core logic for Run.
func (c *manageBTPsCmd) run(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.cleanAndValidateFlags(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, util.OSNamespace)

	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}

	client := rpc.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions(c.envFlags),
	})

	lse, err := client.GetMachineLSE(ctx, &rpc.GetMachineLSERequest{
		Name: util.AddPrefix(util.MachineLSECollection, c.dutName),
	})
	if err != nil {
		return err
	}
	if err := utils.IsDUT(lse); err != nil {
		return errors.Fmt("DUT name is not a chromeOS machine: %w", err)
	}

	var (
		peripherals = lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
		currentBTPs = peripherals.GetBluetoothPeers()
	)

	nb, err := c.newBTPs(currentBTPs)
	if err != nil {
		return err
	}
	if c.commonFlags.Verbose() {
		fmt.Println("New Bluetooth peers list", nb)
	}

	peripherals.BluetoothPeers = nb
	// TODO(b/226024082): Currently field masks are implemented in a limited way. Subsequent update
	// on UFS could add field masks for BTPs and then they could be included here.
	_, err = client.UpdateMachineLSE(ctx, &rpc.UpdateMachineLSERequest{MachineLSE: lse})
	return err
}

// newBTPs returns a new list of BTPs based on the action specified in c and current list.
func (c *manageBTPsCmd) newBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	switch c.mode {
	case actionAdd:
		return c.addBTPs(current)
	case actionReplace:
		if c.commonFlags.Verbose() {
			fmt.Println("Removing", current)
		}
		return c.replaceBTPs(current), nil
	case actionDelete:
		return c.deleteBTPs(current)
	default:
		return nil, errors.Fmt("unknown action %d", c.mode)
	}
}

// replaceBTPs returns a list of BTPs passed on the CLI.
func (c *manageBTPsCmd) replaceBTPs(current []*lab.BluetoothPeer) []*lab.BluetoothPeer {
	if len(c.hostsMap) != 0 {
		current = make([]*lab.BluetoothPeer, 0, len(c.hostsMap))
		for _, btpeer := range c.hostsMap {
			current = append(current, btpeer)
		}
	}
	return current
}

// addBTPs takes the current list of BTPs and returns a new list with BTPs specified in c added.
// It returns an error if a duplicate is specified.
func (c *manageBTPsCmd) addBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	for _, btp := range current {
		h := btp.GetRaspberryPi().GetHostname()
		if _, ok := c.hostsMap[h]; ok {
			return nil, errors.Fmt("BTP host %s already exists", h)
		}
	}
	for _, btpeer := range c.hostsMap {
		current = append(current, btpeer)
	}
	return current, nil
}

// deleteBTPs returns a new slice of BTPs by removing those specified in c from current.
// It returns an error if a non-existent BTP is attempted to be removed.
func (c *manageBTPsCmd) deleteBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	currentMap := make(map[string]*lab.BluetoothPeer)
	for _, btp := range current {
		currentMap[btp.GetRaspberryPi().GetHostname()] = btp
	}

	for _, h := range c.hostnames {
		if _, ok := currentMap[h]; !ok {
			return nil, errors.Fmt("BTP host %s does not exist", h)
		}
		delete(currentMap, h)
	}

	var ret []*lab.BluetoothPeer
	for _, btp := range currentMap {
		ret = append(ret, btp)
	}
	return ret, nil
}

const (
	errDUTMissing        = "'-dut' is required"
	errNoHostname        = "at least one '-hostname' is required"
	errDuplicateHostname = "duplicate hostname specified"
	errEmptyHostname     = "empty hostname"
)

var parseJSONFile = utils.ParseJSONFile

// cleanAndValidateFlags returns an error with the result of all validations. It strips whitespaces
// around hostnames and removes empty ones.
// BluetoothPeer objects are created/parsed and set in `c.hostsMap`.
func (c *manageBTPsCmd) cleanAndValidateFlags() error {
	var errStrs []string
	if len(c.dutName) == 0 {
		errStrs = append(errStrs, errDUTMissing)
	}
	if c.hostsMap == nil {
		c.hostsMap = make(map[string]*lab.BluetoothPeer, 0)
	}
	if c.newSpecsFile != "" {
		var jsonFileBtpeerObj lab.Peripherals
		if err := parseJSONFile(c.newSpecsFile, &jsonFileBtpeerObj); err != nil {
			return errors.Fmt("json parse error: %w", err)
		}
		for _, btpeer := range jsonFileBtpeerObj.GetBluetoothPeers() {
			if hostname := strings.TrimSpace(btpeer.GetRaspberryPi().GetHostname()); hostname == "" {
				return errors.Fmt("invalid BTP hostname. %s", btpeer)
			} else {
				c.hostsMap[hostname] = btpeer
			}
		}
	} else {
		var hostnames []string
		for _, h := range c.hostnames {
			h = strings.TrimSpace(h)

			// Empty hostname
			if len(h) == 0 {
				if c.commonFlags.Verbose() {
					fmt.Println("Empty hostname specified")
				}
				errStrs = append(errStrs, errEmptyHostname)
				continue
			}

			// Duplicate hostname
			if _, ok := c.hostsMap[h]; ok {
				if c.commonFlags.Verbose() {
					fmt.Println("Duplicate hostname specified:", h)
				}
				errStrs = append(errStrs, fmt.Sprintf("%s: %s", errDuplicateHostname, h))
				continue
			}
			c.hostsMap[h] = CreateBluetoothPeer(h)
			hostnames = append(hostnames, h)
		}
		c.hostnames = hostnames
		if len(c.hostnames) == 0 {
			errStrs = append(errStrs, errNoHostname)
		}
	}

	if len(errStrs) == 0 {
		return nil
	}

	return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s", strings.Join(errStrs, "\n"))
}

// CreateBluetoothPeer creates a *lab.BluetoothPeer object with initial working state.
func CreateBluetoothPeer(hostname string) *lab.BluetoothPeer {
	return &lab.BluetoothPeer{
		Device: &lab.BluetoothPeer_RaspberryPi{
			RaspberryPi: &lab.RaspberryPi{
				Hostname: hostname,
				State:    lab.PeripheralState_UNKNOWN,
			},
		},
	}
}
