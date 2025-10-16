// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/cmd/cft/execution/cros-test/internal/device"
)

func TestCompanions(t *testing.T) {
	androidDUT := &labapi.Dut{
		Id: &labapi.Dut_Id{Value: "android1"},
		DutType: &labapi.Dut_Android_{
			Android: &labapi.Dut_Android{
				AssociatedHostname: &labapi.IpEndpoint{Address: "127.0.0.1", Port: 2224},
				DutModel:           &labapi.DutModel{BuildTarget: "XYZ", ModelName: "pixel6"},
				SerialNumber:       "ABC123",
			},
		},
	}
	chromeOSDUT := &labapi.Dut{
		Id: &labapi.Dut_Id{Value: "chromeos1"},
		DutType: &labapi.Dut_Chromeos{
			Chromeos: &labapi.Dut_ChromeOS{
				Ssh: &labapi.IpEndpoint{Address: "127.0.0.1", Port: 2223},
			},
		},
	}
	devices := []*api.CrosTestRequest_Device{
		{
			Dut: androidDUT,
		},
		{
			Dut: chromeOSDUT,
		},
	}

	expectedCompanions := []*device.DutInfo{
		{
			Addr:  "127.0.0.1:2223",
			Role:  "cd1",
			DUT:   chromeOSDUT,
			Phase: "PHASE_UNSPECIFIED",
			IP:    "127.0.0.1",
		},
	}
	expectedAndroids := []*device.AndroidInfo{
		{
			AssoicateAddr: "127.0.0.1:2224",
			Serial:        "ABC123",
			ModelName:     "pixel6",
			DUT:           androidDUT,
		},
	}

	companions, androids, err := Companions(devices)
	if err != nil {
		t.Error("Failed to call Companions: ", err)
	}

	if diff := cmp.Diff(companions, expectedCompanions,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected compainons (-got +want):\n%s", diff)
	}
	if diff := cmp.Diff(androids, expectedAndroids,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected androids (-got +want):\n%s", diff)
	}

}

var moblyResultYaml string = `
---
Requested Tests:
- test_hello
- test_multidevice
Type: TestNameList
...
---
Begin Time: 1726178525229
Details: null
End Time: 1726178525573
Extra Errors: {}
Extras: null
Parent: null
Result: PASS
Retry Parent: null
Signature: test_hello-1726178525229
Stacktrace: null
Termination Signal Type: null
Test Class: MultiDeviceTest
Test Name: test_hello
Type: Record
UID: null
...
---
Begin Time: 1726178525574
Details: null
End Time: 1726178525575
Extra Errors: {}
Extras: null
Parent: null
Result: PASS
Retry Parent: null
Signature: test_multidevice-1726178525574
Stacktrace: null
Termination Signal Type: null
Test Class: MultiDeviceTest
Test Name: test_multidevice
Type: Record
UID: null
...
---
Controller Info:
-   build_info:
        build_characteristics: desktop,device
        build_fingerprint: google/cf_x86_64_al/vsoc_x86_64_only:VanillaIceCream/MAIN.46f9824a/12360107:userdebug/dev-keys
        build_id: MAIN.46f9824a
        build_product: vsoc_x86_64_only
        build_type: userdebug
        build_version_codename: VanillaIceCream
        build_version_incremental: '12360107'
        build_version_sdk: '35'
        debuggable: '1'
        hardware: cutf_cvm
        product_name: cf_x86_64_al
    model: cf_x86_64_al
    serial: 127.0.0.1:38513
    user_added_info: {}
-   build_info:
        build_characteristics: desktop,device
        build_fingerprint: google/cf_x86_64_al/vsoc_x86_64_only:VanillaIceCream/MAIN.29688522/12359532:userdebug/dev-keys
        build_id: MAIN.29688522
        build_product: vsoc_x86_64_only
        build_type: userdebug
        build_version_codename: VanillaIceCream
        build_version_incremental: '12359532'
        build_version_sdk: '35'
        debuggable: '1'
        hardware: cutf_cvm
        product_name: cf_x86_64_al
    model: cf_x86_64_al
    serial: 127.0.0.1:34511
    user_added_info: {}
Controller Name: AndroidDevice
Test Class: MultiDeviceTest
Timestamp: 1726178525.5891118
Type: ControllerInfo
...
---
Error: 0
Executed: 2
Failed: 0
Passed: 2
Requested: 2
Skipped: 0
Type: Summary
...
`

