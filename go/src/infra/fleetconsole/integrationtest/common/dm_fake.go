// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate mockgen -copyright_file ./copyright_header.txt -package common -destination mock_dm_client.go -self_package go.chromium.org/infra/fleetconsole/integrationtest go.chromium.org/chromiumos/config/go/test/api DeviceLeaseServiceClient
package common

import (
	"context"

	"github.com/golang/mock/gomock"
	"google.golang.org/grpc"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
	"go.chromium.org/infra/fleetconsole/internal/devicemanagerclient"
)

type fakeDeviceManager struct {
	*MockDeviceLeaseServiceClient
	devices []*api.Device
}

func NewFakeDeviceManagerBuilder(ctrl *gomock.Controller) *fakeDeviceManager {
	return &fakeDeviceManager{
		MockDeviceLeaseServiceClient: NewMockDeviceLeaseServiceClient(ctrl),
	}
}

func (f *fakeDeviceManager) ListDevices(ctx context.Context, in *api.ListDevicesRequest, opts ...grpc.CallOption) (*api.ListDevicesResponse, error) {
	return &api.ListDevicesResponse{
		Devices: f.devices,
	}, nil
}

func (f *fakeDeviceManager) WithDevices(devices []*api.Device) *fakeDeviceManager {
	f.devices = devices
	return f
}

func (f *fakeDeviceManager) WithDevice(id string, state api.DeviceState) *fakeDeviceManager {
	device := &api.Device{
		Id: id,
		Address: &api.DeviceAddress{
			Host: "127.0.0.1",
			Port: 8080,
		},
		Type:  api.DeviceType_DEVICE_TYPE_PHYSICAL,
		State: state,
	}
	f.devices = append(f.devices, device)
	return f
}

func (f *fakeDeviceManager) WithDeviceWithId(id string) *fakeDeviceManager {
	return f.WithDevice(id, api.DeviceState_DEVICE_STATE_AVAILABLE)
}

func (f *fakeDeviceManager) Build(env *testEnv) {
	consoleserver.SetDeviceManagerClient(env.Frontend, func(ctx context.Context, isProd bool) (*devicemanagerclient.Client, error) {
		return &devicemanagerclient.Client{
			Leaser: f,
		}, nil
	})
}
