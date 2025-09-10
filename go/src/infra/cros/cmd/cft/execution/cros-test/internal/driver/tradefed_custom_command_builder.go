// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package driver implements drivers to execute tests.
package driver

import (
	"fmt"
	"log"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/lib/duttopology"
)

const (
	commandMetadataFlag = "command"
)

func BuildCustomTestCommand(logger *log.Logger, testType string, tests []*api.TestCaseMetadata,
	serials []string, metadata *api.ExecutionMetadata, board string, args map[string][]string, model string,
	servo *labapi.Servo, lsnexus *labapi.IpEndpoint) []string {

	var cmd []string
	command, err := extractMetadataFlag(metadata, commandMetadataFlag)
	if err != nil {
		logger.Println("Missing/invalid command for custom Tradefed test: ", err)
		return cmd
	}
	cmd = append(cmd, command)

	// Appending all arguments to the command.
	values, ok := args["command-params"]
	if ok {
		for _, value := range values {
			cmd = append(cmd, strings.Split(value, ",")...)
		}
	}

	// This logic is shared with ATE.
	// Please add logic to NewTradefedConfig if it is critical as the logic is shared with ATE.
	var lsnexuses []*labapi.IpEndpoint
	if servo != nil && servo.GetState() != labapi.PeripheralState_BROKEN {
		lsnexuses = append(lsnexuses, lsnexus)
	}
	tf := duttopology.NewTradefedConfig(serials, lsnexuses)
	cmd = append(cmd, tf.CMDParams...)

	// Servo is provided temporarily as testing is planned to be moved to LsNexus.
	if servo != nil && servo.ServodAddress != nil && servo.ServodAddress.Address != "" && servo.ServodAddress.Port != 0 {
		cmd = append(cmd,
			"--invocation-data", fmt.Sprintf("servo.host=%s", servo.ServodAddress.Address),
			"--invocation-data", fmt.Sprintf("servo.port=%d", servo.ServodAddress.Port),
		)
	}
	return cmd
}
