// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"

	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// Start receives the generic start request, which contains DUT and other
// attributes needed to set up the LsNexus service. This function initializes
// the BOLS client for further communication.
//
// The start request is expected to contain a message with various key-value
// pairs that configure the service. The primary keys extracted are:
//   - "dut": A labapi.Dut protobuf message containing DUT topology information.
//   - "bols_addr": The address of the BOLS service (e.g., "localhost:8080").
//   - "board": The board name of the DUT.
//   - "model": The model name of the DUT.
//   - "pools": A list of pools the DUT belongs to.
//   - "servod_serial": The serial number for the servod connection.
//   - "servod_container": The container name for the servod connection.
//   - "servod_port": The port number for the servod connection.
//
// If some of these values are not provided in the request, the service will
// attempt to fall back to the values found within the "dut" message.
//
// Example of expected structure within the GenericStartRequest:
//
//	Message: {
//	  "dut": <labapi.Dut message>,
//	  "bols_addr": "127.0.0.1:9006",
//	  "board": "my-board",
//	  "model": "my-model",
//	  ...
//	}
func (service *LsNexus) Start(ctx context.Context, start *api.GenericStartRequest) (*api.GenericStartResponse, error) {
	req := start.GetMessage().GetValues()

	for key, val := range req {
		service.logger.Printf("%s: %s", key, val.String())
	}

	dut := &labapi.Dut{}
	if err := extractDUTTo(req, "dut", dut); err != nil {
		service.logger.Println("Failed to extract DUT topology: ", err)
		// Do not return error until lsnexus code is stabilized.
		return &api.GenericStartResponse{}, nil
	}

	if dut.GetChromeos().GetServo().GetState() == labapi.PeripheralState_BROKEN {
		service.logger.Println("LSNexus will not be operational because here is no working servo")
		return &api.GenericStartResponse{}, nil
	}

	// Parse out the request to fill in values for LsNexus.
	service.parseAndInitService(req, dut)

	// Clean up any existing BOLS connection before establishing a new one
	if service.bolsConn != nil {
		service.logger.Println("GenericStart: Closing existing BOLS connection.")
		service.bolsConn.Close()
		service.bolsConn = nil
		service.cl = nil
	}

	var bolsAddr string
	if err := extractStringTo(req, "bols_addr", &bolsAddr); err != nil {
		service.logger.Println("Failed to parse bols_addr argument: ", err)
	}
	service.initBolsClient(bolsAddr, dut)
	service.printServiceInfo()

	return &api.GenericStartResponse{}, nil
}

// Stop receives the generic stop request. This function closes the BOLS
// connection and attempts to save the servod logs.
func (service *LsNexus) Stop(ctx context.Context, _ *api.GenericStopRequest) (*api.GenericStopResponse, error) {
	service.logger.Println("Received Stop request.")
	if service.cl == nil {
		service.logger.Println("LSNexus will not save servod log because there is no BOLS client (service.cl is nil)")
	} else {
		// Attempt to save servod logs even if BOLS connection (service.bolsConn) might be closing/closed.
		// The BOLS client (service.cl) might still be usable if the connection hasn't been explicitly closed yet by Stop.
		if err := service.saveServodLogs(ctx); err != nil {
			service.logger.Println("Warning: failed to download servod logs during Stop: ", err)
		}
	}

	if service.bolsConn != nil {
		service.logger.Println("Closing BOLS connection.")
		err := service.bolsConn.Close()
		if err != nil {
			service.logger.Printf("Error closing BOLS connection: %v", err)
		}
		service.bolsConn = nil // Nullify to indicate it's closed
		service.cl = nil       // Also nullify the client
	} else {
		service.logger.Println("No active BOLS connection to close.")
	}

	service.logger.Println("LSNexus Stop request processed.")
	return &api.GenericStopResponse{}, nil
}

func extractStringTo(req map[string]*anypb.Any, key string, to *string) error {
	if untyped, ok := req[key]; ok {
		val := structpb.Value{}
		if err := untyped.UnmarshalTo(&val); err != nil {
			return err
		}
		*to = val.GetStringValue()
	}
	return nil
}

func extractIntTo(req map[string]*anypb.Any, key string, to *int32) error {
	if untyped, ok := req[key]; ok {
		val := structpb.Value{}
		if err := untyped.UnmarshalTo(&val); err != nil {
			return err
		}
		*to = int32(val.GetNumberValue())
	}
	return nil
}

func extractList(req map[string]*anypb.Any, key string) ([]*structpb.Value, error) {
	if untyped, ok := req[key]; ok {
		val := structpb.Value{}
		if err := untyped.UnmarshalTo(&val); err != nil {
			return nil, err
		}
		return val.GetListValue().GetValues(), nil
	}
	return nil, nil
}

func extractDUTTo(req map[string]*anypb.Any, key string, to *labapi.Dut) error {
	if untyped, ok := req[key]; ok {
		if err := untyped.UnmarshalTo(to); err != nil {
			return err
		}
	}
	return nil
}
