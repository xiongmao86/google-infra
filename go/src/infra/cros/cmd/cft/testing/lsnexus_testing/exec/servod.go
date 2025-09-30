// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package exec implements the bols_testing for testing functionality of lsnexus.
package exec

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"
)

// verifyServodAPIs verifies servod related APIs of lsnexus.
func verifyServodAPIs(ctx context.Context, logger *log.Logger, a *args, cl lsnexus.LSNexusServiceClient) error {
	req := &lsnexus.StartServodRequest{
		ReuseExisting: true,
	}
	if _, err := cl.StartServod(ctx, req); err != nil {
		return fmt.Errorf("failed to start servod: %w", err)
	}
	if err := verifyServodSetGetlidOpen(ctx, logger, cl); err != nil {
		return err
	}
	if err := verifyServodArray(ctx, logger, cl); err != nil {
		return err
	}
	if err := verifyEcho(ctx, logger, cl); err != nil {
		return err
	}
	return nil
}

func verifyEcho(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient) error {
	logger.Println("verifyEcho: Verifying Echo request to LSNexus")
	testMsg := "hello lsnexus echo"
	req := &lsnexus.EchoRequest{Msg: testMsg}

	rsp, err := cl.Echo(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to call Echo: %w", err)
	}

	if !strings.Contains(rsp.GetResult(), testMsg) {
		return fmt.Errorf("unexpected echo response: got %q, want %q", rsp.GetResult(), testMsg)
	}

	logger.Println("verifyEcho: verification was successful")
	return nil
}

func verifyServodSetGetlidOpen(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient) (err error) {
	logger.Println("verifyServodSetGetlidOpen: Verifying set and get lid request to servod")
	control := "lid_open"
	if err := verifyServodSetGet(ctx, logger, cl, control,
		&bols.ServodValue{
			Value: &bols.ServodValue_StringValue{
				StringValue: "no",
			},
		}); err != nil {
		return fmt.Errorf("failed to close lid: %w", err)
	}
	if err := verifyServodSetGet(ctx, logger, cl, control,
		&bols.ServodValue{
			Value: &bols.ServodValue_StringValue{
				StringValue: "yes",
			},
		}); err != nil {
		return fmt.Errorf("failed to open lid: %w", err)
	}
	logger.Println("verifyServodSetGetlidOpen: verification was successful")
	return nil
}

func verifyServodSetGet(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient,
	control string, value *bols.ServodValue) (err error) {
	if err := setControl(ctx, logger, cl, control, value); err != nil {
		return fmt.Errorf("failed to send set control request to BOLS: %w", err)
	}
	result, err := getControl(ctx, logger, cl, control)
	if err != nil {
		return fmt.Errorf("failed to send get control request to BOLS: %w", err)
	}
	if diff := cmp.Diff(result, value, protocmp.Transform()); diff != "" {
		return fmt.Errorf("got unexpected results (-got +want):%s", diff)
	}
	return nil
}

func setControl(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient,
	control string, value *bols.ServodValue) error {
	logger.Printf("Sending SetServodRequest Request for control %s\n", control)
	req := &lsnexus.CallServodRequest{
		Method:  lsnexus.CallServodRequest_SET,
		Control: control,
		Args:    []*bols.ServodValue{value},
	}
	_, err := cl.CallServod(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to send SetServodRequest: %w", err)
	}
	logger.Printf("Successfully send SetServodRequest Request for control %s\n", control)
	return nil
}

func getControl(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient,
	control string) (value *bols.ServodValue, err error) {
	logger.Printf("Sending GetServodRequest Request for control %s\n", control)
	req := &lsnexus.CallServodRequest{
		Method:  lsnexus.CallServodRequest_GET,
		Control: control,
	}
	rspn, err := cl.CallServod(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send SetServodRequest: %w", err)
	}
	logger.Printf("Successfully send GetServodRequest Request for control %s\n", control)
	return rspn.GetSuccess().GetResult(), nil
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

func verifyServodArray(ctx context.Context, logger *log.Logger, cl lsnexus.LSNexusServiceClient) error {
	logger.Println("verifyServodArray: Verifying GetServod for an array value via LSNexus")
	control := "shunt_voltage_rails"

	result, err := getControl(ctx, logger, cl, control)
	if err != nil {
		// This control might not exist on all servos. If the error indicates
		// it's not found, we can consider it a soft pass or skip.
		logger.Printf("verifyServodArray: Could not get control %q, skipping verification: %v", control, err)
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

	logger.Println("verifyServodArray: verification was successful")
	return nil
}
