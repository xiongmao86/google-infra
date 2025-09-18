// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package attacheddevicemachine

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

// AddAttachedDeviceMachineCmd gets the attached device machine for a given name.
var AddAttachedDeviceMachineCmd = &subcommands.Command{
	UsageLine:  "attached-device-machine ...",
	ShortDesc:  "Add attached device machine details by filters",
	LongDesc:   cmdhelp.AddADMText,
	CommandRun: addADMCommandRun,
}

// AddADMCmd is an alias to AddAttachedDeviceMachineCmd
var AddADMCmd = &subcommands.Command{
	UsageLine:  "adm ...",
	ShortDesc:  "Add attached device machine details by filters",
	LongDesc:   cmdhelp.AddADMText,
	CommandRun: addADMCommandRun,
}

func addADMCommandRun() subcommands.CommandRun {
	c := &addAttachedDeviceMachine{}
	c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
	c.envFlags.Register(&c.Flags)
	c.commonFlags.Register(&c.Flags)

	c.Flags.StringVar(&c.newSpecsFile, "f", "", fmt.Sprintf(cmdhelp.ADMRegistrationFileText, strings.Join(mcsvFields, ",")))

	c.Flags.StringVar(&c.machineName, "name", "", "The name of the attached device machine to add.")
	c.Flags.StringVar(&c.zoneName, "zone", "", cmdhelp.ZoneHelpText)
	c.Flags.StringVar(&c.rackName, "rack", "", "The rack to add the attached device machine to.")
	c.Flags.StringVar(&c.serialNumber, "serial", "", "The serial number for this attached device machine.")
	c.Flags.StringVar(&c.manufacturer, "man", "", "The manufacturer for this attached device machine.")
	c.Flags.StringVar(&c.deviceType, "devicetype", "", "The device type for this attached device machine. "+cmdhelp.AttachedDeviceTypeHelpText)
	c.Flags.StringVar(&c.buildTarget, "build-target", "", "The build target for this attached device machine.")
	c.Flags.StringVar(&c.model, "model", "", "The model for this attached device machine.")
	c.Flags.StringVar(&c.revision, "revision", "", "The revision for this attached device machine.")
	c.Flags.StringVar(&c.chipId, "chip-id", "", "The chip id for this attached device machine.")
	c.Flags.StringVar(&c.imei1, "imei1", "", "IMEI 1 for this attached device machine.")
	c.Flags.StringVar(&c.imei2, "imei2", "", "IMEI 2 for this attached device machine.")
	c.Flags.StringVar(&c.batteryStatus, "battery-status", "", "The battery status for this attached device machine."+cmdhelp.BatteryStatusHelpText)
	c.Flags.StringVar(&c.storageMan, "storage-man", "", "The storage manufacturer for this attached device machine.")
	c.Flags.StringVar(&c.storageCap, "storage-cap", "", "The storage capacity for this attached device machine in bytes assigned. "+cmdhelp.ByteUnitsAcceptedText)
	c.Flags.Var(flag.StringSlice(&c.simTypes), "sim-type", "Sim type(s) for this attached device machine. Can be specified multiple times."+cmdhelp.SimTypeHelpText)
	c.Flags.StringVar(&c.simEid, "eid", "", "The sim EID for this attached device machine.")
	c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Name(s) of tag(s). Can be specified multiple times.")
	return c
}

type addAttachedDeviceMachine struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
	outputFlags site.OutputFlags

	newSpecsFile string

	machineName   string
	zoneName      string
	rackName      string
	tags          []string
	serialNumber  string
	manufacturer  string
	deviceType    string
	buildTarget   string
	model         string
	revision      string
	chipId        string
	imei1         string
	imei2         string
	batteryStatus string
	storageMan    string
	storageCap    string
	simTypes      []string
	simEid        string
}

var mcsvFields = []string{
	"name",
	"zone",
	"rack",
	"serial",
	"manufacturer",
	"devicetype",
	"buildtarget",
	"model",
	"revision",
	"chipid",
	"imei1",
	"imei2",
	"batterystatus",
	"storageman",
	"storagecap",
	"simtypes",
	"simeid",
	"tags",
}

