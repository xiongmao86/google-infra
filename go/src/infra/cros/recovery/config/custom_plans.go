// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"

	"google.golang.org/protobuf/types/known/durationpb"

	"go.chromium.org/infra/cros/recovery/tlw"
)

// DownloadImageToServoUSBDrive creates configuration to download image to USB-drive connected to the servo.
func DownloadImageToServoUSBDrive(gsImagePath, imageName string) *Configuration {
	// Let say it is Browser as it has small config.
	rc := CrosRepairConfig(tlw.DUTSetupType_CROS_BROWSER)
	rc.PlanNames = []string{
		PlanServo,
		PlanCrOS,
	}
	if rc.Plans[PlanClosing] == nil {
		panic("Closing plan is expected but not found!")
	}
	rc.Plans[PlanClosing].CriticalActions = []string{
		"Close Servo-host",
	}
	var newArgs []string
	if gsImagePath != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_image_path:%s", gsImagePath))
	} else if imageName != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_name:%s", imageName))
	}
	const targetAction = "Call servod to download image to USB-key"
	rc.Plans[PlanCrOS].CriticalActions = []string{targetAction}
	rc.Plans[PlanCrOS].GetActions()[targetAction].ExecExtraArgs = newArgs
	return rc
}

// ReserveDutConfig creates configuration to reserve a dut
func ReserveDutConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Reserve DUT",
				},
				Actions: map[string]*Action{
					"Reserve DUT": {
						Dependencies: []string{
							"Set DUT reason",
						},
						ExecName: "dut_state_reserved",
					},
					"Set DUT reason": {
						ExecName: "dut_state_reason_set_from_tags",
						ExecExtraArgs: []string{
							"tag_name:comment",
						},
						AllowFailAfterRecovery: true,
					},
				},
			},
		},
	}
}

// RestoreHWIDFromInventoryConfig reads the configuration from the inventory.
func RestoreHWIDFromInventoryConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"dut_has_hwid",
					"cros_access",
					"Set HWID of the DUT from inventory",
					"Simple reboot",
					"Sleep 1s",
					"Wait to be accessible",
					"cros_match_hwid_to_inventory",
				},
				Actions: crosRepairActions(),
			},
		},
	}
}

// RecoverCBIFromInventoryConfig restores backup CBI contents from UFS
func RecoverCBIFromInventoryConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Recover and Validate CBI",
				},
				Actions: crosRepairActions(),
			},
		},
	}
}

// FixBatteryCutOffConfig creates a custom configuration to recover by battery cut-off
func FixBatteryCutOffConfig() *Configuration {
	customFixPlan := "cros_battery_cut"
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			customFixPlan,
			PlanCrOS,
			PlanChameleon,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanHMR,
			PlanAMT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			// Not allowed to fail as servo is critical for the fix plan.
			PlanServo: servoRepairPlan(),
			// If fix didn't work then no need to run repair plans.
			customFixPlan: {
				CriticalActions: []string{
					"Is servod running",
					"Battery cut-off by servo EC console",
					"Sleep 10 seconds",
					"servo_fake_disconnect_dut",
					"Sleep 60 seconds",
				},
				Actions: crosRepairActions(),
			},
			PlanCrOS:          setAllowFail(crosRepairPlan(), false),
			PlanChameleon:     setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer: setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:    setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:           setAllowFail(hmrRepairPlan(), true),
			PlanAMT:           setAllowFail(amtRepairPlan(), true),
			PlanClosing:       setAllowFail(crosClosePlan(), true),
		},
	}
}

// EnableSerialConsoleConfig creates a custom configuration to flash serial firmware to DUT.
func EnableSerialConsoleConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			// Not allowed to fail as servo is critical for the fix plan.
			PlanServo: setAllowFail(servoRepairPlan(), false),
			PlanCrOS: {
				CriticalActions: []string{
					"Is servod running",
					"Set GBB flags to enable dev mode and boot from usb by servo",
					"Flash AP (FW) with enabled serial console",
					"Cold reset DUT by servo",
					"Sleep 10 seconds",
				},
				Actions: crosRepairActions(),
			},
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}

// SetFwTargets creates a custom configuration to update fw-targets.
func SetFwTargets(ecTarget, apTarget string) *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Set Fw-targets",
				},
				Actions: map[string]*Action{
					"Set Fw-targets": {
						ExecName: "cros_set_fw_targets",
						ExecExtraArgs: []string{
							fmt.Sprintf("ec_target:%s", ecTarget),
							fmt.Sprintf("ap_target:%s", apTarget),
						},
					},
				},
			},
		},
	}
}

