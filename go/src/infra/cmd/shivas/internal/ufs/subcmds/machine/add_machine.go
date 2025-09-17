// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package machine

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
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// AddMachineCmd add Machine to the system.
var AddMachineCmd = &subcommands.Command{
	UsageLine: "machine [Options...]",
	ShortDesc: "Add a machine(Hardware asset: ChromeBook, Bare metal server, Macbook.)",
	LongDesc:  cmdhelp.AddMachineLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &addMachine{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.newSpecsFile, "f", "", fmt.Sprintf(cmdhelp.MachineRegistrationFileText, strings.Join(mcsvFields, ",")))

		c.Flags.StringVar(&c.machineName, "name", "", "the name of the machine to add")
		c.Flags.StringVar(&c.zoneName, "zone", "", cmdhelp.ZoneHelpText)
		c.Flags.StringVar(&c.rackName, "rack", "", "the rack to add the machine to")
		c.Flags.StringVar(&c.assetTag, "asset", "", "the asset tag for this machine. This is unrelated to Asset entities")
		c.Flags.StringVar(&c.platform, "platform", "", "the platform of this machine")
		c.Flags.StringVar(&c.kvm, "kvm", "", "the name of the kvm that this machine uses")
		c.Flags.StringVar(&c.kvmPort, "kvm-port", "", "the port of the kvm that this machine uses")
		c.Flags.StringVar(&c.deploymentTicket, "ticket", "", "the deployment ticket for this machine")
		c.Flags.StringVar(&c.serialNumber, "serial", "", "the serial number for this machine")
		c.Flags.StringVar(&c.model, "model", "", "the model for this machine")
		c.Flags.StringVar(&c.cpuType, "cpu-type", "", "the cpu type for this machine")
		c.Flags.StringVar(&c.driveModel, "drive-model", "", "the drive type for this machine")
		c.Flags.StringVar(&c.storage, "storage", "0", "disk storage capacity in bytes assigned. "+cmdhelp.ByteUnitsAcceptedText)
		c.Flags.StringVar(&c.memory, "memory", "0", "amount of memory in bytes assigned. "+cmdhelp.ByteUnitsAcceptedText)
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Name(s) of tag(s). Can be specified multiple times.")
		return c
	},
}

type addMachine struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	newSpecsFile string

	machineName      string
	zoneName         string
	rackName         string
	serialNumber     string
	assetTag         string
	platform         string
	kvm              string
	kvmPort          string
	deploymentTicket string
	model            string
	cpuType          string
	driveModel       string
	storage          string
	memory           string
	tags             []string
}

var mcsvFields = []string{
	"name",
	"zone",
	"rack",
	"serial",
	"assettag",
	"platform",
	"kvm",
	"kvmport",
	"deploymentticket",
	"model",
	"cputype",
	"drivemodel",
	"storage",
	"memory",
	"tags",
}

func (c *addMachine) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addMachine) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace(nil, "")
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions(c.envFlags),
	})

	var machineRegistrationReq ufsAPI.MachineRegistrationRequest
	var reqs []*ufsAPI.MachineRegistrationRequest
	if c.newSpecsFile != "" {
		if utils.IsCSVFile(c.newSpecsFile) {
			reqs, err = c.parseMCSV()
			if err != nil {
				return err
			}
		} else {
			var machine ufspb.Machine
			if err = utils.ParseJSONFile(c.newSpecsFile, &machine); err != nil {
				return err
			}
			ufsZone := machine.GetLocation().GetZone()
			machine.Realm = ufsUtil.ToUFSRealm(ufsZone.String())
			machineRegistrationReq.Machine = &machine
		}
	} else {
		c.parseArgs(&machineRegistrationReq)
	}

	if len(reqs) == 0 {
		reqs = append(reqs, &machineRegistrationReq)
	}
	for _, r := range reqs {
		if !ufsUtil.ValidateTags(r.Machine.Tags) {
			fmt.Printf("Failed to add machine %s: %s\n", r.Machine.GetName(), ufsAPI.InvalidTags)
			continue
		}
		res, err := ic.MachineRegistration(ctx, r)
		if err != nil {
			fmt.Printf("Failed to add machine %s. %s\n", r.Machine.GetName(), err)
			continue
		}
		utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
		fmt.Println("Successfully added the machine: ", res.GetName())
	}
	return nil
}

