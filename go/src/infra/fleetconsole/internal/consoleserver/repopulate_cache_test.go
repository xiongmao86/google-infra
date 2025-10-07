// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
)

func TestMergeSwarmingInfo(t *testing.T) {
	devices := []*chromeosdevicedb.DeviceDAO{
		{
			Id: "test_device",
			DeviceSpec: &chromeosdevicedb.DeviceSpecDAO{
				Labels: map[string]*devicesdb.LabelValuesDAO{
					"ufs_namespace": {Values: []string{"test_namespace"}},
				},
			},
		},
	}

	swarmingInfo := map[string]map[string][]string{
		"test_device": {
			"label-1": {"value-1"},
		},
	}

	want := []*chromeosdevicedb.DeviceDAO{
		{
			Id: "test_device",
			DeviceSpec: &chromeosdevicedb.DeviceSpecDAO{
				Labels: map[string]*devicesdb.LabelValuesDAO{
					"label-1":       {Values: []string{"value-1"}},
					"ufs_namespace": {Values: []string{"test_namespace"}},
				},
			},
		},
	}

	mergeSwarmingInfo(context.Background(), devices, swarmingInfo)

	if diff := cmp.Diff(want, devices); diff != "" {
		t.Errorf("mergeSwarmingInfo() mismatch (-want +got):\n%s", diff)
	}
}
