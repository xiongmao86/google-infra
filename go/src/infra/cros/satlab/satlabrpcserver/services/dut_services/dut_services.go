// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dut_services

import (
	"context"

	"go.chromium.org/infra/cros/satlab/common/enumeration"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
)

// Device is a struct provides the information
// of the IP address and is connected.
type Device struct {
	IP           string
	MACAddress   string
	IsPingable   bool
	HasTestImage bool
	HasADImage   bool

	Executor executor.IDeviceExecutor
}

// IDUTServices provides the services that regulate the DUTs.
type IDUTServices interface {
	// GetConnectedIPs get the connected IPs from `dnsmasq.lease`
	// and then check the IPs are alive.
	GetConnectedIPs(ctx context.Context) ([]Device, error)

	// GetUSBDevicePaths returns all the USBDevices instance of plugged devices
	GetUSBDevicePaths(ctx context.Context) ([]enumeration.USBDevice, error)
}
