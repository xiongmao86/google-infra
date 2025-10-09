// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.chromium.org/chromiumos/config/go/test/api"

	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	ufsmodel "go.chromium.org/infra/unifiedfleet/api/v1/models"
)

func TestProcessUfsDevices(t *testing.T) {
	ctx := context.Background()
	states := map[string]api.DeviceState{
		"test_device":  1,
		"test_device3": 1,
	}
	devices := make(map[string]*chromeosdevicedb.DeviceDAO)
	devicesUfs := []*ufsmodel.DeviceLabels{
		{
			Name: "test_device",
			Labels: map[string]*ufsmodel.DeviceLabelValues{
				"label-1": {
					LabelValues: []string{
						"value-1",
					},
				},
			},
		},
		{
			Name: "test_device2",
			Labels: map[string]*ufsmodel.DeviceLabelValues{
				"label-2": {
					LabelValues: []string{
						"value-2",
					},
				},
			},
		},
		{
			Name: "test_device3",
			Labels: map[string]*ufsmodel.DeviceLabelValues{
				"label-3": {
					LabelValues: []string{
						"value-3",
					},
				},
			},
		},
		{
			Name: "test_device3",
			Labels: map[string]*ufsmodel.DeviceLabelValues{
				"label-4": {
					LabelValues: []string{
						"value-4",
					},
				},
			},
		},
	}

	want := map[string]*chromeosdevicedb.DeviceDAO{
		"test_device": {
			Id:      "test_device",
			Address: nil,
			DeviceSpec: &chromeosdevicedb.DeviceSpecDAO{
				Labels: map[string]*devicesdb.LabelValuesDAO{
					"label-1":       {Values: []string{"value-1"}},
					"ufs_namespace": {Values: []string{"os"}},
				},
			},
			State: "DEVICE_STATE_AVAILABLE",
		},
		"test_device2": {
			Id:      "test_device2",
			Address: nil,
			DeviceSpec: &chromeosdevicedb.DeviceSpecDAO{
				Labels: map[string]*devicesdb.LabelValuesDAO{
					"label-2":       {Values: []string{"value-2"}},
					"ufs_namespace": {Values: []string{"os"}},
				},
			},
			State: "DEVICE_STATE_UNSPECIFIED",
		},
		"test_device3": {
			Id:      "test_device3",
			Address: nil,
			DeviceSpec: &chromeosdevicedb.DeviceSpecDAO{
				Labels: map[string]*devicesdb.LabelValuesDAO{
					"label-3":       {Values: []string{"value-3"}},
					"label-4":       {Values: []string{"value-4"}},
					"ufs_namespace": {Values: []string{"os"}},
				},
			},
			State: "DEVICE_STATE_AVAILABLE",
		},
	}

	processUfsDevices(ctx, devicesUfs, states, devices, "os")
	processUfsDevices(ctx, []*ufsmodel.DeviceLabels{
		{
			Name: "test_device3",
			Labels: map[string]*ufsmodel.DeviceLabelValues{
				"label-5": {
					LabelValues: []string{
						"value-5",
					},
				},
			},
		},
	}, states, devices, "os-partner")

	want["test_device3"].DeviceSpec.Labels["ufs_namespace"] = &devicesdb.LabelValuesDAO{Values: []string{"os", "os-partner"}}
	want["test_device3"].DeviceSpec.Labels["label-5"] = &devicesdb.LabelValuesDAO{Values: []string{"value-5"}}

	if diff := cmp.Diff(want, devices); diff != "" {
		t.Errorf("processUfsDevices() mismatch (-want +got):\n%s", diff)
	}
}
