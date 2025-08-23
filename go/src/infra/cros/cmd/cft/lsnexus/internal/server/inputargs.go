// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"flag"
	"fmt"
	"os"
)

type inputArgs struct {
	port   int
	logDir string

	// Only used when user need self-initialization and tear-donw.
	// This is not provided as part of usage in CFT.
	labserviceAddr string
	dutName        string
}

func parseInputArgs(name, defaultLogDir string) *inputArgs {
	a := &inputArgs{}
	flagSet := flag.NewFlagSet(name, flag.ContinueOnError)
	flagSet.IntVar(&a.port, "port", 0, "Specify the port for the server. Default value: 0")
	flagSet.StringVar(&a.logDir, "logs", defaultLogDir, "Directory used for logs. Default value: "+defaultLogDir)
	// The tool is expecting to be extended, so we skip the second parameter which is the tool name.
	// Example usage:
	// lsnexus server --port=12345 --logs=/tmp/logs
	flagSet.StringVar(&a.labserviceAddr, "labservice", "", "Address of the labservice")
	flagSet.StringVar(&a.dutName, "dut", "", "Name of the DUT")

	flagSet.Parse(os.Args[2:])
	return a
}

func (a *inputArgs) validate() error {
	if a.labserviceAddr != "" || a.dutName != "" {
		// potential request for self-prepartion which requires received both params.
		if a.labserviceAddr == "" || a.dutName == "" {
			return fmt.Errorf("both -labservice and -dut must be provided if one is provided")
		}
	}
	return nil
}

// If a labservice address is provided, the service is not expected to be called with GEnericService API (Start/Stop) so everything will be managed as main thread.
func (a *inputArgs) useSelfInitializetion() bool {
	return a.labserviceAddr != "" && a.dutName != ""
}
