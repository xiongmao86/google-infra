// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package converter implements the data conversion logic.
package converter

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"

	"go.chromium.org/infra/cmdsupport/cmdlib"
	"go.chromium.org/infra/cros/lib/duttopology"
	"go.chromium.org/infra/cros/lib/duttopology/duts"
	"go.chromium.org/infra/cros/lib/labservice"
)

// convert struct holds the parameters for the data conversion.
type convert struct {
	subcommands.CommandRunBase
	unitNames      []string
	lSNexusMap     lsnexusFlag
	labserviceAddr string
	resultDir      string
	mhConfigName   string

	// Supported modes.
	tfMode bool
	mhMode bool

	// for internal usage
	allDuts []*labapi.Dut
}

// ConvertCmd definition for the subcommands package.
var ConvertCmd = &subcommands.Command{
	UsageLine: "convert -unit <unit1,unit2,...> -lsnexus <dut-name|lsnexus_address> -labservice <labservice_address> [-tf] [-mh] [-logdir <log_directory>]",
	ShortDesc: "Executes the data conversion with specified parameters.",
	LongDesc:  "Executes the data conversion with specified parameters. This command converts data from one format to another, using the specified units, lsnexuses, labservice, and optional Tradefed/Mobile Harness modes. It also allows specifying a log directory.",
	CommandRun: func() subcommands.CommandRun {
		c := &convert{}
		c.Flags.Var(flag.StringSlice(&c.unitNames), "unit", "Unit name to convert.")
		c.Flags.Var(&c.lSNexusMap, "lsnexus", "Lsnexus service address, in format <dut-name|address>. Can be specified multiple times.")
		c.Flags.StringVar(&c.labserviceAddr, "labservice", "", "Labservice address")
		c.Flags.BoolVar(&c.tfMode, "tf", false, "Enable Tradefed mode")
		c.Flags.BoolVar(&c.mhMode, "mh", false, "Enable Mobile Harness mode")
		c.Flags.StringVar(&c.mhConfigName, "config_name", "test_config.yml", "File name of the config filename for Mobly. The logdir will be used as location for config file.")
		c.Flags.StringVar(&c.resultDir, "logdir", "logs", "Directory for storing logs, results, and the generated Mobly config file.")
		return c
	},
}

// Run is the entry point for the convert command.
func (c *convert) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *convert) innerRun(a subcommands.Application, _ []string, env subcommands.Env) error {
	if err := c.validateInputs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	if err := c.Convert(ctx); err != nil {
		return err
	}
	return nil
}

func (c *convert) Convert(ctx context.Context) error {
	logFile, err := createLogFile(c.resultDir)
	if err != nil {
		return err
	}
	defer logFile.Close()
	if err := c.collectDuts(ctx); err != nil {
		return err
	}

	if c.tfMode {
		params, err := c.generateTFConfig()
		if err != nil {
			return err
		}
		for _, p := range params {
			fmt.Println(p)
		}
	}
	if c.mhMode {
		logger := newLogger(logFile)
		configPath, err := c.generateMHConfig(logger)
		if err != nil {
			return err
		}
		fmt.Println("-c " + configPath)
	}
	return nil
}

func (c *convert) generateTFConfig() ([]string, error) {
	serials, err := duts.ExtractSerials(c.allDuts)
	if err != nil {
		return nil, fmt.Errorf("failed to extract serials from duts: %w", err)
	}
	var lsnIps []*labapi.IpEndpoint
	for dutName, lsNexusAddr := range c.lSNexusMap {
		ip, err := toIpEndpoint(lsNexusAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse lsnexus address %q for dut %q: %w", lsNexusAddr, dutName, err)
		}
		lsnIps = append(lsnIps, ip)
	}
	var servos []*labapi.Servo
	for _, dut := range c.allDuts {
		servo := dut.GetChromeos().GetServo()
		if servo != nil {
			servos = append(servos, servo)
		}
	}
	tfc := duttopology.NewTradefedConfig(serials, lsnIps, servos)
	return tfc.CombinedParams, nil
}

func (c *convert) generateMHConfig(logger *log.Logger) (string, error) {
	serials, err := duts.ExtractSerials(c.allDuts)
	if err != nil {
		return "", fmt.Errorf("failed to extract serials from duts: %w", err)
	}
	var metadata []*api.Arg
	testParams := make(map[string]string)
	for dutName, lsNexusAddr := range c.lSNexusMap {
		testParams[fmt.Sprintf("lsnexus_%s", dutName)] = lsNexusAddr
	}
	for _, dut := range c.allDuts {
		servo := dut.GetChromeos().GetServo()
		if servo != nil && servo.GetPresent() {
			dutName := dut.GetId().GetValue()
			servodAddr := fmt.Sprintf("%s:%d", servo.GetServodAddress().GetAddress(), servo.GetServodAddress().GetPort())
			testParams[fmt.Sprintf("servod_%s", dutName)] = servodAddr
		}
	}
	moblyConfigPath := filepath.Join(c.resultDir, c.mhConfigName)
	mhc := duttopology.NewMoblyConfig(logger, serials, metadata, c.allDuts, testParams)
	if err := mhc.Write(logger, moblyConfigPath); err != nil {
		return "", fmt.Errorf("generating Mobly config: %w", err)
	}
	return moblyConfigPath, nil
}

func (c *convert) collectDuts(ctx context.Context) error {
	if len(c.allDuts) > 0 {
		return nil
	}
	for _, unit := range c.unitNames {
		topology, err := labservice.DutTopology(ctx, unit, c.labserviceAddr)
		if err != nil {
			return errors.Fmt("run: failed to get topology for unit %s: %w", unit, err)
		}
		c.allDuts = append(c.allDuts, topology.GetDuts()...)
	}
	return nil
}

func (c *convert) validateInputs() error {
	if len(c.unitNames) == 0 {
		return fmt.Errorf("-unit is required")
	}
	if c.labserviceAddr == "" {
		return fmt.Errorf("-labservice is required")
	}
	if !c.mhMode && !c.tfMode {
		return fmt.Errorf("at least one mode must be provided")
	}
	return nil
}
