// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"maps"
	"slices"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	omnilab_pubsub "go.chromium.org/infra/fleetconsole/omnilab/omnilab-pubsub"
)

func UpdateAndroidDevices(ctx context.Context, db *sql.DB, labResource *omnilab_pubsub.MonitoredRecord) (err error) {
	if labResource.HostEntry == nil || labResource.HostEntry.Identifier == nil {
		return errors.New("invalid lab resource: host or identifier is nil")
	}
	host, devices := parseHostAndDevice(ctx, labResource)
	// devices can be nil if there are no devices
	if host == nil {
		logging.Warningf(ctx, "Skipping host, labResource: %v", labResource)
		return nil
	}

	err = updateAndroidDevicesTable(ctx, db, devices)
	if err != nil {
		return err
	}

	err = deleteAndroidDevicesOfHostNotInList(ctx, db, host.hostname, devices)
	if err != nil {
		return err
	}

	err = updateAndroidHostsTable(ctx, db, host)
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

type device struct {
	id        string
	hostname  string
	labName   string
	hostGroup []string
	runTarget string
	state     string
}

func parseHostAndDevice(ctx context.Context, labResource *omnilab_pubsub.MonitoredRecord) (*host, []device) {
	hostname := labResource.HostEntry.Identifier["host_name"]
	var hostGroup []string
	for _, attr := range labResource.HostEntry.Attribute {
		if attr.Name == "host_group" {
			hostGroup = append(hostGroup, attr.Value)
		}
	}
	if hostname == "" || len(hostGroup) == 0 {
		return nil, nil
	}

	hostState := "" //TODO (pietroscutta): parse the state into an enum
	labName := ""
	for _, res := range labResource.HostEntry.Attribute {
		if res.Name == "status" {
			hostState = res.Value // TODO: double check if this is right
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
	devices := make(map[string]device)
	for _, d := range labResource.DeviceEntry {
		runTarget := ""
		state := "" //TODO (pietroscutta): parse the state into an enum
		for _, attr := range d.Attribute {
			if attr.Name == "run_target" {
				runTarget = attr.Value
			}
			if attr.Name == "status" {
				state = attr.Value // TODO: double check if this is right
			}

		}

		if id := d.Identifier["device_id"]; id != "" && runTarget != "" {
			if _, exists := devices[id]; exists {
				logging.Warningf(ctx, "Duplicate device ID found: %s", id)
			}

			devices[id] = device{
				id:        id,
				labName:   labName,
				hostGroup: hostGroup,
				runTarget: runTarget,
				state:     state,
				hostname:  hostname,
			}
		}
	}

	return host, slices.Collect(maps.Values(devices))
}