// Populates given ufsAPI.MachineRegistrationRequest struct with the CLI
// arguments that the user
func (c *addMachine) parseArgs(req *ufsAPI.MachineRegistrationRequest) {
	ufsZone := ufsUtil.ToUFSZone(c.zoneName)
	req.Machine = &ufspb.Machine{
		Name: c.machineName,
		Location: &ufspb.Location{
			Zone: ufsZone,
			Rack: c.rackName,
		},
		Realm:        ufsUtil.ToUFSRealm(c.zoneName),
		Tags:         c.tags,
		SerialNumber: c.serialNumber,
		AssetTag:     c.assetTag,
	}
	if ufsUtil.IsInBrowserZone(ufsZone.String()) {
		req.Machine.Device = &ufspb.Machine_ChromeBrowserMachine{
			ChromeBrowserMachine: &ufspb.ChromeBrowserMachine{
				DisplayName:      c.machineName,
				ChromePlatform:   c.platform,
				DeploymentTicket: c.deploymentTicket,
				KvmInterface: &ufspb.KVMInterface{
					Kvm:      c.kvm,
					PortName: c.kvmPort,
				},
				RpmInterface: &ufspb.RPMInterface{},
			},
		}
	} else if ufsUtil.IsInAndroidZone(ufsZone.String()) {
		storageBytes, _ := utils.ConvertToBytes(c.storage)
		memoryBytes, _ := utils.ConvertToBytes(c.memory)
		req.Machine.Device = &ufspb.Machine_ServerMachine{
			ServerMachine: &ufspb.ServerMachine{
				Model:      c.model,
				Storage:    storageBytes,
				Memory:     memoryBytes,
				CpuType:    c.cpuType,
				DriveModel: c.driveModel,
				Device: &ufspb.ServerMachine_AndroidHostMachine{
					AndroidHostMachine: &ufspb.AndroidHostMachine{},
				},
			},
		}
	} else {
		req.Machine.Device = &ufspb.Machine_ChromeosMachine{
			ChromeosMachine: &ufspb.ChromeOSMachine{},
		}
	}
}

func (c *addMachine) validateArgs() error {
	if c.newSpecsFile != "" {
		if c.machineName != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON input file is already specified. '-name' cannot be specified at the same time.")
		}
		if c.rackName != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON input file is already specified. '-rack' cannot be specified at the same time.")
		}
		if c.zoneName != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON input file is already specified. '-zone' cannot be specified at the same time.")
		}
		if c.platform != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-platform' cannot be specified at the same time.")
		}
		if c.kvm != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON input file is already specified. '-kvm' cannot be specified at the same time.")
		}
		if c.deploymentTicket != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON input file is already specified. '-ticket' cannot be specified at the same time.")
		}
		if c.serialNumber != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-serial' cannot be specified at the same time.")
		}
		if c.assetTag != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-asset' cannot be specified at the same time.")
		}
		if c.model != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-model' cannot be specified at the same time.")
		}
		if c.storage != "0" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-storage' cannot be specified at the same time.")
		}
		if c.memory != "0" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-memory' cannot be specified at the same time.")
		}
		if c.cpuType != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-cpu-type' cannot be specified at the same time.")
		}
		if c.driveModel != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-drive-model' cannot be specified at the same time.")
		}
		if len(c.tags) > 0 {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-tags' cannot be specified at the same time.")
		}
	} else {
		if c.machineName == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-name' is required, no mode ('-f') is setup.")
		}
		if c.zoneName == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-zone' is required, no mode ('-f') is setup.")
		}
		if !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(c.zoneName)) {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid zone name, please check help info for '-zone'.", c.zoneName)
		}
		if _, err := utils.ConvertToBytes(c.memory); err != nil {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe -memory flag was used incorrectly: %w", err)
		}
		if _, err := utils.ConvertToBytes(c.storage); err != nil {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe -storage flag was used incorrectly: %w", err)
		}
	}
	return nil
}

