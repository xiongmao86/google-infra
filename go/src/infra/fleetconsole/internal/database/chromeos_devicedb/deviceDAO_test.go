// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package chromeosdevicedb

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	ufsmodel "go.chromium.org/infra/unifiedfleet/api/v1/models"
)

func TestFromUfsDevice(t *testing.T) {
	d := &ufsmodel.DeviceLabels{
		Name: "test_device",
		Labels: map[string]*ufsmodel.DeviceLabelValues{
			"label-1": {
				LabelValues: []string{
					"value-1",
				},
			},
		},
	}

	want := &DeviceDAO{
		Id:      "test_device",
		Address: nil,
		DeviceSpec: &DeviceSpecDAO{
			Labels: map[string]*devicesdb.LabelValuesDAO{
				"label-1":       {Values: []string{"value-1"}},
				"ufs_namespace": {Values: []string{"test_namespace"}},
			},
		},
		State: "test_state",
	}

	got := FromUfsDevice(d, "test_state", "test_namespace")

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FromUfsDevice() mismatch (-want +got):\n%s", diff)
	}
}
