// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androiddevicedb

import (
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

// DeviceDAO represents a device as saved in AlloyDB
type DeviceDAO struct {
	Id        string
	Hostname  string
	LabName   string
	State     string
	HostGroup []string
	RunTarget string
	Labels    map[string]*devicesdb.LabelValuesDAO
}

func (device *DeviceDAO) DeviceAsDBArguments() []any {
	return []any{
		device.Id,
		device.LabName,
		queryutils.ToPostgresArrayString(device.HostGroup),
		device.RunTarget,
		device.State,
		device.Hostname,
		device.Labels,
	}
}