func TestTranslateMoblyResults(t *testing.T) {
	trendyTeamID := "12345678"
	startTime1 := time.UnixMilli(1726178525229)
	endTime1 := time.UnixMilli(1726178525573)
	duration1 := endTime1.Sub(startTime1)
	startTimeProto1 := timestamppb.New(startTime1)

	startTime2 := time.UnixMilli(1726178525574)
	endTime2 := time.UnixMilli(1726178525575)
	startTimeProto2 := timestamppb.New(startTime2)
	duration2 := endTime2.Sub(startTime2)
	resultsRootDir := "resultsRootDir"
	extraInfo := map[string]string{
		"module_name":    "MultiDeviceTest2",
		"trendy_team_id": trendyTeamID,
	}
	expectedAllTestCases := []*api.TestCaseResult{
		{
			TestCaseId: &api.TestCase_Id{Value: "MultiDeviceTest.test_hello"},
			ResultDirPath: &_go.StoragePath{
				HostType: _go.StoragePath_LOCAL,
				Path:     resultsRootDir,
			},
			Verdict: &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Mobly_{
					Mobly: &api.TestHarness_Mobly{},
				},
			},
			StartTime: startTimeProto1,
			Duration:  durationpb.New(duration1),
			Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
			TestCaseMetadata: &api.TestCaseMetadata{
				TestCase: &api.TestCase{
					Id:   &api.TestCase_Id{Value: "MultiDeviceTest.test_hello"},
					Name: "MultiDeviceTest.test_hello",
				},
				TestCaseExec: &api.TestCaseExec{
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
		{
			TestCaseId: &api.TestCase_Id{Value: "MultiDeviceTest.test_multidevice"},
			ResultDirPath: &_go.StoragePath{
				HostType: _go.StoragePath_LOCAL,
				Path:     resultsRootDir,
			},
			Verdict: &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Mobly_{
					Mobly: &api.TestHarness_Mobly{},
				},
			},
			StartTime: startTimeProto2,
			Duration:  durationpb.New(duration2),
			Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
			TestCaseMetadata: &api.TestCaseMetadata{
				TestCase: &api.TestCase{
					Id:   &api.TestCase_Id{Value: "MultiDeviceTest.test_multidevice"},
					Name: "MultiDeviceTest.test_multidevice",
				},
				TestCaseExec: &api.TestCaseExec{
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
	}
	expectedGivenTestCases := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "MultiDeviceTest2",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "MultiDeviceTest.test_hello"},
					Verdict:    &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
					StartTime: startTimeProto1,
					Duration:  durationpb.New(duration1),
					Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
					TestCaseMetadata: &api.TestCaseMetadata{
						TestCase: &api.TestCase{
							Id:   &api.TestCase_Id{Value: "MultiDeviceTest.test_hello"},
							Name: "MultiDeviceTest.test_hello",
						},
						TestCaseExec: &api.TestCaseExec{
							TestHarness: &api.TestHarness{
								TestHarnessType: &api.TestHarness_Mobly_{
									Mobly: &api.TestHarness_Mobly{},
								},
							},
						},
					},
				},
				{
					TestCaseId: &api.TestCase_Id{Value: "MultiDeviceTest.test_multidevice"},
					Verdict:    &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
					StartTime: startTimeProto2,
					Duration:  durationpb.New(duration2),
					Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
					TestCaseMetadata: &api.TestCaseMetadata{
						TestCase: &api.TestCase{
							Id:   &api.TestCase_Id{Value: "MultiDeviceTest.test_multidevice"},
							Name: "MultiDeviceTest.test_multidevice",
						},
						TestCaseExec: &api.TestCaseExec{
							TestHarness: &api.TestHarness{
								TestHarnessType: &api.TestHarness_Mobly_{
									Mobly: &api.TestHarness_Mobly{},
								},
							},
						},
					},
				},
			},
		},
	}

	gotAllTestCases, gotGivenTestCases, err := TranslateMoblyResults([]byte(moblyResultYaml), resultsRootDir, extraInfo)
	if err != nil {
		t.Errorf("Cannot translate mobly result: %s", err)
	}

	if diff := cmp.Diff(gotAllTestCases, expectedAllTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for allTestCases (-got +want):\n%s", diff)
	}

	if diff := cmp.Diff(gotGivenTestCases, expectedGivenTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for givenTestCases (-got +want):\n%s", diff)
	}
}

