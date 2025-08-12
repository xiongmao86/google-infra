// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package labservice

import (
	"context"
	"time"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

// DutTopology retrieves the DUT topology from labservice.
func DutTopology(ctx context.Context, unitname, labserviceAddr string, timeout time.Duration) (*labapi.DutTopology, error) {
	if unitname == "" {
		return nil, errors.Fmt("dut-topology: unit name is not provided")
	}
	conn, err := common.ConnectWithService(ctx, labserviceAddr)
	if err != nil {
		return nil, errors.Fmt("dut-topology: fail to connect to labservice %s: %w", labserviceAddr, err)
	}
	if err != nil {
		return nil, errors.Fmt("dut-topology: fail to connect to labservice %s: %w", labserviceAddr, err)
	}
	defer conn.Close()

	client := labapi.NewInventoryServiceClient(conn)
	if client == nil {
		return nil, errors.New("dut-topology: fail to create inventory client")
	}
	stream, err := client.GetDutTopology(ctx,
		&labapi.GetDutTopologyRequest{
			Id: &labapi.DutTopology_Id{
				Value: unitname,
			},
		},
	)
	if err != nil {
		return nil, errors.Fmt("dut-topology: cache address detection: get dut topology: %w", err)
	}
	response := &labapi.GetDutTopologyResponse{}
	if err := stream.RecvMsg(response); err != nil {
		return nil, errors.Fmt("dut-topology: parse response: %w", err)
	}
	return response.GetSuccess().GetDutTopology(), nil
}