func (c *addAttachedDeviceMachine) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addAttachedDeviceMachine) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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
				return errors.Fmt("failed to parse CSV file: %w", err)
			}
		} else {
			var machine ufspb.Machine
			if err = utils.ParseJSONFile(c.newSpecsFile, &machine); err != nil {
				return errors.Fmt("failed to parse JSON file: %w", err)
			}
			ufsZone := machine.GetLocation().GetZone()
			machine.Realm = ufsUtil.ToUFSRealm(ufsZone.String())
			machineRegistrationReq.Machine = &machine
			reqs = append(reqs, &machineRegistrationReq)
		}
	} else {
		c.parseArgs(&machineRegistrationReq)
		reqs = append(reqs, &machineRegistrationReq)
	}

	var errs []error
	for _, r := range reqs {
		if !ufsUtil.ValidateTags(r.Machine.Tags) {
			errs = append(errs, errors.Fmt("Failed to add attached device machine %s: %s\n", r.Machine.GetName(), ufsAPI.InvalidTags))
			continue
		}
		res, err := ic.MachineRegistration(ctx, r)
		if err != nil {
			errs = append(errs, errors.Fmt("Failed to add attached device machine %s. %s\n", r.Machine.GetName(), err))
			continue
		}
		utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
		fmt.Println("Successfully added the attached device machine: ", res.GetName())
	}
	return errors.Join(errs...)
}

func (c *addAttachedDeviceMachine) parseArgs(req *ufsAPI.MachineRegistrationRequest) {
	ufsZone := ufsUtil.ToUFSZone(c.zoneName)
	capacityBytes, _ := utils.ConvertToBytes(c.storageCap)
	types := make([]ufspb.AttachedDevice_SIM_SIMType, 0, len(c.simTypes))
	for _, t := range c.simTypes {
		types = append(types, ufsUtil.ToAttachedDeviceSimType(t))
	}
	req.Machine = &ufspb.Machine{
		Name: c.machineName,
		Location: &ufspb.Location{
			Zone: ufsZone,
			Rack: c.rackName,
		},
		Realm:        ufsUtil.ToUFSRealm(c.zoneName),
		Tags:         c.tags,
		SerialNumber: c.serialNumber,
		Device: &ufspb.Machine_AttachedDevice{
			AttachedDevice: &ufspb.AttachedDevice{
				Manufacturer:  c.manufacturer,
				DeviceType:    ufsUtil.ToUFSAttachedDeviceType(c.deviceType),
				BuildTarget:   c.buildTarget,
				Model:         c.model,
				Revision:      c.revision,
				ChipId:        c.chipId,
				Imei1:         c.imei1,
				Imei2:         c.imei2,
				BatteryStatus: ufsUtil.ToBatteryStatus(c.batteryStatus),
				Storage: &ufspb.AttachedDevice_Storage{
					Manufacturer: c.storageMan,
					Capacity:     capacityBytes,
				},
				Sim: &ufspb.AttachedDevice_SIM{
					Types: types,
					Eid:   c.simEid,
				},
			},
		},
	}
}

func (c *addAttachedDeviceMachine) validateArgs() error {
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
		if c.serialNumber != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-serial' cannot be specified at the same time.")
		}
		if c.manufacturer != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-man' cannot be specified at the same time.")
		}
		if c.deviceType != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-devicetype' cannot be specified at the same time.")
		}
		if c.buildTarget != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-build-target' cannot be specified at the same time.")
		}
		if c.model != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-model' cannot be specified at the same time.")
		}
		if len(c.tags) > 0 {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-tags' cannot be specified at the same time.")
		}
		if c.revision != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-revision' cannot be specified at the same time.")
		}
		if c.chipId != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-chip-id' cannot be specified at the same time.")
		}
		if c.imei1 != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-imei1' cannot be specified at the same time.")
		}
		if c.imei2 != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-imei2' cannot be specified at the same time.")
		}
		if c.batteryStatus != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-battery-status' cannot be specified at the same time.")
		}
		if c.storageMan != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-storage-man' cannot be specified at the same time.")
		}
		if c.storageCap != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-storage-cap' cannot be specified at the same time.")
		}
		if len(c.simTypes) > 0 {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-sim-type' cannot be specified at the same time.")
		}
		if c.simEid != "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe JSON mode is specified. '-sim-eid' cannot be specified at the same time.")
		}
	} else {
		if c.machineName == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-name' is required, no mode ('-f') is setup.")
		}
		if c.zoneName == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-zone' is required, no mode ('-f') is setup.")
		}
		if c.serialNumber == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-serial' is required, no mode ('-f') is setup.")
		}
		if c.manufacturer == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-man' is required, no mode ('-f') is setup.")
		}
		if c.deviceType == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-devicetype' is required, no mode ('-f') is setup.")
		}
		if c.deviceType != "" && !ufsUtil.IsAttachedDeviceType(c.deviceType) {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid attached device type, please check help info for '-devicetype'.", c.deviceType)
		}
		if c.model == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-model' is required, no mode ('-f') is setup.")
		}
		if _, err := utils.ConvertToBytes(c.storageCap); err != nil {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe -storage-cap flag was used incorrectly: %w", err)
		}
		if c.batteryStatus != "" && !ufsUtil.IsBatteryStatus(c.batteryStatus) {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid battery status, please check help info for '-battery-status'.", c.batteryStatus)
		}
		if len(c.simTypes) > 0 {
			for _, t := range c.simTypes {
				if !ufsUtil.IsAttachedDeviceSimType(t) {
					return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid sim type, please check help info for '-sim-type'.", t)
				}
			}
		}
		if !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(c.zoneName)) {
			return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%s is not a valid zone name, please check help info for '-zone'.", c.zoneName)
		}
	}
	return nil
}