var moblyErrorResultYaml = `
---
Requested Tests:
- test_wifi_with_wpa2_tkip
Type: TestNameList
...
---
Begin Time: 1755575575597
Details: Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.
End Time: 1755575608192
Extra Errors: {}
Extras: null
Parent: null
Result: ERROR
Retry Parent: null
Signature: test_wifi_with_wpa2_tkip-1755575575597
Stacktrace: "Traceback (most recent call last):\n"
Termination Signal Type: AndroidWiFiError
Test Class: SimpleConnectTest_Unstable
Test Name: test_wifi_with_wpa2_tkip
Type: Record
UID: null
...
---
Controller Info:
-   arch: mipsel_24kc
    build_profile: ubnt_unifi-6-lite
    build_time: '2025-08-11T06:54:53.752151879Z'
    custom_image_name: standard-0.0.1
    description: OpenWrt 24.10.0 r28427-6df0e3d02a
    device_name: Ubiquiti UniFi 6 Lite
    image_type: OpenWrt
    image_uuid: a2c91eeb-b0fe-44b6-b6a8-98989ae035c2
    release: 24.10.0
    revision: r28427-6df0e3d02a
    router_features: WIFI_ROUTER_FEATURE_IEEE_802_11_B,WIFI_ROUTER_FEATURE_IEEE_802_11_G,WIFI_ROUTER_FEATURE_IEEE_802_11_N,WIFI_ROUTER_FEATURE_IEEE_802_11_A,WIFI_ROUTER_FEATURE_IEEE_802_11_AC,WIFI_ROUTER_FEATURE_DOUBLE_BRIDGE_OVER_VETH,WIFI_ROUTER_FEATURE_IEEE_802_11_AX,WIFI_ROUTER_FEATURE_SAE_EXT_KEY,WIFI_ROUTER_FEATURE_GCMP,WIFI_ROUTER_FEATURE_NOT_U6PLUS_ROUTER
    serial: chromeos15-row15-rack5-host5-router:22
    taints: no-all
    target: ramips/mt7621
-   arch: mipsel_24kc
    build_profile: ubnt_unifi-6-lite
    build_time: '2025-08-11T06:54:53.752151879Z'
    custom_image_name: standard-0.0.1
    description: OpenWrt 24.10.0 r28427-6df0e3d02a
    device_name: Ubiquiti UniFi 6 Lite
    image_type: OpenWrt
    image_uuid: a2c91eeb-b0fe-44b6-b6a8-98989ae035c2
    release: 24.10.0
    revision: r28427-6df0e3d02a
    router_features: WIFI_ROUTER_FEATURE_IEEE_802_11_B,WIFI_ROUTER_FEATURE_IEEE_802_11_G,WIFI_ROUTER_FEATURE_IEEE_802_11_N,WIFI_ROUTER_FEATURE_IEEE_802_11_A,WIFI_ROUTER_FEATURE_IEEE_802_11_AC,WIFI_ROUTER_FEATURE_DOUBLE_BRIDGE_OVER_VETH,WIFI_ROUTER_FEATURE_IEEE_802_11_AX,WIFI_ROUTER_FEATURE_SAE_EXT_KEY,WIFI_ROUTER_FEATURE_GCMP,WIFI_ROUTER_FEATURE_NOT_U6PLUS_ROUTER
    serial: chromeos15-row15-rack5-host5-pcap:22
    taints: no-all
    target: ramips/mt7621
Controller Name: OpenWrtDevice
Test Class: SimpleConnectTest_Unstable
Timestamp: 1755575663.0223315
Type: ControllerInfo
...
---
Controller Info:
-   build_info:
        build_characteristics: desktop
        build_fingerprint: google/corsola/corsola:Baklava/MAIN/13952415:userdebug/dev-keys
        build_id: MAIN
        build_product: corsola
        build_type: userdebug
        build_version_codename: Baklava
        build_version_incremental: '13952415'
        build_version_sdk: '36'
        build_version_sdk_full: '36.1'
        debuggable: '1'
        hardware: android-desktop
        product_name: corsola
    model: corsola
    serial: chromeos15-row15-rack5-host5:5555
    user_added_info:
        role: source_device
Controller Name: AndroidDevice
Test Class: SimpleConnectTest_Unstable
Timestamp: 1755575663.0291414
Type: ControllerInfo
...
---
Error: 1
Executed: 1
Failed: 0
Passed: 0
Requested: 1
Skipped: 0
Type: Summary
...
`

