// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package exec

import (
	"context"
	"fmt"
	"log"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
)

// verifyFirmwareAPIs verifies firmware related APIs of BOLS.
func verifyFirmwareAPIs(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	if err := verifyRunGSCTool(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyRunUARTStressTester(ctx, logger, a, cl); err != nil {
		return err
	}
	logger.Println("verifyFirmwareAPIs: All firmware related verifications were successful.")
	return nil
}

// verifyRunGSCTool verifies the RunGSCTool RPC by executing `gsctool --help`.
func verifyRunGSCTool(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyRunGSCTool: Verifying RunGSCTool API")

	req := &bols.RunGSCToolRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
		},
		Params: []string{"--help"},
	}

	resp, err := cl.RunGSCTool(ctx, req)
	if err != nil {
		return fmt.Errorf("RunGSCTool RPC failed: %w", err)
	}

	stdout := string(resp.GetOutput().GetStdout())
	stderr := string(resp.GetOutput().GetStderr())

	// gsctool --help should have a non-empty stdout and an empty stderr.
	if stdout == "" {
		return fmt.Errorf("RunGSCTool with --help returned empty stdout. Stderr: %q", stderr)
	}

	// Check for a common string in the help message to confirm it's the right output.
	expectedSubstring := "Usage:"
	if !strings.Contains(stdout, expectedSubstring) {
		return fmt.Errorf("RunGSCTool --help stdout did not contain expected string %q. Got: %q", expectedSubstring, stdout)
	}

	logger.Println("verifyRunGSCTool: verification was successful")
	return nil
}

// verifyRunUARTStressTester verifies the RunUARTStressTester RPC by executing `uart_stress_tester.py --help`.
func verifyRunUARTStressTester(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyRunUARTStressTester: Verifying RunUARTStressTester API")

	req := &bols.RunUARTStressTesterRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
		},
		Params: []string{"--help"},
	}

	resp, err := cl.RunUARTStressTester(ctx, req)
	if err != nil {
		return fmt.Errorf("RunUARTStressTester RPC failed: %w", err)
	}

	stdout := string(resp.GetOutput().GetStdout())
	stderr := string(resp.GetOutput().GetStderr())

	// uart_stress_tester.py --help should have a non-empty stdout.
	if stdout == "" {
		return fmt.Errorf("RunUARTStressTester with --help returned empty stdout. Stderr: %q", stderr)
	}

	// Check for the usage string in the help message to confirm it's the right output.
	expectedSubstring := "usage: uart_stress_tester.py"
	if !strings.Contains(stdout, expectedSubstring) {
		return fmt.Errorf("RunUARTStressTester --help stdout did not contain expected string %q. Got: %q", expectedSubstring, stdout)
	}

	logger.Println("verifyRunUARTStressTester: verification was successful")
	return nil
}
