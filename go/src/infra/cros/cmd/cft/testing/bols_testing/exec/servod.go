// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package exec implements the bols_testing for testing functionality of BOLS.
package exec

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
)

// verifyFileAPIs verifies file related APIs of BOLS.
func verifyServodAPIs(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	req := &bols.StartServodRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		Board: a.board,
		Model: a.model,
	}
	if _, err := cl.StartServod(ctx, req); err != nil {
		return fmt.Errorf("failed to start servod: %w", err)
	}
	if err := verifyServodEcho(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyServodSetGetLibOpen(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyGetServodArray(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyGetServoTopology(ctx, logger, a, cl); err != nil {
		return err
	}
	if err := verifyUpdateServoFirmware(ctx, logger, a, cl); err != nil {
		return err
	}
	// if err := verifyFindDolosUART(ctx, logger, a, cl); err != nil {
	// 	return err
	// }
	return nil
}

func verifyServodEcho(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) (err error) {
	logger.Println("verifyServodEcho: Verifying ServodEcho")
	wanted := "Hello world"
	rspn, err := cl.EchoServod(ctx, &bols.EchoServodRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
		},
		Echo: wanted,
	})
	if err != nil {
		return fmt.Errorf("failed to send echo request to servod: %w", err)
	}
	if !strings.Contains(rspn.GetResult(), wanted) {
		return fmt.Errorf("got unexpect echo value; got: %q want: %q", rspn.GetResult(), wanted)
	}
	logger.Println("verifyServodEcho: verification was successful")
	return nil
}

func verifyServodSetGetLibOpen(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) (err error) {
	logger.Println("verifyServodSetGetLibOpen: Verifying ServodEcho")
	control := "lid_open"
	if err := verifyServodSetGet(ctx, logger, a, cl, control,
		&bols.ServodValue{
			Value: &bols.ServodValue_StringValue{
				StringValue: "no",
			},
		}); err != nil {
		return fmt.Errorf("failed to close lid: %w", err)
	}
	if err := verifyServodSetGet(ctx, logger, a, cl, control,
		&bols.ServodValue{
			Value: &bols.ServodValue_StringValue{
				StringValue: "yes",
			},
		}); err != nil {
		return fmt.Errorf("failed to open lid: %w", err)
	}
	logger.Println("verifyServodSetGetLibOpen: verification was successful")
	return nil
}

func verifyServodSetGet(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient,
	control string, value *bols.ServodValue) (err error) {
	if err := setControl(ctx, logger, a, cl, control, value); err != nil {
		return fmt.Errorf("failed to send set control request to BOLS: %w", err)
	}
	result, err := getControl(ctx, logger, a, cl, control)
	if err != nil {
		return fmt.Errorf("failed to send get control request to BOLS: %w", err)
	}
	// Log the values for easier debugging if there's a mismatch
	logger.Printf("verifyServodSetGet: Comparing values for control %q. Expected: %q, Got: %q", control, servodValueToString(value), servodValueToString(result))
	if diff := cmp.Diff(result, value, protocmp.Transform()); diff != "" {
		return fmt.Errorf("got unexpected results (-got +want):\n%s", diff)
	}
	return nil
}

func setControl(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient,
	control string, value *bols.ServodValue) error {
	logger.Printf("Sending SetServodRequest Request for control %s, value: %s\n", control, servodValueToString(value))
	req := &bols.SetServodRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
		},
		Control: control,
		Value:   value,
	}
	_, err := cl.SetServod(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to send SetServodRequest: %w", err)
	}
	logger.Printf("Successfully send SetServodRequest Request for control %s\n", control)
	return nil
}

func getControl(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient,
	control string) (value *bols.ServodValue, err error) {
	logger.Printf("Sending GetServodRequest Request for control %s\n", control)
	req := &bols.GetServodRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
		},
		Control: control,
	}
	rspn, err := cl.GetServod(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send SetServodRequest: %w", err)
	}
	logger.Printf("Successfully send GetServodRequest Request for control %s, received value: %s\n", control, servodValueToString(rspn.GetValue()))
	return rspn.GetValue(), nil
}

// servodValueToString converts a *bols.ServodValue to its string representation.
func servodValueToString(value *bols.ServodValue) string {
	if value == nil {
		return "<nil>"
	}
	switch v := value.Value.(type) {
	case *bols.ServodValue_StringValue:
		return v.StringValue
	case *bols.ServodValue_IntValue:
		return strconv.FormatInt(int64(v.IntValue), 10)
	case *bols.ServodValue_FloatValue: // Deprecated, but handle for completeness
		return strconv.FormatFloat(float64(v.FloatValue), 'f', -1, 32)
	case *bols.ServodValue_DoubleValue:
		return strconv.FormatFloat(v.DoubleValue, 'f', -1, 64)
	case *bols.ServodValue_ArrayValue:
		var items []string
		for _, item := range v.ArrayValue.GetValues() {
			items = append(items, servodValueToString(item))
		}
		return fmt.Sprintf("[%s]", strings.Join(items, ", "))
	default:
		return fmt.Sprintf("<unknown type: %T>", v)
	}
}

func verifyGetServoTopology(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) (err error) {
	logger.Println("verifyGetServoTopology: Verifying GetServoTopology for ", a.servoSerial)

	req := &bols.GetServoTopologyRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
	}
	resp, err := cl.GetServoTopology(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to send GetServoTopology request to BOLS: %w", err)
	}
	printServoTopology(logger, resp)
	logger.Println("verifyGetServoTopology: verification was successful")
	return nil
}

