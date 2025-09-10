// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cli represents the CLI command grouping
package cli

import (
	"flag"
	"log"
	"strings"

	"go.chromium.org/infra/cros/cmd/container_uprev/executions"
)

// BuildCommand runs as build. This is in place to support backward-compatibility with
// recipes invocation.
type BuildCommand struct {
	flagSet *flag.FlagSet
	args    *buildCliArgs
}

type buildCliArgs struct {
	targetConfig string
}

func NewBuildCommand() *BuildCommand {
	cc := &BuildCommand{
		flagSet: flag.NewFlagSet("build", flag.ContinueOnError),
	}

	return cc
}

func (cc *BuildCommand) Is(group string) bool {
	// Always true since this is the last option.
	return true
}

func (cc *BuildCommand) Name() string {
	return "build"
}

func (cc *BuildCommand) Init(args []string) error {
	a := buildCliArgs{}
	cc.args = &a
	cc.flagSet.StringVar(&a.targetConfig, "target", "", "define config name to reduce build to particular config")
	err := cc.flagSet.Parse(args)
	if err != nil {
		return err
	}

	return nil
}

// Run runs the commands to publish test results
func (cc *BuildCommand) Run() error {
	log.Printf("Running build Mode:")
	targets := []string{}
	if cc.args.targetConfig == "all" {
		log.Printf("Building all configs.")
	} else if cc.args.targetConfig != "" {
		targets = strings.Split(cc.args.targetConfig, ",")
		log.Printf("Building provided configs: %s", targets)
	}
	// execute hw tests.
	executions.LuciBuildExecution(targets)

	return nil
}