func LabstationRpmPowerCycleConfig(timeToWait int) *Configuration {
	if timeToWait < 10 {
		// Minimum time needed between switch RPM action.
		timeToWait = 10
	}
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Device is accessible",
					"Power off by RPM",
					"Wait",
					"Power on by RPM",
					"Wait to be SSHable",
					"Remove reboot requests",
				},
				Actions: map[string]*Action{
					"Device is accessible": {
						Docs: []string{
							"This verifier checks whether the host is accessible over ssh.",
						},
						ExecName:               "cros_access",
						ExecTimeout:            &durationpb.Duration{Seconds: 30},
						RunControl:             RunControl_ALWAYS_RUN,
						AllowFailAfterRecovery: true,
						MetricsConfig:          &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Power off by RPM": {
						Docs: []string{
							"Power off the labstation via RPM.",
						},
						Conditions: []string{
							"rpm_action_enabled",
							"has_rpm_info",
						},
						ExecName: "rpm_power_off",
						// 60 seconds timeout via HTTP based call and 60 seconds fallback to RPM service.
						ExecTimeout:            &durationpb.Duration{Seconds: 120},
						RunControl:             RunControl_ALWAYS_RUN,
						AllowFailAfterRecovery: true,
						MetricsConfig:          &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Power on by RPM": {
						Docs: []string{
							"Power on the labstation via RPM.",
						},
						Conditions: []string{
							"rpm_action_enabled",
							"has_rpm_info",
						},
						ExecName: "rpm_power_on",
						// 60 seconds timeout via HTTP based call and 60 seconds fallback to RPM service.
						ExecTimeout:   &durationpb.Duration{Seconds: 120},
						RunControl:    RunControl_ALWAYS_RUN,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Wait": {
						ExecName: "sample_sleep",
						ExecExtraArgs: []string{
							fmt.Sprintf("sleep:%d", timeToWait),
						},
						ExecTimeout:            &durationpb.Duration{Seconds: int64(timeToWait + 10)},
						RunControl:             RunControl_ALWAYS_RUN,
						AllowFailAfterRecovery: true,
						MetricsConfig:          &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Wait to be SSHable": {
						Docs: []string{
							"Try to wait device to be sshable during after the device being rebooted.",
						},
						// Labstation may take some time to fully up(e.g. network service ready) after an update.
						// So giving it 10 minutes in here to allow more buffer.
						ExecTimeout:   &durationpb.Duration{Seconds: 600},
						ExecName:      "cros_access",
						RunControl:    RunControl_ALWAYS_RUN,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Remove reboot requests": {
						Docs: []string{
							"Remove all requests for reboot on the host.",
							"The action has to be called after reboot of the device.",
						},
						ExecName:               "cros_remove_all_reboot_request",
						AllowFailAfterRecovery: true,
						MetricsConfig:          &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
				},
			},
		},
	}
}

// ClassicProvisionConfig provision target device(DUT/labstation) to a target version of classic OS.
func ClassicProvisionConfig(provisionArgs []string) *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Device is accessible",
					"Classic provision",
				},
				Actions: map[string]*Action{
					"Device is accessible": {
						Docs: []string{
							"This verifier checks whether the host is accessible over ssh.",
						},
						ExecName:      "cros_access",
						ExecTimeout:   &durationpb.Duration{Seconds: 30},
						RunControl:    RunControl_ALWAYS_RUN,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Classic provision": {
						Docs: []string{
							"Provision device to the custom classic os version",
						},
						ExecName:      "cros_provision",
						ExecTimeout:   &durationpb.Duration{Seconds: 3600},
						ExecExtraArgs: provisionArgs,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
				},
			},
		},
	}
}

// AndroidOSProvisionConfig provision target device(DUT) to a target version of Android OS.
func AndroidOSProvisionConfig(provisionArgs []string) *Configuration {
	provisionAction := &Action{
		Docs: []string{
			"This action installs the test image on DUT utilizing ",
			"the features of servo. DUT will be booted in recovery ",
			"mode. In some cases RO FW is not allowed to boot in ",
			"recovery mode with active PD, so we will change it to ",
			"sink-mode if required.",
		},
		ExecName: "cros_provision_actions_from_recovery_mode",
		ExecExtraArgs: []string{
			// "os_verion:",     <-- need to come from provisionArgs
			// "os_image_path:", <-- need to come from provisionArgs
			"run_android_install:true",
			"run_cros_install:false",
			"reset_tpm:true",
			"boot_timeout:150",
			"boot_interval:10",
			"boot_retry:1",
			"install_timeout:1200",
			"ignore_reboot_failure:true",
			"after_reboot_check:true",
			// Increase from 150 to 240 see b/389769971#comment3
			"after_reboot_timeout:240",
			"after_reboot_allow_use_servo_reset:true",
		},
		ExecTimeout: &durationpb.Duration{Seconds: 10000},
		RunControl:  RunControl_ALWAYS_RUN,
	}
	if len(provisionArgs) > 0 {
		provisionAction.ExecExtraArgs = append(provisionAction.ExecExtraArgs, provisionArgs...)
	}
	actions := crosRepairActions()
	// Add default actions for Android provisioning.
	actions["Provision AndroidOS from USB-key"] = provisionAction
	return &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanServo,
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOSBase: crosBasePlan(basePlanTypeAudit),
			PlanServo:    servoRepairPlan(),
			PlanCrOS: {
				CriticalActions: []string{
					"Mark as Android based",
					"Set CacheService address",
					"ADB Connect DUT",
					"Android is accessible",
					"Detect CacheService address",
					"Call servod to download provision image to USB-key",
					"Provision AndroidOS from USB-key",
					// Re-ping and reconnect as the device may have gone to sleep.
					"Wait to be pingable (long boot)",
					"ADB reconnect",
					"ADB set Android as always awake",
					"Remove REIMAGE_BY_USBKEY repair-request",
				},
				Actions: actions,
			},
		},
	}
}
