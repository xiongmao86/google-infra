// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements main function to start CLI.
package main

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"go.chromium.org/infra/cros/cmd/cft/dt-converter/internal/converter"
)

func application() *cli.Application {
	return &cli.Application{
		Name: "dt-converter",
		Context: func(ctx context.Context) context.Context {
			return ctx
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			converter.ConvertCmd,
		},
	}
}

func main() {
	log.SetOutput(io.Discard)
	// log.SetFlags(log.LstdFlags | log.Lshortfile)

	exit := subcommands.Run(application(), nil)
	os.Exit(exit)
}
