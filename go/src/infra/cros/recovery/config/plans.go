// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// List of known plans.
//
// Note that plans are named by the type of device that they refer to.
// There is exactly one plan per type of device.
const (
	PlanAndroid         = "android"
	PlanCrOS            = "cros"
	PlanCrOSBase        = "cros_base"
	PlanCrOSDeploy      = "cros_deploy"
	PlanCrOSAudit       = "cros_audit"
	PlanCrOSDeepRepair  = "cros_deep_repair"
	PlanServo           = "servo"
	PlanServoDeepRepair = "servo_deep_repair"
	PlanServoFwUpdate   = "servo_fw_update"
	PlanChameleon       = "chameleon"
	PlanBluetoothPeer   = "bluetooth_peer"
	PlanWifiRouter      = "wifi_router"
	PlanHMR             = "human_motion_robot"
	PlanDolos           = "dolos"
	PlanAMT             = "amt_manager"
	PlanPASIT           = "pasit"
	// PlanClosing:
	// - Final plan, runs if configured.
	// - Goal: clean up devices.
	// - Actions can fail, but the plan itself must always succeed.
	PlanClosing = "close"
)
