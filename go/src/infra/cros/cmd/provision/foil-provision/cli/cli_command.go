// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Represents the server command grouping
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/infra/cros/cmd/provision/common-utils/metadata"
	"go.chromium.org/infra/cros/cmd/provision/common-utils/server"
	"go.chromium.org/infra/cros/cmd/provision/foil-provision/constants"
	"go.chromium.org/infra/cros/cmd/provision/foil-provision/executor"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

// CLICommand executed the provisioning as a Server
type CLICommand struct {
	logFileName string
	log         *log.Logger
	startupFile string
	installFile string
	flagSet     *flag.FlagSet
}

func NewCLICommand() *CLICommand {
	cc := &CLICommand{
		flagSet: flag.NewFlagSet("server", flag.ContinueOnError),
	}

	cc.flagSet.StringVar(&cc.logFileName, "log-path", constants.DefaultLogDirectory, fmt.Sprintf("Path to record execution logs. Default value is %s", constants.DefaultLogDirectory))
	cc.flagSet.StringVar(&cc.startupFile, "startup", "", "Specify the StartUp ProvisionStartupRequest jsonproto input file.")
	cc.flagSet.StringVar(&cc.installFile, "install", "", "Specify the Install InstallRequest jsonproto input file.")
	return cc
}

func (cc *CLICommand) Is(group string) bool {
	return strings.HasPrefix(group, "cli")
}

func (cc *CLICommand) Name() string {
	return "cli"
}

func (cc *CLICommand) Init(args []string) error {
	err := cc.flagSet.Parse(args)
	if err != nil {
		return err
	}

	cc.log, err = SetUpLog(cc.logFileName)
	if err != nil {
		return fmt.Errorf("unable to set up logs: %w", err)
	}

	if err = cc.validateCLIInputs(); err != nil {
		return err
	}

	return nil
}

// validateCLIInputs ensures the CLI input values are valid
func (cc *CLICommand) validateCLIInputs() error {
	if cc.startupFile == "" {
		return errors.New("startup file not specified, use -startup")
	}

	if cc.installFile == "" {
		return errors.New("install file not specified, use -install")
	}
	return nil
}

func (cc *CLICommand) Run() error {
	cc.log.Printf("running CLI mode:")
	foilProvisionExecutor, err := executor.NewFoilProvisionExecutor(cc.log)
	if err != nil {
		return fmt.Errorf("failed to create FoilProvisionExecutor: %w", err)
	}
	metadata := metadata.ServerMetadata{
		Log: cc.log,
	}
	ps, closer, err := server.NewProvisionServer(&metadata, foilProvisionExecutor)
	defer closer()
	if err != nil {
		return fmt.Errorf("failed to create provision: %w", err)
	}

	startupProto, err := commonutils.ParseProvisionStartupRequest(cc.startupFile)
	if err != nil {
		return fmt.Errorf("unable to parse ProvisionStartupRequest proto: %w", err)
	}
	installProto, err := commonutils.ParseInstallRequest(cc.installFile)
	if err != nil {
		return fmt.Errorf("unable to parse InstallRequest proto: %w", err)
	}

	ctx := context.Background()
	startupRes, err := ps.StartUp(ctx, startupProto)
	if err != nil {
		return fmt.Errorf("failed to call StartUp: %w", err)
	}
	cc.log.Printf("StartUp complete - %s", startupRes.String())

	op, err := ps.Install(ctx, installProto)
	if err != nil {
		return fmt.Errorf("failed to call Install: %w", err)
	}

	// The actual impl blocks, so the op will be done when Install returns.
	cc.log.Printf("Install complete - %s", op.String())
	if !op.Done {
		return fmt.Errorf("operation not done: %s", op.String())
	}
	if op.GetError() != nil {
		return fmt.Errorf("installed failed: %s", op.GetError().String())
	}
	if op.GetResponse() == nil {
		return fmt.Errorf("no response returned: %s", op)
	}
	installResp := new(api.InstallResponse)
	if !op.GetResponse().MessageIs(installResp) {
		return fmt.Errorf("unexpected response: %s", op.GetResponse().String())
	}
	if err := op.GetResponse().UnmarshalTo(installResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}
	if installResp.Status != api.InstallResponse_STATUS_SUCCESS {
		return fmt.Errorf("install failed: %v", installResp.Status)
	}

	return nil
}
