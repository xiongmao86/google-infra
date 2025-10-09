// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"cmp"
	"context"
	"database/sql"
	"maps"
	"slices"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	androiddevicedb "go.chromium.org/infra/fleetconsole/internal/database/android_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	omnilab_pubsub "go.chromium.org/infra/fleetconsole/omnilab/omnilab-pubsub"
)

func UpdateAndroidDevices(ctx context.Context, db *sql.DB, labResource *omnilab_pubsub.MonitoredRecord, isProd bool) (err error) {
	if labResource == nil {
		return errors.New("lab resource is nil")
	}
	if labResource.HostEntry == nil || labResource.HostEntry.Identifier == nil {
		logging.Warningf(ctx, "invalid lab resource: host or identifier is nil")
		return nil
	}
	host, devices := parseHostAndDevice(ctx, labResource, isProd)
	// devices can be nil if there are no devices
	if host == nil {
		logging.Warningf(ctx, "Skipping host, labResource: %v", labResource)
		return nil
	}

	// CRITICAL: Sort by the primary key (`id`) to prevent deadlocks.
	// The `INSERT ... ON CONFLICT` statement can cause deadlocks if two concurrent
	// transactions try to update the same set of rows in a different order.
	// By sorting, we guarantee a consistent lock acquisition order for all transactions.
	slices.SortFunc(devices, func(a, b *androiddevicedb.DeviceDAO) int {
		return cmp.Compare(a.Id, b.Id)
	})

	err = upsertAndroidDevices(ctx, db, devices)
	if err != nil {
		return err
	}

	err = deleteAndroidDevicesOfHostNotInList(ctx, db, host.hostname, devices)
	if err != nil {
		return err
	}

	err = upsertAndroidHost(ctx, db, host)
	if err != nil {
		return err
	}

	return nil
}

type host struct {
	hostname  string
	hostGroup []string
	state     string
}

func parseHostAndDevice(ctx context.Context, labResource *omnilab_pubsub.MonitoredRecord, isProd bool) (*host, []*androiddevicedb.DeviceDAO) {
	hostname := labResource.HostEntry.Identifier["host_name"]
	var hostGroup []string
	for _, attr := range labResource.HostEntry.Attribute {
		if attr.Name == "host_group" {
			hostGroup = append(hostGroup, attr.Value)
		}
	}
	if isProd {
		if hostname == "" || len(hostGroup) == 0 {
			return nil, nil
		}
	} else {
		if hostname == "" {
			return nil, nil
		}
	}

	hostState := "" //TODO (pietroscutta): parse the state into an enum
	labName := ""
	for _, res := range labResource.HostEntry.Attribute {
		if res.Name == "status" {
			hostState = res.Value
		}
		if res.Name == "lab_location" {
			labName = res.Value
		}
	}

	host := &host{
		hostname:  hostname,
		hostGroup: hostGroup,
		state:     hostState,
	}

	// Using a map to avoid duplicate ids
	devices := make(map[string]*androiddevicedb.DeviceDAO)
	for _, d := range labResource.DeviceEntry {
		id := d.Identifier["device_id"]
		if id == "" {
			continue
		}

		if _, exists := devices[id]; exists {
			logging.Warningf(ctx, "Duplicate device ID found: %s", id)
			continue
		}

		device := androiddevicedb.DeviceDAO{
			Id:        id,
			LabName:   labName,
			Hostname:  hostname,
			HostGroup: hostGroup,
			Labels:    make(map[string]*devicesdb.LabelValuesDAO),
		}

		for _, attr := range d.Attribute {
			if attr.Name == "run_target" {
				device.RunTarget = attr.Value
			}
			if attr.Name == "status" {
				device.State = attr.Value //TODO (pietroscutta): parse the state into an enum
			}

			if label, ok := device.Labels[attr.Name]; ok {
				label.Values = append(label.Values, attr.Value)
			} else {
				device.Labels[attr.Name] = &devicesdb.LabelValuesDAO{Values: []string{attr.Value}}
			}
		}

		devices[id] = &device
	}

	return host, slices.Collect(maps.Values(devices))
}
