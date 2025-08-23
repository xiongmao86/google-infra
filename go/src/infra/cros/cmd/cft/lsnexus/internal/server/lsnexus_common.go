// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"google.golang.org/protobuf/types/known/anypb"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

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
