// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androiddevicedb

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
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

func (device *DeviceDAO) ToListDevicesDevice() *fleetconsolerpc.Device {
	labels := make(map[string]*fleetconsolerpc.LabelValues)
	for k, v := range device.Labels {
		labels[k] = &fleetconsolerpc.LabelValues{
			Values: v.Values,
		}
	}
	labels["hostname"] = &fleetconsolerpc.LabelValues{
		Values: []string{device.Hostname},
	}
	labels["lab_name"] = &fleetconsolerpc.LabelValues{
		Values: []string{device.LabName},
	}
	labels["state"] = &fleetconsolerpc.LabelValues{
		Values: []string{device.State},
	}
	labels["host_group"] = &fleetconsolerpc.LabelValues{
		Values: device.HostGroup,
	}
	labels["run_target"] = &fleetconsolerpc.LabelValues{
		Values: []string{device.RunTarget},
	}

	return &fleetconsolerpc.Device{
		Id: device.Id,
		DeviceSpec: &fleetconsolerpc.DeviceSpec{
			Labels: labels,
		},
	}
}

func FromDbRows(rows *sql.Rows) (*DeviceDAO, error) {
	var device DeviceDAO
	var labelsJSON []byte
	var hostgroup string

	err := rows.Scan(
		&device.Id,
		&device.LabName,
		// &device.HostGroup,
		&hostgroup,
		&device.RunTarget,
		&device.State,
		&device.Hostname,
		&labelsJSON,
	)
	if err != nil {
		return nil, err
	}
	fmt.Printf("hostgroup: %v\n", hostgroup)
	device.HostGroup = queryutils.FromPostgresArrayString(hostgroup)

	device.Labels = make(map[string]*devicesdb.LabelValuesDAO)

	err = json.Unmarshal(labelsJSON, &device.Labels)
	if err != nil {
		fmt.Printf("device: %v\n", device)
		fmt.Printf("%s.labelsJSON: %s\n", device.Id, string(labelsJSON))
		return nil, err
	}
	return &device, nil
}
