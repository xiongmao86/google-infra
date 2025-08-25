// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"path/filepath"

	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/lib/labservice"
)

// printServiceInfo logs the key attributes of the LsNexus service
// configuration. This is useful for debugging and verifying that the service
// has been initialized with the correct parameters.
func (service *LsNexus) printServiceInfo() {
	service.logger.Println("Successfully served Start request")
	service.logger.Println("board: ", service.board)
	service.logger.Println("model: ", service.model)
	service.logger.Println("pools: ", service.pools)
	service.logger.Println("servod_serial: ", service.servodSerial)
	service.logger.Println("servod_container: ", service.servodContainer)
	service.logger.Println("servod_port: ", service.servodPort)
}

// parseAndInitService extracts service configuration from the start request
// and initializes the LsNexus service instance.
//
// This function populates the service's fields such as board, model, pools,
// and servod-related details. It attempts to extract these values from the
// provided request map. If a value is not present in the request, it falls
// back to using the corresponding value from the DUT topology.
func (service *LsNexus) parseAndInitService(req map[string]*anypb.Any, dut *labapi.Dut) {
	if err := extractStringTo(req, "board", &service.board); err != nil {
		service.logger.Println("Failed to parse board argument: ", err)
	}
	if service.board == "" {
		service.board = dut.GetChromeos().GetDutModel().GetBuildTarget()
	}

	if err := extractStringTo(req, "model", &service.model); err != nil {
		service.logger.Println("Failed to parse model argument: ", err)
	}
	if service.model == "" {
		service.model = dut.GetChromeos().GetDutModel().GetModelName()
	}

	pools, err := extractList(req, "pools")
	if err != nil {
		service.logger.Println("Failed to parse pools argument: ", err)
	}
	if len(pools) > 0 {
		service.pools = make([]string, len(pools))
		for i, pool := range pools {
			service.pools[i] = pool.GetStringValue()
		}
	} else {
		service.pools = dut.GetPools()
	}

	if err := extractStringTo(req, "servod_serial", &service.servodSerial); err != nil {
		service.logger.Println("Failed to parse servod_serial argument: ", err)
	}
	if service.servodSerial == "" {
		service.servodSerial = dut.GetChromeos().GetServo().GetSerial()
	}

	if err := extractStringTo(req, "servod_container", &service.servodContainer); err != nil {
		service.logger.Println("Failed to parse servod_container argument: ", err)
	}
	if service.servodContainer == "" {
		service.servodContainer = dut.GetChromeos().GetServo().GetContainerName()
	}

	if err := extractIntTo(req, "servod_port", &service.servodPort); err != nil {
		service.logger.Println("Failed to parse servod_port argument: ", err)
	}
	if service.servodPort == 0 {
		service.servodPort = dut.GetChromeos().GetServo().GetServodAddress().GetPort()
	}
}

func (service *LsNexus) setCurrentLogFileNameIfEmpty(ctx context.Context) {
	// 1. If service.currentLogFileName is not empty, return
	if service.currentLogFileName != "" {
		return
	}
	if service.cl == nil {
		service.logger.Println("Cannot set current log file name: BOLS client is not available.")
		return
	}
	// 2. Use GetFileStat of BOLS service to get the file information of fmt.Sprintf("/var/log/servod_%d/latest.DEBUG", port)
	filePath := fmt.Sprintf("/var/log/servod_%d/latest.DEBUG", service.servodPort)
	bolsReq := &bols.GetFileStatRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    service.servodPort,
			ServoSerial:   service.servodSerial,
			ContainerName: service.servodContainer,
		},
		Filepath: filePath,
	}

	bolsRsp, err := service.cl.GetFileStat(ctx, bolsReq)
	// 4. Do not return an error if error occurs. Just log it.
	if err != nil {
		service.logger.Printf("Failed to get file stat for %s from BOLS: %v", filePath, err)
		return
	}
	if bolsRsp.GetFileStats() == nil {
		service.logger.Printf("BOLS GetFileStat response for %s did not contain file stats.", filePath)
		return
	}
	resolvedPath := bolsRsp.GetFileStats().GetPath()
	if resolvedPath == "" {
		service.logger.Printf("BOLS GetFileStat response for %s contained an empty resolved path.", filePath)
		return
	}
	// 3. Then use the base name of FileStats.Path to set service.currentLogFileName.
	service.currentLogFileName = filepath.Base(resolvedPath)
	service.logger.Printf("Set currentLogFileName to: %s", service.currentLogFileName)
}

