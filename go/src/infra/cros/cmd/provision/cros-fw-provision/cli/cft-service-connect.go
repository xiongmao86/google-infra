// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Provides functionality to connect to other CFT services.
package cli

import (
	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"
)

func connectToDutServer(dutServAddr string) (api.DutServiceClient, error) {
	dutConn, err := grpc.NewClient(dutServAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to connect to Dut Server")
	}
	return api.NewDutServiceClient(dutConn), nil
}

func connectToLSNexus(lsnexusAddr string) (lsnexus.LSNexusServiceClient, error) {
	conn, err := grpc.NewClient(lsnexusAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to connect to lsnexus")
	}
	return lsnexus.NewLSNexusServiceClient(conn), nil
}
