// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate mockgen -copyright_file ./copyright_header.txt -package common -destination mock_ufs_client.go -self_package go.chromium.org/infra/fleetconsole/integrationtest go.chromium.org/infra/unifiedfleet/api/v1/rpc FleetClient
package common

import (
	"context"
	"fmt"

	"github.com/golang/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
	"go.chromium.org/infra/fleetconsole/internal/ufsclient"
	ufspbm "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

type fakeUFS struct {
	*MockFleetClient
	chromeosDevices  []*ufspbm.DeviceLabels
	osPartnerDevices []*ufspbm.DeviceLabels
}

// ListDeviceLabels provides a fake implementation for the ListDeviceLabels RPC,
// overriding the embedded mock's method.
func (f *fakeUFS) ListDeviceLabels(ctx context.Context, in *ufspb.ListDeviceLabelsRequest, opts ...grpc.CallOption) (*ufspb.ListDeviceLabelsResponse, error) {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return nil, fmt.Errorf("fakeUFS: no metadata in context")
	}

	namespaceValues := md.Get(ufsUtil.Namespace)
	if len(namespaceValues) == 0 {
		return nil, fmt.Errorf("fakeUFS: namespace not in metadata")
	}

	namespace := namespaceValues[0]

	if namespace == ufsUtil.OSPartnerNamespace {
		return &ufspb.ListDeviceLabelsResponse{
			Labels: f.osPartnerDevices,
		}, nil
	}

	return &ufspb.ListDeviceLabelsResponse{
		Labels: f.chromeosDevices,
	}, nil
}

// NewFakeUFSBuilder creates a builder to construct a fakeUFS instance.
func NewFakeUFSBuilder(ctrl *gomock.Controller) *fakeUFS {
	return &fakeUFS{
		MockFleetClient: NewMockFleetClient(ctrl),
	}
}

func (f *fakeUFS) WithChromeOSDevices(devices []*ufspbm.DeviceLabels) *fakeUFS {
	f.chromeosDevices = devices
	return f
}

func (f *fakeUFS) Build(env *testEnv) {
	consoleserver.SetUFSClient(env.Frontend, func(ctx context.Context, isProd bool) (ufsclient.Client, error) {
		return f, nil
	})
}

func LabelsFromMap(m map[string][]string) map[string]*ufspbm.DeviceLabelValues {
	labels := make(map[string]*ufspbm.DeviceLabelValues, len(m))
	for k, v := range m {
		labels[k] = &ufspbm.DeviceLabelValues{
			LabelValues: v,
		}
	}
	return labels
}