// initializeByLabservice reads DUT-topology infro from labservice and initizlize LSNexus.
func (service *LsNexus) initializeByLabservice(ctx context.Context, labserviceAddr, unit string) error {
	if unit == "" {
		return fmt.Errorf("initialize by labservice: unit is not provided")
	}
	if labserviceAddr == "" {
		return fmt.Errorf("initialize by labservice: labservice address is not provided")
	}
	topology, err := labservice.DutTopology(ctx, unit, labserviceAddr)
	if err != nil {
		return fmt.Errorf("initialize by labservice: failed to get topology for unit %s: %w", unit, err)
	}
	if len(topology.GetDuts()) == 0 {
		return fmt.Errorf("initialize by labservice: no dut found for unit %s", unit)
	}
	if len(topology.GetDuts()) > 1 {
		return fmt.Errorf("initialize by labservice: more than one dut found for unit %s", unit)
	}
	dut := topology.GetDuts()[0]
	req := make(map[string]*anypb.Any)
	service.parseAndInitService(req, dut)
	service.initBolsClient("", dut)
	service.printServiceInfo()
	return nil
}

// initBolsClient establishes a connection to the BOLS service. It determines
// the BOLS address from the provided argument, or by inspecting the DUT
// topology if the address is not explicitly given.
func (service *LsNexus) initBolsClient(bolsAddr string, dut *labapi.Dut) {
	if bolsAddr == "" {
		// if not provided then try to read from service or DUT.
		if service.servodContainer != "" {
			// BOLS is in a satlab. The BOLS address should be bols:9100
			bolsAddr = "bols:9100"
		} else if dut.GetChromeos().GetServo().GetServodAddress().GetAddress() != "" {
			bolsAddr = fmt.Sprintf("%s:%d",
				dut.GetChromeos().GetServo().GetServodAddress().GetAddress(), 9100)
		}
	}
	if bolsAddr == "" {
		service.logger.Println("No BOLS address configured. LSNexus will operate without a BOLS client.")
		return
	}
	service.logger.Println("Connecting to BOLS at address: ", bolsAddr)
	bolsClient, conn, clientErr := connectToBOLS(bolsAddr) // Use updated connectToBOLS
	if clientErr != nil {
		service.logger.Printf("Failed to connect to BOLS at %s: %v\n", bolsAddr, clientErr)
		// Decide if this is a fatal error for Start. Currently, it logs and continues.
	} else {
		service.cl = bolsClient
		service.bolsConn = conn // Store the connection
		service.logger.Println("Connected to BOLS")
	}
}

// extractStringTo safely extracts a string value from a map of `anypb.Any`
// messages. If the key is not found, it does nothing.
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

// extractIntTo safely extracts an int32 value from a map of `anypb.Any`
// messages. If the key is not found, it does nothing.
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

// extractList safely extracts a list of `structpb.Value` from a map of
// `anypb.Any` messages. If the key is not found, it returns a nil slice.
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

// extractDUTTo safely extracts a `labapi.Dut` protobuf message from a map of
// `anypb.Any` messages. If the key is not found, it does nothing.
func extractDUTTo(req map[string]*anypb.Any, key string, to *labapi.Dut) error {
	if untyped, ok := req[key]; ok {
		if err := untyped.UnmarshalTo(to); err != nil {
			return err
		}
	}
	return nil
}
