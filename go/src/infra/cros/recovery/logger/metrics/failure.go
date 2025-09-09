// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import "time"

// FailureType describes the type of the failure that occurred on the DUT.
type FailureType string

const (
	FailureTypeUnspecified  = ""
	FailureTypeProvisioning = "provisioning"
	FailureTypeRepair       = "repair"
)

// Failure is an event that occurred on a DUT.
type Failure struct {
	// Name is the identifier for an failure. It is controlled by Karte.
	Name string
	// SwarmingTaskID is the ID of the associated swarming task.
	SwarmingTaskID string
	// BuildbucketID is the ID of the buildbucket build.
	BuildbucketID string
	// FailureType is a coarse-grained type of observation e.g. "ssh".
	FailureType FailureType
	// DeviceId is the unique identifier of the device in inventory.
	DeviceId string
	// DeviceName is the resource name for the device.
	DeviceName string
	// DeviceState is the state of the DUT at the time of the failure.
	DeviceState string
	// DeviceModel is the model of the device this event applies to.
	DeviceModel string
	// DeviceBoard is the board of the device .
	DeviceBoard string
	// DeviceOsBuild is the build version in the device at the time of the failure;
	DeviceOsBuild string
	// DeviceOsType is the type of the os at the time of the failure;
	DeviceOsType string
	//FailureTime is the time when the failure occurred
	FailureTime time.Time
}