func TestTranslateMoblyResults_EmptyModuleName(t *testing.T) {
	trendyTeamID := "12345678"
	resultsRootDir := "test_results"
	startTime := time.UnixMilli(1755575575597)
	endTime := time.UnixMilli(1755575608192)
	duration := endTime.Sub(startTime)
	protoStartTime := timestamppb.New(startTime)
	expectedStackTrace := "Traceback (most recent call last):\n"
	extraInfo := map[string]string{
		"trendy_team_id": trendyTeamID,
	}
	expectedAllTestCases := []*api.TestCaseResult{
		{
			TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
			ResultDirPath: &_go.StoragePath{
				HostType: _go.StoragePath_LOCAL,
				Path:     resultsRootDir,
			},
			Verdict: &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
			Reason:  "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
			Errors: []*api.TestCaseResult_Error{
				{
					Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					StackTrace: expectedStackTrace,
				},
			},
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Mobly_{
					Mobly: &api.TestHarness_Mobly{},
				},
			},
			StartTime: protoStartTime,
			Duration:  durationpb.New(duration),
			Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
			TestCaseMetadata: &api.TestCaseMetadata{
				TestCase: &api.TestCase{
					Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
				},
				TestCaseExec: &api.TestCaseExec{
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
	}
	expectedGivenTestCases := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "SimpleConnectTest_Unstable",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Verdict:    &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
					Reason:     "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					Errors: []*api.TestCaseResult_Error{
						{
							Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
							StackTrace: expectedStackTrace,
						},
					},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
					StartTime: protoStartTime,
					Duration:  durationpb.New(duration),
					Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
					TestCaseMetadata: &api.TestCaseMetadata{
						TestCase: &api.TestCase{
							Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
							Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
						},
						TestCaseExec: &api.TestCaseExec{
							TestHarness: &api.TestHarness{
								TestHarnessType: &api.TestHarness_Mobly_{
									Mobly: &api.TestHarness_Mobly{},
								},
							},
						},
					},
				},
			},
		},
	}
	gotAllTestCases, gotGivenTestCases, err := TranslateMoblyResults([]byte(moblyErrorResultYaml), resultsRootDir, extraInfo)
	if err != nil {
		t.Errorf("Cannot translate mobly result: %s", err)
	}

	if diff := cmp.Diff(gotAllTestCases, expectedAllTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for allTestCases (-got +want):\n%s", diff)
	}

	if diff := cmp.Diff(gotGivenTestCases, expectedGivenTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for givenTestCases (-got +want):\n%s", diff)
	}
}

