// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servod

import (
	"context"
	"fmt"
	"strings"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	"go.chromium.org/infra/cros/recovery/docker"
	"go.chromium.org/infra/cros/satlab/common/satlabcommands"
	"go.chromium.org/infra/cros/satlab/common/services/ufs"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsApi "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// StartServodCmd is the command that will start a servod container
var StartServodCmd = &subcommands.Command{
	UsageLine: "start -host <hostname> [options ...] / start -board <board> -model <model> -serial <serial> [options ...]",
	ShortDesc: "starts servod container",
	LongDesc:  "Starts servod container",
	CommandRun: func() subcommands.CommandRun {
		c := &startServodRun{}

		c.Flags.StringVar(&c.host, "host", "", "Hostname of DUT")
		c.Flags.StringVar(&c.board, "board", "", "Board of DUT")
		c.Flags.StringVar(&c.model, "model", "", "Model of DUT")
		c.Flags.StringVar(&c.servoSerial, "servo-serial", "", "Servo Serial of DUT")
		c.Flags.StringVar(&c.servodContainerName, "servod-container-name", "", "Container name to run servod in; likely <host>-docker_servod")
		c.Flags.StringVar(&c.subrailConfig, "subrail-config", "", "power subrail config file")
		c.Flags.BoolVar(&c.noServodProcess, "no-servod", false, "Start container without the servod process running")
		c.Flags.StringVar(&c.servoSetup, "servo-setup", "", "Servo setup of DUT; Should not have 'SERVO_SETUP' prefix (ex. use 'dual_v4' rather than 'SERVO_SETUP_DUAL_V4'")
		c.Flags.BoolVar(&c.useRecMode, "rec-mode", false, "Start servod with REC_MODE=1 which allowed to sart servod without CCD/OCD.")
		c.Flags.StringVar(&c.dockerTag, "docker-tag", "", "Specify custom servod tag when start container. Default read from SERVOD_CONTAINER_LABEL env or use 'release'.")

		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		return c
	},
}

// startServodRun struct contains the arguments for the servod command
type startServodRun struct {
	subcommands.CommandRunBase

	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	host string

	board               string
	model               string
	servoSerial         string
	servodContainerName string
	subrailConfig       string
	noServodProcess     bool
	servoSetup          string
	useRecMode          bool
	dockerTag           string

	ufsServoSetup ufspb.ServoSetupType
}

// Run is what is called when a user inputs the startServodRun command
func (c *startServodRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		if _, err := fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err); err != nil {
			fmt.Printf("can't print error, got an error %s", err.Error())
			return 1
		}
		return 1
	}
	return 0
}

// innerRun handles all orchestration needed to pass appropriate clients, contexts, and commands into the application
// this pattern is done to facilitate easy testing of the `runOrchestratedCommand` function
func (c *startServodRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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
		cmdlib.PrintError(a, fmt.Errorf("setup failed, got an error %s", err.Error()))
		return err
	}

	d, err := docker.NewClient(ctx)
	if err != nil {
		cmdlib.PrintError(a, errors.Fmt("Error creating docker client: %s", err))
		return err
	}

	return c.runOrchestratedCommand(ctx, d)
}

func createClient(ctx context.Context, ufsService string, authFlags *authcli.Flags) (ufs.UFSClient, error) {
	return ufs.NewUFSClient(ctx, ufsService, authFlags)
}

// setup if a user provides the hostname, we will try to fetch the required information from UFS.
// 1. if a user provides the `servoSetup` without the hostname, we will try to convert it.
// 2. Prepend the hostname if needed.
func (c *startServodRun) setup(ctx context.Context, dhbSatlabID string, clientFactory func(context.Context, string, *authcli.Flags) (ufs.UFSClient, error)) error {
	if c.host != "" {
		c.host = site.GetFullyQualifiedHostname(c.commonFlags.SatlabID, dhbSatlabID, site.Satlab, c.host)

		ef := c.envFlags
		client, err := clientFactory(ctx, ef.GetUFSService(), &c.authFlags)
		if err != nil {
			return err
		}

		if err := c.setUpServoFromUFS(ctx, client); err != nil {
			return err
		}
	} else {
		var err error
		if c.ufsServoSetup, err = getServoSetupEnum(c.servoSetup); err != nil {
			return err
		}

		if c.servodContainerName == "" {
			c.servodContainerName = fmt.Sprintf("%s_%s_%s-docker_servod", c.board, c.model, c.servoSerial)
		}

	}

	return nil
}

func (c *startServodRun) setUpServoFromUFS(ctx context.Context, client ufs.UFSClient) error {
	ufsMetadata, err := fetchMetadataFromUFS(ctx, client, c.host)

	if c.commonFlags.Verbose {
		fmt.Printf("Fetched metadata from UFS, recieved %+v", ufsMetadata)
	}

	if err != nil {
		return errors.Fmt("Failed to fetch metadata from UFS. If all of -board, -model, -servo-serial, -servo-hostname are provided UFS fetch will be skipped: %v", err)
	}

	// If partial data is provided (ex. subset of needed args) then we fetch all from UFS but only override variables not given
	c.board = ufsMetadata.board
	c.model = ufsMetadata.model
	c.servoSerial = ufsMetadata.servoSerial
	if c.servodContainerName == "" {
		c.servodContainerName = ufsMetadata.servodContainerName
	}
	c.subrailConfig = ufsMetadata.subrailConfig
	// checking against the command itself rather than options because we always have a value in opts
	// and we only want to replace with UFS if the user passes nothing
	if c.servoSetup == "" {
		c.ufsServoSetup = ufsMetadata.servoSetup
	}

	return nil
}

