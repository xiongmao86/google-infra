// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package mockdata

import (
	omnilab_pubsub "go.chromium.org/infra/fleetconsole/omnilab/omnilab-pubsub"
)

var MockLabResource = &omnilab_pubsub.MonitoredRecord{
	// Timestamp: time.Date(2025, time.August, 7, 9, 22, 36, 88303000, time.UTC),
	HostEntry: &omnilab_pubsub.MonitoredEntry{
		Identifier: map[string]string{
			"host_name": "mt210-dm08.atl14.mtaas.google.com",
			"host_ip":   "10.11.56.159",
		},
		Attribute: []*omnilab_pubsub.Attribute{
			{
				Name:  "status",
				Value: "LAB_RUNNING",
			},
			{
				Name:  "lab_server_version",
				Value: "4.329.0",
			},
			{
				Name:  "device_config_mode",
				Value: "host",
			},
			{
				Name:  "lab_type",
				Value: "core",
			},
			{
				Name:  "dm_type",
				Value: "mtaas",
			},
			{
				Name:  "host_ip",
				Value: "10.11.56.159",
			},
			{
				Name:  "host_os",
				Value: "Linux",
			},
			{
				Name:  "host_os_version",
				Value: "5.16.0-3-amd64",
			},
			{
				Name:  "lab_location",
				Value: "atl14",
			},
			{
				Name:  "location_type",
				Value: "not_in_china",
			},
			{
				Name:  "total_mem",
				Value: "62.45GB",
			},
			{
				Name:  "java_version",
				Value: "21.0.7",
			},
			{
				Name:  "host_group",
				Value: "atc:ate-main-high-concurrency",
			},
			{
				Name:  "host_group",
				Value: "atc:ate-main",
			},
		},
	},
	DeviceEntry: []*omnilab_pubsub.MonitoredEntry{
		{
			Identifier: map[string]string{
				"device_id": "3413105H804WYC",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H804WYC",
				},
				{
					Name:  "control_id",
					Value: "3413105H804WYC",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H805Q6J",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H805Q6J",
				},
				{
					Name:  "control_id",
					Value: "3413105H805Q6J",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "R52T7013VWB",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "gts8uwifi",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a,armeabi-v7a,armeabi",
				},
				{
					Name:  "android_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "board",
					Value: "taro",
				},
				{
					Name:  "brand",
					Value: "samsung",
				},
				{
					Name:  "build_id",
					Value: "TP1A.220624.014",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "X900XXU2BVK4",
				},
				{
					Name:  "fingerprint",
					Value: "samsung/gts8uwifixx/gts8uwifi:13/TP1A.220624.014/X900XXU2BVK4:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "samsung",
				},
				{
					Name:  "product_model",
					Value: "SM-X900",
				},
				{
					Name:  "product",
					Value: "gts8uwifixx",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_OEM",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "gts8uwifixx",
				},
				{
					Name:  "model",
					Value: "sm-x900",
				},
				{
					Name:  "product_board",
					Value: "taro",
				},
				{
					Name:  "hardware",
					Value: "qcom",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "locale",
					Value: "en-us",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1848x2960",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "R52T7013VWB",
				},
				{
					Name:  "control_id",
					Value: "R52T7013VWB",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H805F99",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H805F99",
				},
				{
					Name:  "control_id",
					Value: "3413105H805F99",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "R52T700DALW",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "gts8uwifi",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a,armeabi-v7a,armeabi",
				},
				{
					Name:  "android_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "board",
					Value: "taro",
				},
				{
					Name:  "brand",
					Value: "samsung",
				},
				{
					Name:  "build_id",
					Value: "TP1A.220624.014",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "X900XXU2BVK4",
				},
				{
					Name:  "fingerprint",
					Value: "samsung/gts8uwifixx/gts8uwifi:13/TP1A.220624.014/X900XXU2BVK4:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "samsung",
				},
				{
					Name:  "product_model",
					Value: "SM-X900",
				},
				{
					Name:  "product",
					Value: "gts8uwifixx",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_OEM",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "gts8uwifixx",
				},
				{
					Name:  "model",
					Value: "sm-x900",
				},
				{
					Name:  "product_board",
					Value: "taro",
				},
				{
					Name:  "hardware",
					Value: "qcom",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "locale",
					Value: "en-us",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1848x2960",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "R52T700DALW",
				},
				{
					Name:  "control_id",
					Value: "R52T700DALW",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "R52T701FMKM",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "gts8uwifi",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a,armeabi-v7a,armeabi",
				},
				{
					Name:  "android_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "board",
					Value: "taro",
				},
				{
					Name:  "brand",
					Value: "samsung",
				},
				{
					Name:  "build_id",
					Value: "TP1A.220624.014",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "X900XXU2BVK4",
				},
				{
					Name:  "fingerprint",
					Value: "samsung/gts8uwifixx/gts8uwifi:13/TP1A.220624.014/X900XXU2BVK4:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "samsung",
				},
				{
					Name:  "product_model",
					Value: "SM-X900",
				},
				{
					Name:  "product",
					Value: "gts8uwifixx",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_OEM",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "gts8uwifixx",
				},
				{
					Name:  "model",
					Value: "sm-x900",
				},
				{
					Name:  "product_board",
					Value: "taro",
				},
				{
					Name:  "hardware",
					Value: "qcom",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "locale",
					Value: "en-us",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1848x2960",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "R52T701FMKM",
				},
				{
					Name:  "control_id",
					Value: "R52T701FMKM",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H8049FB",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H8049FB",
				},
				{
					Name:  "control_id",
					Value: "3413105H8049FB",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3410105H8048KH",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3410105H8048KH",
				},
				{
					Name:  "control_id",
					Value: "3410105H8048KH",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H80615X",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H80615X",
				},
				{
					Name:  "control_id",
					Value: "3413105H80615X",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H801VRC",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "tangorpro",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a",
				},
				{
					Name:  "android_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "board",
					Value: "tangorpro",
				},
				{
					Name:  "brand",
					Value: "google",
				},
				{
					Name:  "build_id",
					Value: "TQ3A.230705.001.B4",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "10255998",
				},
				{
					Name:  "fingerprint",
					Value: "google/tangorpro/tangorpro:13/TQ3A.230705.001.B4/10255998:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "Google",
				},
				{
					Name:  "product_model",
					Value: "Pixel Tablet",
				},
				{
					Name:  "product",
					Value: "tangorpro",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2023-07-05",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_GOOGLE",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "tangorpro",
				},
				{
					Name:  "model",
					Value: "pixel tablet",
				},
				{
					Name:  "product_board",
					Value: "tangorpro",
				},
				{
					Name:  "hardware",
					Value: "tangorpro",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1600x2560",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "3413105H801VRC",
				},
				{
					Name:  "control_id",
					Value: "3413105H801VRC",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "R52T7075C7N",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				{
					Name:  "driver",
					Value: "AndroidChopin",
				},
				{
					Name:  "driver",
					Value: "AndroidCopycatRemoteControlledMoblySnippetTest",
				},
				{
					Name:  "driver",
					Value: "AcidRemoteDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidForegroundServiceMessenger",
				},
				{
					Name:  "driver",
					Value: "AndroidGUnit",
				},
				{
					Name:  "driver",
					Value: "AndroidHawkeyeBaselineExperiment",
				},
				{
					Name:  "driver",
					Value: "AndroidInstrumentation",
				},
				{
					Name:  "driver",
					Value: "AndroidMarmosetDriver",
				},
				{
					Name:  "driver",
					Value: "AndroidMonkey",
				},
				{
					Name:  "driver",
					Value: "AndroidNativeBin",
				},
				{
					Name:  "driver",
					Value: "AndroidNuwa",
				},
				{
					Name:  "driver",
					Value: "AndroidRoboTest",
				},
				{
					Name:  "driver",
					Value: "AndroidUIAutomator",
				},
				{
					Name:  "driver",
					Value: "FlutterDriver",
				},
				{
					Name:  "driver",
					Value: "MoblyTest",
				},
				{
					Name:  "driver",
					Value: "ManekiTest",
				},
				{
					Name:  "driver",
					Value: "VegaTest",
				},
				{
					Name:  "driver",
					Value: "VinsonDriver",
				},
				{
					Name:  "driver",
					Value: "YtsTest",
				},
				{
					Name:  "driver",
					Value: "NoOpDriver",
				},
				{
					Name:  "decorator",
					Value: "AcuitiDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAccountDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAdbShellDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidAppVersionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBatteryStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidBugreportDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChopinDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidChromeWebViewInstallerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCleanAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidCrashMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDisableAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidDumpSysDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidExportStreamzDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePullerDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFilePusherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidForceInstallGmsCoreDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidFrameRenderDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidGmsCoreConfigDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticServerLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidHermeticWiredHttpProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppPopupHelperDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMultipleApksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidKillProcessDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLabTestSupportSettingsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLazyProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLocationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidLogCatDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidMartianProxyDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNetworkSimulationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidNuwaDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidOrientationDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPackageStatsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPerfettoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPermissionDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidPhoneskySelfUpdateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidRandomRotateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidResMonitorDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidScreenshotDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSdVideoDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSetPropDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStartAppsDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidStatsWakeLocksDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchLanguageDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSwitchUserDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidSystemHealthMemoryDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidTimeFDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidVRFramerateDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidWebviewBridgeDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiAndroidWebdriverPortForwardDecorator",
				},
				{
					Name:  "decorator",
					Value: "ManekiYouTubeLauncherDecorator",
				},
				{
					Name:  "decorator",
					Value: "MaskImageDecorator",
				},
				{
					Name:  "decorator",
					Value: "NoOpDecorator",
				},
				{
					Name:  "decorator",
					Value: "AndroidInstallMainlineModulesDecorator",
				},
				{
					Name:  "version",
					Value: "33",
				},
				{
					Name:  "machine_type",
					Value: "physical_device",
				},
				{
					Name:  "os",
					Value: "android",
				},
				{
					Name:  "pool",
					Value: "shared",
				},
				{
					Name:  "pool_name",
					Value: "DEFAULT",
				},
				{
					Name:  "api_level",
					Value: "33",
				},
				{
					Name:  "device",
					Value: "gts8uwifi",
				},
				{
					Name:  "abi",
					Value: "arm64-v8a",
				},
				{
					Name:  "abilist",
					Value: "arm64-v8a,armeabi-v7a,armeabi",
				},
				{
					Name:  "android_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "board",
					Value: "taro",
				},
				{
					Name:  "brand",
					Value: "samsung",
				},
				{
					Name:  "build_id",
					Value: "TP1A.220624.014",
				},
				{
					Name:  "build_tags",
					Value: "release-keys",
				},
				{
					Name:  "build_type",
					Value: "user",
				},
				{
					Name:  "build_version_incremental",
					Value: "X900XXU2BVK4",
				},
				{
					Name:  "fingerprint",
					Value: "samsung/gts8uwifixx/gts8uwifi:13/TP1A.220624.014/X900XXU2BVK4:user/release-keys",
				},
				{
					Name:  "manufacturer",
					Value: "samsung",
				},
				{
					Name:  "product_model",
					Value: "SM-X900",
				},
				{
					Name:  "product",
					Value: "gts8uwifixx",
				},
				{
					Name:  "release_version",
					Value: "13",
				},
				{
					Name:  "software_version",
					Value: "13",
				},
				{
					Name:  "veritymode",
					Value: "enforcing",
				},
				{
					Name:  "vendor_security_level",
					Value: "2022-11-01",
				},
				{
					Name:  "rio_product",
					Value: "PHYSICAL_DEVICE_HOURS_API_OEM",
				},
				{
					Name:  "widevine_security_level",
					Value: "L1",
				},
				{
					Name:  "gms_version",
					Value: "252635029",
				},
				{
					Name:  "usb_accessory_mode",
					Value: "true",
				},
				{
					Name:  "sim_card_info",
					Value: "NO_SIM",
				},
				{
					Name:  "sim_network_operator",
					Value: "UNKNOWN",
				},
				{
					Name:  "lab_supports_container",
					Value: "true",
				},
				{
					Name:  "lab_supports_sandbox",
					Value: "false",
				},
				{
					Name:  "device_supports_container",
					Value: "true",
				},
				{
					Name:  "device_supports_sandbox",
					Value: "true",
				},
				{
					Name:  "supports_gmscore",
					Value: "true",
				},
				{
					Name:  "internet",
					Value: "true",
				},
				{
					Name:  "type",
					Value: "gts8uwifixx",
				},
				{
					Name:  "model",
					Value: "sm-x900",
				},
				{
					Name:  "product_board",
					Value: "taro",
				},
				{
					Name:  "hardware",
					Value: "qcom",
				},
				{
					Name:  "sign",
					Value: "release-keys",
				},
				{
					Name:  "screen_density",
					Value: "320",
				},
				{
					Name:  "locale",
					Value: "en-us",
				},
				{
					Name:  "characteristics",
					Value: "tablet",
				},
				{
					Name:  "sdk_version",
					Value: "33",
				},
				{
					Name:  "preview_sdk_version",
					Value: "0",
				},
				{
					Name:  "software_version_major",
					Value: "13",
				},
				{
					Name:  "release_version_major",
					Value: "13",
				},
				{
					Name:  "screen_size",
					Value: "1848x2960",
				},
				{
					Name:  "battery_level",
					Value: "100",
				},
				{
					Name:  "battery_status",
					Value: "ok",
				},
				{
					Name:  "battery_temperature",
					Value: "25",
				},
				{
					Name:  "svelte_device",
					Value: "false",
				},
				{
					Name:  "internal_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_internal_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "external_storage_status",
					Value: "ok",
				},
				{
					Name:  "free_external_storage_percentage",
					Value: "90.00%",
				},
				{
					Name:  "writable_external_storage",
					Value: "/sdcard",
				},
				{
					Name:  "rooted",
					Value: "false",
				},
				{
					Name:  "lab_location",
					Value: "atl14",
				},
				{
					Name:  "communication_type",
					Value: "ADB",
				},
				{
					Name:  "uuid",
					Value: "R52T7075C7N",
				},
				{
					Name:  "control_id",
					Value: "R52T7075C7N",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
		{
			Identifier: map[string]string{
				"device_id": "3413105H802HCF",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				{
					Name:  "run_target",
					Value: "oriole",
				},
				{
					Name:  "status",
					Value: "IDLE",
				},
				{
					Name:  "uuid",
					Value: "3413105H802HCF",
				},
				{
					Name:  "control_id",
					Value: "3413105H802HCF",
				},
				{
					Name:  "uuid_volatile",
					Value: "false",
				},
				{
					Name:  "host_name",
					Value: "mt210-dm08.atl14.mtaas.google.com",
				},
			},
		},
	},
}
