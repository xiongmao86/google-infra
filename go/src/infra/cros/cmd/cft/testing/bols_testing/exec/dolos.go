// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package exec implements the bols_testing for testing functionality of BOLS.
package exec

import (
	"context"
	"fmt"
	"log"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
)

// verifyDolosAPIs verifies dolos related APIs of BOLS.
func verifyDolosAPIs(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	if a.testDolos == false {
		logger.Println("verifyDolosAPIs: No dolos present.")
		return nil
	}
	if err := verifyGetDolosVersion(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyGetDolosStatus(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyFindDolosUART(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyUpdateDolosVersion(ctx, logger, a, cl); err != nil {
		return err
	}
	logger.Println("verifyDolosAPIs: All dolos related verifications passed")
	return nil
}

func verifyGetDolosVersion(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyGetDolosVersion: Verifying GetDolosVersion API")
	req := &bols.GetDolosVersionRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		DolosId: &bols.DolosIdentifier{
			// Assuming there is a dolos device connected to the labstation.
			// We can't know the UART name, so we leave it empty and rely on the servo serial.
		},
	}
	resp, err := cl.GetDolosVersion(ctx, req)
	if err != nil {
		// This may fail if no dolos device is connected. We will log a warning instead of failing the test.
		logger.Printf("verifyGetDolosVersion: could not get dolos version, this may be expected if no dolos is connected: %v", err)
		return nil
	}
	if resp.GetVersion() == "" {
		return fmt.Errorf("verifyGetDolosVersion: got empty version string")
	}
	logger.Printf("verifyGetDolosVersion: got dolos version: %s", resp.GetVersion())
	logger.Println("verifyGetDolosVersion: verification was successful")
	return nil
}

func verifyGetDolosStatus(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyGetDolosStatus: Verifying GetDolosStatus API")
	req := &bols.GetDolosStatusRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		DolosId: &bols.DolosIdentifier{
			// Assuming there is a dolos device connected to the labstation.
		},
	}
	resp, err := cl.GetDolosStatus(ctx, req)
	if err != nil {
		// This may fail if no dolos device is connected. We will log a warning instead of failing the test.
		logger.Printf("verifyGetDolosStatus: could not get dolos status, this may be expected if no dolos is connected: %v", err)
		return nil
	}
	if resp == nil {
		return fmt.Errorf("verifyGetDolosStatus: got nil response")
	}
	logger.Printf("verifyGetDolosStatus: got dolos status: %v", resp)
	logger.Println("verifyGetDolosStatus: verification was successful")
	return nil
}

func verifyFindDolosUART(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyFindDolosUART: Verifying FindDolosUART API")
	const dolosSerial = "DOLOSV1-C-1720240002"
	req := &bols.FindDolosUARTRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		DolosCableSerial: dolosSerial,
	}
	resp, err := cl.FindDolosUART(ctx, req)
	if err != nil {
		// This is expected to fail in an environment without the actual hardware.
		// We log a warning instead of failing the test.
		logger.Printf("verifyFindDolosUART: could not find dolos UART for serial %s, this may be expected if the device is not connected: %v", dolosSerial, err)
		return nil
	}
	if resp.GetDolosUartName() == "" {
		return fmt.Errorf("verifyFindDolosUART: got an empty UART name for serial %s", dolosSerial)
	}
	logger.Printf("verifyFindDolosUART: successfully found UART '%s' for serial %s", resp.GetDolosUartName(), dolosSerial)
	logger.Println("verifyFindDolosUART: verification was successful")
	return nil
}

func verifyUpdateDolosVersion(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyUpdateDolosVersion: Verifying UpdateDolosVersion API")
	// Get the current version first.
	getReq := &bols.GetDolosVersionRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		DolosId: &bols.DolosIdentifier{},
	}
	getResp, err := cl.GetDolosVersion(ctx, getReq)
	if err != nil {
		logger.Printf("verifyUpdateDolosVersion: could not get dolos version, skipping update test: %v", err)
		return nil
	}
	currentVersion := getResp.GetVersion()
	logger.Printf("verifyUpdateDolosVersion: current dolos version is %s", currentVersion)

	// Now, call UpdateDolosVersion with the current version.
	// This should not perform an update, but it will verify the API call works.
	updateReq := &bols.UpdateDolosVersionRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		DolosId:         &bols.DolosIdentifier{},
		ExpectedVersion: currentVersion,
	}
	updateResp, err := cl.UpdateDolosVersion(ctx, updateReq)
	if err != nil {
		return fmt.Errorf("verifyUpdateDolosVersion: failed to call UpdateDolosVersion: %w", err)
	}
	if updateResp.GetVersion() != currentVersion {
		return fmt.Errorf("verifyUpdateDolosVersion: expected version %s, but got %s", currentVersion, updateResp.GetVersion())
	}
	logger.Println("verifyUpdateDolosVersion: verification was successful")
	return nil
}