// runOrchestratedCommand contains the actual logic behind this command. It does two things
func (c *startServodRun) runOrchestratedCommand(ctx context.Context, d DockerClient) error {
	opts := ServodContainerOptions{
		containerName: c.servodContainerName,
		board:         c.board,
		model:         c.model,
		servoSerial:   c.servoSerial,
		withServod:    !c.noServodProcess, // notice negation here
		servoSetup:    c.ufsServoSetup,
		useRecMode:    c.useRecMode,
		dockerTag:     c.dockerTag,
	}

	if err := opts.Validate(); err != nil {
		return err
	}

	dockerArgs := buildServodContainerArgs(opts)
	if c.commonFlags.Verbose {
		fmt.Printf("Attempting to launch container with command:\n\t%s\n", docker.StartCommandString(opts.containerName, dockerArgs))
	}
	if _, err := startServodContainer(ctx, d, opts.containerName, dockerArgs); err != nil {
		return errors.Fmt("Error launching docker container: %s", err)
	}

	return nil
}

// fetchMetadataFromUFS pulls information about the asset and DUT of a given host
func fetchMetadataFromUFS(ctx context.Context, ufsClient ufs.UFSClient, host string) (ufsMetadata, error) {
	dut, err := ufsClient.GetMachineLSE(ctx, &ufsApi.GetMachineLSERequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, host),
	})
	if err != nil {
		return ufsMetadata{}, errors.Fmt("Error fetching DUT %s from UFS: %s", host, err)
	}

	servo := dut.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo()
	subrailConfig := dut.GetChromeosMachineLse().GetDeviceLse().GetDut().GetSubrailConfig()
	servoSerial := servo.GetServoSerial()
	servodContainerName := servo.GetDockerContainerName()
	servoSetup := servo.GetServoSetup()

	if len(dut.GetMachines()) == 0 {
		return ufsMetadata{}, errors.Fmt("Fetched DUT %s has no machineId", host)
	}
	machineId := dut.GetMachines()[0]

	machine, err := ufsClient.GetMachine(ctx, &ufsApi.GetMachineRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineCollection, machineId),
	})
	if err != nil {
		return ufsMetadata{}, errors.Fmt("Error fetching machine %s from UFS: %s", host, err)
	}

	model := machine.GetChromeosMachine().GetModel()
	board := machine.GetChromeosMachine().GetBuildTarget()

	return ufsMetadata{board: board, model: model, servoSerial: servoSerial, servodContainerName: servodContainerName, subrailConfig: subrailConfig, servoSetup: servoSetup}, nil
}

// ufsMetadata is bag of data for fields we want to extract from UFS
type ufsMetadata struct {
	board               string
	model               string
	servoSerial         string
	servodContainerName string
	subrailConfig       string
	servoSetup          ufspb.ServoSetupType
}

// validate validates input arguments
// We primarily care that a) host is not empty and b) host is in the right format (satlab-<dhb_id>-<host>)
func (c *startServodRun) validate(positionalArgs []string) error {
	// ensures we did not recieve positional args
	if len(positionalArgs) > 0 {
		return errors.New("Got unexpected positional args, for usage see: satlab servo help start")
	}

	// Ensures the host or required field is provided.
	if c.host == "" && (c.board == "" || c.servoSerial == "" || c.servodContainerName == "") {
		return errors.New("-host <hostname> is required")
	}

	return nil
}

// getServoSetupEnum takes a human readable string and returns the ServoSetupType enum.
// It does so by taking the input string, converting to capitals, and prefixing with SERVO_SETUP_.
// So "dual_v4" -> SERVO_SETUP_DUAL_V4, or "SERVO_SETUP_REGULAR" -> "SERVO_SETUP_SERVO_SETUP_REGULAR".
func getServoSetupEnum(servoSetupString string) (ufspb.ServoSetupType, error) {
	if servoSetupString == "" {
		return ufspb.ServoSetupType_SERVO_SETUP_REGULAR, nil
	}

	formattedEnum := fmt.Sprintf("SERVO_SETUP_%s", strings.ToUpper(servoSetupString))

	enumVal, ok := ufspb.ServoSetupType_value[formattedEnum]
	if !ok {
		return ufspb.ServoSetupType_SERVO_SETUP_INVALID, errors.Fmt("Invalid servo setup value: %s. It should be any value in ServoSetup enum servo.pb without the SERVO_SETUP_ prefix", servoSetupString)
	}

	return ufspb.ServoSetupType(enumVal), nil
}