// parseMCSV parses the MCSV file and returns machine requests
func (c *addAttachedDeviceMachine) parseMCSV() (reqs []*ufsAPI.MachineRegistrationRequest, err error) {
	records, err := utils.ParseMCSVFile(c.newSpecsFile)
	if err != nil {
		return nil, err
	}
	header := records[0]
	headerMap, err := utils.MapHeaders(mcsvFields, header)
	if err != nil {
		return nil, errors.WrapIf(err, "error reading CSV header")
	}
	for i, rec := range records[1:] {
		req := &ufsAPI.MachineRegistrationRequest{
			Machine: &ufspb.Machine{
				Location: &ufspb.Location{},
				Device: &ufspb.Machine_AttachedDevice{
					AttachedDevice: &ufspb.AttachedDevice{
						Storage: &ufspb.AttachedDevice_Storage{},
						Sim:     &ufspb.AttachedDevice_SIM{},
					},
				},
			},
		}
		row := i + 2 // index 0 in the slice == row 2 in the spreadsheet
		for _, name := range mcsvFields {
			value := rec[headerMap[name]]
			switch name {
			case "name":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'name' is required", row)
				}
				req.Machine.Name = value
			case "zone":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'zone' is required", row)
				}
				if !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(value)) {
					return nil, fmt.Errorf("error in line %d. %s is not a valid zone name. %s", row, value, cmdhelp.ZoneFilterHelpText)
				}
				ufsZone := ufsUtil.ToUFSZone(value)
				req.Machine.Location.Zone = ufsZone
				req.Machine.Realm = ufsUtil.ToUFSRealm(value)
			case "rack":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'rack' is required", row)
				}
				req.Machine.Location.Rack = value
			case "serial":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'serial' is required", row)
				}
				req.Machine.SerialNumber = value
			case "manufacturer":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'manufacturer' is required", row)
				}
				req.Machine.GetAttachedDevice().Manufacturer = value
			case "devicetype":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'devicetype' is required", row)
				}
				if !ufsUtil.IsAttachedDeviceType(value) {
					return nil, fmt.Errorf("error in line %d. Invalid 'devicetype' value %s", row, value)
				}
				req.Machine.GetAttachedDevice().DeviceType = ufsUtil.ToUFSAttachedDeviceType(value)
			case "buildtarget":
				req.Machine.GetAttachedDevice().BuildTarget = value
			case "model":
				if value == "" {
					return nil, fmt.Errorf("error in line %d. 'model' is required", row)
				}
				req.Machine.GetAttachedDevice().Model = value
			case "revision":
				req.Machine.GetAttachedDevice().Revision = value
			case "chipid":
				req.Machine.GetAttachedDevice().ChipId = value
			case "imei1":
				req.Machine.GetAttachedDevice().Imei1 = value
			case "imei2":
				req.Machine.GetAttachedDevice().Imei2 = value
			case "batterystatus":
				if value != "" && !ufsUtil.IsBatteryStatus(value) {
					return nil, fmt.Errorf("error in line %d. Invalid 'batterystatus' value %s", row, value)
				}
				req.Machine.GetAttachedDevice().BatteryStatus = ufsUtil.ToBatteryStatus(value)
			case "storageman":
				req.Machine.GetAttachedDevice().Storage.Manufacturer = value
			case "storagecap":
				capacityBytes, err := utils.ConvertToBytes(value)
				if err != nil {
					return nil, fmt.Errorf("error in line %d. Invalid 'storagecap' value %s: %w", row, value, err)
				}
				req.Machine.GetAttachedDevice().Storage.Capacity = capacityBytes
			case "simtypes":
				typesStr := strings.Fields(value)
				types := make([]ufspb.AttachedDevice_SIM_SIMType, 0, len(typesStr))
				for _, t := range typesStr {
					types = append(types, ufsUtil.ToAttachedDeviceSimType(t))
				}
				req.Machine.GetAttachedDevice().Sim.Types = types
			case "simeid":
				req.Machine.GetAttachedDevice().Sim.Eid = value
			case "tags":
				tags := strings.Fields(value)
				if !ufsUtil.ValidateTags(tags) {
					return nil, fmt.Errorf("error in line %d. Could not parse 'tags' value %s: %s", row, value, ufsAPI.InvalidTags)
				}
				req.Machine.Tags = tags
			default:
				return nil, fmt.Errorf("error in line %d. Unknown field: %s", row, name)
			}
		}
		reqs = append(reqs, req)
	}
	return reqs, nil
}
