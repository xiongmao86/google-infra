// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package converter implements the data conversion logic.
package converter

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/flag"

	"go.chromium.org/infra/cmdsupport/cmdlib"
)

// convert struct holds the parameters for the data conversion.
type convert struct {
	subcommands.CommandRunBase
	unitNames      []string
	lSNexusesAddrs []string
	labserviceAddr string
	logDir         string

	// tfMode specifies whether to generate parameters for Tradefed.
	tfMode bool
	// mhMode specifies whether to generate parameters for Mobile Harness.
	mhMode bool
}

// ConvertCmd definition for the subcommands package.
var ConvertCmd = &subcommands.Command{
	UsageLine: "convert -unit <unit1,unit2,...> -lsnexus <lsnexus1,lsnexus2,...> -labservice <labservice_address> [-tf] [-mh] [-logdir <log_directory>]",
	ShortDesc: "Executes the data conversion with specified parameters.",
	LongDesc:  "Executes the data conversion with specified parameters. This command converts data from one format to another, using the specified units, lsnexuses, labservice, and optional Tradefed/Mobile Harness modes. It also allows specifying a log directory.",
	CommandRun: func() subcommands.CommandRun {
		c := &convert{}
		c.Flags.Var(flag.StringSlice(&c.unitNames), "unit", "Unit name to convert.")
		c.Flags.Var(flag.StringSlice(&c.lSNexusesAddrs), "lsnexus", "Lsnexus service address, please provide with the same sequence as unit.")
		c.Flags.StringVar(&c.labserviceAddr, "labservice", "", "Labservice address")
		c.Flags.BoolVar(&c.tfMode, "tf", false, "Enable Tradefed mode")
		c.Flags.BoolVar(&c.mhMode, "mh", false, "Enable Mobile Harness mode")
		c.Flags.StringVar(&c.logDir, "logdir", "logs", "Log directory")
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

func (c *convert) innerRun(_ subcommands.Application, _ []string, _ subcommands.Env) error {
	if len(c.unitNames) == 0 {
		return fmt.Errorf("-unit is required")
	}
	if c.labserviceAddr == "" {
		return fmt.Errorf("-labservice is required")
	}

	fmt.Println("Starting data conversion...")
	fmt.Printf("Units: %v\n", c.unitNames)
	fmt.Printf("LSNexuses: %v\n", c.lSNexusesAddrs)
	fmt.Printf("Labservice: %s\n", c.labserviceAddr)
	fmt.Printf("tfMode: %t\n", c.tfMode)
	fmt.Printf("mhMode: %t\n", c.mhMode)
	fmt.Printf("Log directory: %s\n", c.logDir)
	fmt.Println("Data conversion completed.")
	return nil
}