// parseMCSV parses the MCSV file and returns machine requests
func (c *addMachine) parseMCSV() (reqs []*ufsAPI.MachineRegistrationRequest, err error) {
	records, err := utils.ParseMCSVFile(c.newSpecsFile)
	if err != nil {
		return nil, err
	}
	header := records[0]
	headerMap, err := utils.MapHeaders(mcsvFields, header)
	if err != nil {
		return nil, errors.WrapIf(err, "Error reading CSV header")
	}
	for i, rec := range records[1:] {
		req := &ufsAPI.MachineRegistrationRequest{
			Machine: &ufspb.Machine{
				Location: &ufspb.Location{},
			},
		}
		row := i + 2
		for _, name := range mcsvFields {
			value := rec[headerMap[name]]
			switch name {
			case "name":
				if value == "" {
					return nil, fmt.Errorf("Error in line %d.\n'name' is required", row)
				}
				req.Machine.Name = value
			case "zone":
				if value == "" {
					return nil, fmt.Errorf("Error in line %d.\n'zone' is required", row)
				}
				if !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(value)) {
					return nil, fmt.Errorf("Error in line %d.\n%s is not a valid zone name. %s", row, value, cmdhelp.ZoneFilterHelpText)
				}
				ufsZone := ufsUtil.ToUFSZone(value)
				req.Machine.Location.Zone = ufsZone
				req.Machine.Realm = ufsUtil.ToUFSRealm(value)
				if ufsUtil.IsInBrowserZone(ufsZone.String()) {
					req.Machine.Device = &ufspb.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &ufspb.ChromeBrowserMachine{
							DisplayName:  req.Machine.Name,
							KvmInterface: &ufspb.KVMInterface{},
							RpmInterface: &ufspb.RPMInterface{},
						},
					}
				} else if ufsUtil.IsInAndroidZone(ufsZone.String()) {
					req.Machine.Device = &ufspb.Machine_ServerMachine{
						ServerMachine: &ufspb.ServerMachine{
							Device: &ufspb.ServerMachine_AndroidHostMachine{
								AndroidHostMachine: &ufspb.AndroidHostMachine{},
							},
						},
					}
				} else {
					req.Machine.Device = &ufspb.Machine_ChromeosMachine{
						ChromeosMachine: &ufspb.ChromeOSMachine{},
					}
				}
			case "rack":
				if value == "" {
					return nil, fmt.Errorf("Error in line %d.\nNeed rack to create as asset. %s", row, name)
				}
				req.Machine.Location.Rack = value
			case "serial":
				req.Machine.SerialNumber = value
			case "assettag":
				req.Machine.AssetTag = value
			case "platform":
				if req.Machine.GetChromeBrowserMachine() != nil {
					req.Machine.GetChromeBrowserMachine().ChromePlatform = value
				}
			case "kvm":
				if req.Machine.GetChromeBrowserMachine() != nil {
					req.Machine.GetChromeBrowserMachine().GetKvmInterface().Kvm = value
				}
			case "kvmport":
				if req.Machine.GetChromeBrowserMachine() != nil {
					req.Machine.GetChromeBrowserMachine().GetKvmInterface().PortName = value
				}
			case "deploymentticket":
				if req.Machine.GetChromeBrowserMachine() != nil {
					req.Machine.GetChromeBrowserMachine().DeploymentTicket = value
				}
			case "model":
				if req.Machine.GetServerMachine() != nil {
					req.Machine.GetServerMachine().Model = value
				}
			case "cputype":
				if req.Machine.GetServerMachine() != nil {
					req.Machine.GetServerMachine().CpuType = value
				}
			case "drivemodel":
				if req.Machine.GetServerMachine() != nil {
					req.Machine.GetServerMachine().DriveModel = value
				}
			case "storage":
				if req.Machine.GetServerMachine() != nil {
					storageBytes, err := utils.ConvertToBytes(value)
					if err != nil {
						return nil, fmt.Errorf("Error in line %d.\nCould not parse 'storage' value %s: %w", row, value, err)
					}
					req.Machine.GetServerMachine().Storage = storageBytes
				}
			case "memory":
				if req.Machine.GetServerMachine() != nil {
					memoryBytes, err := utils.ConvertToBytes(value)
					if err != nil {
						return nil, fmt.Errorf("Error in line %d.\nCould not parse 'memory' value %s: %w", row, value, err)
					}
					req.Machine.GetServerMachine().Memory = memoryBytes
				}
			case "tags":
				tags := strings.Fields(value)
				if !ufsUtil.ValidateTags(tags) {
					return nil, fmt.Errorf("Error in line %d.\nCould not parse 'tags' value %s: %s", row, value, ufsAPI.InvalidTags)
				}
				req.Machine.Tags = tags
			default:
				return nil, fmt.Errorf("Error in line %d.\nUnknown field: %s", row, name)
			}
		}
		reqs = append(reqs, req)
	}
	return reqs, nil
}
