// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// TODO - test this prototype config to establish the AL Labqual workflow
//
// ALVerifyConfig provides config to verify lab qualification
// on AL devices setup.
func LabqualConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanAndroid,
		},
		Plans: map[string]*Plan{
			PlanAndroid: setAllowFail(labqualPlan(), false),
		},
	}
}

func labqualPlan() *Plan {
	return &Plan{
		CriticalActions: labqualCriticalActions(),
		Actions:         labqualActions(),
	}
}

// labqualCriticalActions returns the minimum set of critical actions
// needed to run labqual on new AL devices
func labqualCriticalActions() []string {
	actions := []string{
		"Mark as Android based",
		"Set CacheService address",
		"Android: Has repair-request for re-image by USB-key",
		"Android:Device is pingable",
		"ADB Connect DUT",
		"Reset provisioned info",
		"All repair-requests resolved",
		"Reset DUT-state reason",
		"Servo is in WORKING state",
		"Set state: ready",
		"Android is accessible",
		"ADB set Android as always awake",
		"Android: Collect logs",
		"Read bootId",
		"Device Uptime",
		"Verify by host that DUT has default GBB flags",
		"Verify that DUT is not in DEV mode",
		"Missing HWID",
		"Match HWID",
		"Missing serial-number",
		"Match serial-number",
		"Android: RO Firmware matches the recovery-version",
		"Reboot by ADB",
		"Cold reset by servo and wait for ping",
		"Install Android OS by booting from servo USB-drive",
		"Foil: Install Android OS from servo USB-drive",
		"Force reimage to ChromeOS in DEV mode",
		"Install OS in recovery mode by booting from servo USB-drive",
		"Place reboot request for labstation",
		"Is Android based?",
		"Update FW and install Android OS from servo USB-drive",
		"Create log collection info",
		"Collect logs from DUT on /sys/fs/pstore/*",
		"Android: Collect dmesg logs from DUT",
		"Provision to stable-version if required",
		"Android: Verify OS is on stable-version",
		"Download stable image to USB-key",
		"Call servod to download image to USB-key",
		"Update FW from fw-image by servo and wait for boot",
	}
	return actions
}

// labqualActions takes the list of repair actions and remove any recovery steps
func labqualActions() map[string]*Action {
	labqualActions := map[string]*Action{}
	for k, v := range crosRepairActions() {
		v.RecoveryActions = []string{}
		labqualActions[k] = v
	}
	return labqualActions
}