func TestTranslateMoblyResults_ErrorCase(t *testing.T) {
	trendyTeamID := "12345678"
	resultsRootDir := "test_results"
	startTime := time.UnixMilli(1755575575597)
	endTime := time.UnixMilli(1755575608192)
	duration := endTime.Sub(startTime)
	protoStartTime := timestamppb.New(startTime)
	extraInfo := map[string]string{
		"module_name":    "SimpleConnectTest",
		"trendy_team_id": trendyTeamID,
	}
	expectedStackTrace := "Traceback (most recent call last):\n"
	expectedAllTestCases := []*api.TestCaseResult{
		{
			TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
			ResultDirPath: &_go.StoragePath{
				HostType: _go.StoragePath_LOCAL,
				Path:     resultsRootDir,
			},
			Verdict: &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
			Reason:  "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
			Errors: []*api.TestCaseResult_Error{
				{
					Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					StackTrace: expectedStackTrace,
				},
			},
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Mobly_{
					Mobly: &api.TestHarness_Mobly{},
				},
			},
			StartTime: protoStartTime,
			Duration:  durationpb.New(duration),
			Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
			TestCaseMetadata: &api.TestCaseMetadata{
				TestCase: &api.TestCase{
					Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
				},
				TestCaseExec: &api.TestCaseExec{
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
	}
	expectedGivenTestCases := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "SimpleConnectTest",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Verdict:    &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
					Reason:     "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					Errors: []*api.TestCaseResult_Error{
						{
							Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
							StackTrace: expectedStackTrace,
						},
					},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
					StartTime: protoStartTime,
					Duration:  durationpb.New(duration),
					Tags:      []*api.TestCase_Tag{{Value: fmt.Sprintf("trendy_team_id:%s", trendyTeamID)}},
					TestCaseMetadata: &api.TestCaseMetadata{
						TestCase: &api.TestCase{
							Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
							Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
						},
						TestCaseExec: &api.TestCaseExec{
							TestHarness: &api.TestHarness{
								TestHarnessType: &api.TestHarness_Mobly_{
									Mobly: &api.TestHarness_Mobly{},
								},
							},
						},
					},
				},
			},
		},
	}
	gotAllTestCases, gotGivenTestCases, err := TranslateMoblyResults([]byte(moblyErrorResultYaml), resultsRootDir, extraInfo)
	if err != nil {
		t.Errorf("Cannot translate mobly result: %s", err)
	}

	if diff := cmp.Diff(gotAllTestCases, expectedAllTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for allTestCases (-got +want):\n%s", diff)
	}

	if diff := cmp.Diff(gotGivenTestCases, expectedGivenTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for givenTestCases (-got +want):\n%s", diff)
	}
}

func TestTranslateMoblyResults_EmptyExtraInfo(t *testing.T) {
	resultsRootDir := "test_results"
	startTime := time.UnixMilli(1755575575597)
	endTime := time.UnixMilli(1755575608192)
	duration := endTime.Sub(startTime)
	protoStartTime := timestamppb.New(startTime)
	expectedStackTrace := "Traceback (most recent call last):\n"
	extraInfo := map[string]string{}
	expectedAllTestCases := []*api.TestCaseResult{
		{
			TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
			ResultDirPath: &_go.StoragePath{
				HostType: _go.StoragePath_LOCAL,
				Path:     resultsRootDir,
			},
			Verdict: &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
			Reason:  "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
			Errors: []*api.TestCaseResult_Error{
				{
					Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					StackTrace: expectedStackTrace,
				},
			},
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Mobly_{
					Mobly: &api.TestHarness_Mobly{},
				},
			},
			StartTime: protoStartTime,
			Duration:  durationpb.New(duration),
			TestCaseMetadata: &api.TestCaseMetadata{
				TestCase: &api.TestCase{
					Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
				},
				TestCaseExec: &api.TestCaseExec{
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
	}
	expectedGivenTestCases := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "SimpleConnectTest_Unstable",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
					Verdict:    &api.TestCaseResult_Fail_{Fail: &api.TestCaseResult_Fail{}},
					Reason:     "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
					Errors: []*api.TestCaseResult_Error{
						{
							Message:    "Failed to connect to the 'OpenWRT-5G-ue8o1' within 20 seconds.",
							StackTrace: expectedStackTrace,
						},
					},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
					StartTime: protoStartTime,
					Duration:  durationpb.New(duration),
					TestCaseMetadata: &api.TestCaseMetadata{
						TestCase: &api.TestCase{
							Id:   &api.TestCase_Id{Value: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip"},
							Name: "SimpleConnectTest_Unstable.test_wifi_with_wpa2_tkip",
						},
						TestCaseExec: &api.TestCaseExec{
							TestHarness: &api.TestHarness{
								TestHarnessType: &api.TestHarness_Mobly_{
									Mobly: &api.TestHarness_Mobly{},
								},
							},
						},
					},
				},
			},
		},
	}
	gotAllTestCases, gotGivenTestCases, err := TranslateMoblyResults([]byte(moblyErrorResultYaml), resultsRootDir, extraInfo)
	if err != nil {
		t.Errorf("Cannot translate mobly result: %s", err)
	}

	if diff := cmp.Diff(gotAllTestCases, expectedAllTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for allTestCases (-got +want):\n%s", diff)
	}

	if diff := cmp.Diff(gotGivenTestCases, expectedGivenTestCases,
		cmp.Comparer(proto.Equal)); diff != "" {
		t.Errorf("Got unexpected mobly result for givenTestCases (-got +want):\n%s", diff)
	}
}