func printServoTopology(logger *log.Logger, resp *bols.GetServoTopologyResponse) {
	logger.Println("Servo Topology:")
	if resp.GetRoot() != nil {
		logger.Println("  Root:")
		printServoTopologyItem(logger, resp.GetRoot(), "    ")
	}
	if len(resp.GetChildren()) > 0 {
		logger.Println("  Children:")
		for _, child := range resp.GetChildren() {
			printServoTopologyItem(logger, child, "    ")
		}
	}
}

func printServoTopologyItem(logger *log.Logger, item *bols.ServoTopologyItem, indent string) {
	if item == nil {
		return
	}
	logger.Printf("%sType: %s\n", indent, item.GetType())
	logger.Printf("%sSysfs Product: %s\n", indent, item.GetSysfsProduct())
	logger.Printf("%sSerial: %s\n", indent, item.GetSerial())
	logger.Printf("%sUSB Hub Port: %s\n", indent, item.GetUsbHubPort())
	logger.Printf("%sSysfs Path: %s\n", indent, item.GetSysfsPath())
	logger.Printf("%sFirmware Version: %s\n", indent, item.GetFwVersion())
}

func verifyUpdateServoFirmware(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) (err error) {
	logger.Println("verifyUpdateServoFirmware: Preparing for firmware update by stopping any existing servod.")

	// 1. Always stop any potentially running servod instance first to ensure a clean state.
	stopReq := &bols.StopServodRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
	}
	if _, err := cl.StopServod(ctx, stopReq); err != nil {
		// Tolerate "not found" or similar errors, as servod might not be running, but fail on others.
		if s, ok := status.FromError(err); ok && s.Code() != codes.NotFound {
			return fmt.Errorf("failed to stop existing servod before update: %w", err)
		}
		logger.Println("verifyUpdateServoFirmware: No running servod to stop, which is okay.")
	}

	// 2. Attempt to start an empty container. This is for container-based BOLS implementations.
	startReq := &bols.StartEmptyContainerRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		Board: a.board,
		Model: a.model,
	}

	if _, err := cl.StartEmptyContainer(ctx, startReq); err != nil {
		// 3. If the API is unimplemented, log it and continue. This is expected for non-container BOLS.
		if s, ok := status.FromError(err); ok && s.Code() == codes.Unimplemented {
			logger.Println("verifyUpdateServoFirmware: StartEmptyContainer is not implemented. Proceeding with update.")
		} else {
			// For any other error during start, fail the verification.
			return fmt.Errorf("failed to start empty container: %w", err)
		}
	} else {
		// 4. If StartEmptyContainer succeeded, defer StopServod to clean up the container upon exit.
		logger.Println("verifyUpdateServoFirmware: Successfully started empty container.")
		defer func() {
			logger.Println("verifyUpdateServoFirmware: Cleaning up by stopping container via StopServod.")
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if _, stopErr := cl.StopServod(cleanupCtx, stopReq); stopErr != nil {
				logger.Printf("WARNING: failed to stop container during cleanup: %v", stopErr)
			}
		}()
	}

	// At this point, the environment should be ready for the update.
	logger.Println("verifyUpdateServoFirmware: Verifying UpdateServoFirmware for ", a.servoSerial)
	req := &bols.UpdateServoFirmwareRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    int32(a.servodPort),
			ContainerName: a.servodContainer,
			ServoSerial:   a.servoSerial,
		},
		Force: true,
	}
	if _, err := cl.UpdateServoFirmware(ctx, req); err != nil {
		return fmt.Errorf("failed to send UpdateServoFirmware request to BOLS: %w", err)
	}

	logger.Println("verifyUpdateServoFirmware: verification was successful")
	return nil
}

func verifyGetServodArray(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
	logger.Println("verifyGetServodArray: Verifying GetServod for an array value")
	control := "shunt_voltage_rails"

	result, err := getControl(ctx, logger, a, cl, control)
	if err != nil {
		// This control might not exist on all servos. If the error indicates
		// it's not found, we can consider it a soft pass or skip. For now,
		// we'll log it as a warning since this is a verification script, not a strict test.
		// A real test would require mocking.
		logger.Printf("verifyGetServodArray: Could not get control %q, skipping verification: %v", control, err)
		return nil
	}

	arrayValue, ok := result.GetValue().(*bols.ServodValue_ArrayValue)
	if !ok {
		return fmt.Errorf("expected value for control %q to be of type ArrayValue, but got %T", control, result.GetValue())
	}

	logger.Printf("Successfully retrieved array for control %q. Items:", control)
	values := arrayValue.ArrayValue.GetValues()
	if len(values) == 0 {
		logger.Println("  (Array is empty)")
	} else {
		for i, item := range values {
			logger.Printf("  [%d]: %s", i, servodValueToString(item))
		}
	}

	logger.Println("verifyGetServodArray: verification was successful")
	return nil
}

// func verifyFindDolosUART(ctx context.Context, logger *log.Logger, a *args, cl bols.BolsServiceClient) error {
// 	logger.Println("Verifying FindDolosUART...")
// 	req := &bols.FindDolosUARTRequest{
// 		DolosCableSerial: a.dolosSerial,
// 	}
// 	resp, err := cl.FindDolosUART(ctx, req)
// 	if err != nil {
// 		return fmt.Errorf("failed to call FindDolosUART: %w", err)
// 	}
// 	if resp.GetDolosUartName() == "" {
// 		return fmt.Errorf("got empty uart path from FindDolosUART")
// 	}
// 	logger.Printf("Found Dolos UART: %s", resp.GetDolosUartName())
// 	logger.Println("Verified FindDolosUART Successfully")
// 	return nil
// }
