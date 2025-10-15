// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
// Package service provides the API handlers for ants publish.
package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/googleapi"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	storage_path "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/metadata"
	"go.chromium.org/chromiumos/config/go/test/artifact"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	androidlib "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	mock_androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api/mocks"
	atp "go.chromium.org/infra/cros/cmd/common_lib/ants/androidbuildinternal/v3"
)

func TestAntsStatus(t *testing.T) {
	testCases := []struct {
		name   string
		result *api.TestCaseResult
		want   string
	}{
		{
			name:   "pass",
			result: &api.TestCaseResult{Verdict: &api.TestCaseResult_Pass_{}},
			want:   "pass",
		},
		{
			name:   "fail",
			result: &api.TestCaseResult{Verdict: &api.TestCaseResult_Fail_{}},
			want:   "fail",
		},
		{
			name: "assumptionFailure",
			result: &api.TestCaseResult{
				Verdict: &api.TestCaseResult_Pass_{},
				Errors: []*api.TestCaseResult_Error{
					{Message: "err"},
				},
			},
			want: "assumptionFailure",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := antsTestStatus(tc.result)
			t.Log(tc.result)
			t.Log(tc.result.GetVerdict())
			if got != tc.want {
				t.Errorf("TestAntsStatus: got %v want %v", got, tc.want)
			}
		})
	}
}

func TestRemoveModulePrefix(t *testing.T) {
	testCases := []struct {
		name       string
		moduleName string
		wantName   string
	}{
		{
			name:       "cts",
			moduleName: "tradefed.cts.abc.def",
			wantName:   "abc.def",
		},
		{
			name:       "dts",
			moduleName: "tradefed.dts.abc.def",
			wantName:   "abc.def",
		},
		{
			name:       "noPrefix",
			moduleName: "abc.def",
			wantName:   "abc.def",
		},
	}
	aps := &AntsPublishService{}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := aps.removeModulePrefix(tc.moduleName)
			if got != tc.wantName {
				t.Errorf("Unexpected diff: want(%s) got(%s)", tc.wantName, got)
			}
		})
	}
}

func TestValidateAntsPublishRequest(t *testing.T) {
	defaultResult := &api.TestCaseResult{TestCaseId: &api.TestCase_Id{Value: "test"}}
	testCases := []struct {
		name    string
		request *metadata.PublishAntsMetadata
		gtr     *api.CrosTestResponse_GivenTestResult
		wantErr bool
	}{
		{
			name: "missingInvocation",
			request: &metadata.PublishAntsMetadata{
				ParentWorkUnitId: "WU1",
				AccountId:        "1",
			},
			wantErr: true,
		},
		{
			name: "missingParentWU",
			request: &metadata.PublishAntsMetadata{
				AntsInvocationId: "I1234",
				AccountId:        "1",
			},
			wantErr: true,
		},
		{
			name: "missingAccountID",
			request: &metadata.PublishAntsMetadata{
				ParentWorkUnitId: "WU1",
				AntsInvocationId: "I1234",
			},
			wantErr: false,
		},
		{
			name: "givenResult",
			request: &metadata.PublishAntsMetadata{
				ParentWorkUnitId: "WU1",
				AntsInvocationId: "I1234",
				AccountId:        "1",
			},
			gtr: &api.CrosTestResponse_GivenTestResult{
				ParentTest:           "parent",
				ChildTestCaseResults: []*api.TestCaseResult{defaultResult},
			},
		},
		{
			name: "missingResults",
			request: &metadata.PublishAntsMetadata{
				ParentWorkUnitId: "WU1",
				AntsInvocationId: "I1234",
				AccountId:        "1",
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			metadata := &anypb.Any{}
			err := metadata.MarshalFrom(tc.request)
			if err != nil {
				t.Error(err)
			}
			req := &api.PublishRequest{
				ArtifactDirPath: &storage_path.StoragePath{Path: "gs://test", HostType: storage_path.StoragePath_LOCAL},
				Metadata:        metadata,
				TestResponse: &api.CrosTestResponse{
					GivenTestResults: []*api.CrosTestResponse_GivenTestResult{tc.gtr},
				},
			}
			gotErr := validateAntsPublishRequest(req)
			if (tc.wantErr && gotErr == nil) || (gotErr != nil && !tc.wantErr) {
				t.Errorf("Unexpected error. want: %v, got %v", tc.wantErr, gotErr)
			}
		})
	}
}

func TestArtifactMetadata(t *testing.T) {
	const (
		testResultID = "TID_123"
		workUnitID   = "WUID_456"
		noMatch      = "NO_MATCH"
	)

	testCases := []struct {
		name      string
		path      string
		inputTID  string
		inputWUID string
		wantPath  string
		wantTypes []string
		wantTID   string
		wantWUID  string
	}{
		{
			name:      "log_with_IDs",
			path:      "cros-publish-1234/log.txt",
			inputTID:  testResultID,
			inputWUID: workUnitID,
			wantPath:  "cros-publish-1234_log.txt",
			wantTypes: []string{"text/plain"},
			wantTID:   testResultID,
			wantWUID:  workUnitID,
		},
		{
			name:      "xml_with_IDs",
			path:      "test/tf/result.xml",
			inputTID:  testResultID,
			inputWUID: workUnitID,
			wantPath:  "test/tf/result.xml",
			wantTypes: []string{"text/xml"},
			wantTID:   testResultID,
			wantWUID:  workUnitID,
		},
		{
			name:      "no_IDs_defaults_to_parent",
			path:      "foo.perfetto-trace",
			inputTID:  "",
			inputWUID: "",
			wantPath:  "foo.perfetto-trace",
			wantTypes: []string{"application/octet-stream"},
			wantTID:   "",
			wantWUID:  "WU1",
		},
		{
			name:      "no_match_fallback",
			path:      "abc/foo.tar.gz",
			inputTID:  noMatch,
			inputWUID: workUnitID,
			wantPath:  "abc/foo.tar.gz",
			wantTypes: []string{"application/gzip"},
			wantTID:   "", // NO_MATCH should result in empty/default TID
			wantWUID:  workUnitID,
		},
		{
			name:      "no_match_no_work_unit",
			path:      "def/file.txt",
			inputTID:  noMatch,
			inputWUID: noMatch,
			wantPath:  "def/file.txt",
			wantTypes: []string{"text/plain"},
			wantTID:   "",
			wantWUID:  "WU1", // Should fall back to ParentWorkUnitId
		},
	}
	aps := &AntsPublishService{
		metadata: &metadata.PublishAntsMetadata{
			AntsInvocationId: "I123",
			ParentWorkUnitId: "WU1",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := aps.artifactMetadata(tc.path, tc.inputTID, tc.inputWUID)
			if got.Name != tc.wantPath {
				t.Errorf("Unexpected name. want %s got %s", tc.wantPath, got.Name)
			}
			if !slices.Contains(tc.wantTypes, got.ContentType) {
				t.Errorf("Unexpected content type. want %s got %s", tc.wantTypes, got.ContentType)
			}

			if got.TestResultId != tc.wantTID {
				t.Errorf("Unexpected TestResultId. want %s got %s", tc.wantTID, got.TestResultId)
			}

			if got.WorkUnitId != tc.wantWUID {
				t.Errorf("Unexpected WorkUnitId. want %s got %s", tc.wantWUID, got.WorkUnitId)
			}
		})
	}
}

func TestArtifactType(t *testing.T) {
	testCases := []struct {
		name     string
		path     string
		wantType string
	}{
		{
			name:     "logcat",
			path:     "device_logcat_setup_satlab-0wgatfqi22088039.txt",
			wantType: "logcat",
		},
		{
			name:     "adblog",
			path:     "host_adb_log-0wgatfqi22088039.txt",
			wantType: "adb log",
		},
		{
			name:     "hostlog",
			path:     "end_host_log-0wgatfqi22088039.txt",
			wantType: "host log",
		},
		{
			name:     "perfetto",
			path:     "invocation-tract_perfetto-trace.gz",
			wantType: "perfetto",
		},
		{
			name:     "xml",
			path:     "tf_result.xml.gz",
			wantType: "xml",
		},
		{
			name:     "javaCoverage",
			path:     "abc.ec",
			wantType: "COVERAGE",
		},
		{
			name:     "nativeCoverage",
			path:     "foo.profdata",
			wantType: "CLANG_COVERAGE",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotType := artifactType(tc.path)
			if gotType != tc.wantType {
				t.Errorf("Unexpected artifact type. want %s got %s", tc.wantType, gotType)
			}
		})
	}
}

// ** NOTE: You will need to create a dummy file at "testdata/testfile.txt"
// or mock the os.Open call for this test to pass in reality. **

func TestUploadArtifact(t *testing.T) {
	// Setup common context and controller
	// parentCtx := context.Background()
	// // The provided function 'uploadArtifact' doesn't use the context directly, but we pass it for completeness.
	// ctx, cancel := context.WithCancel(parentCtx)
	// defer cancel()

	mockCtl := gomock.NewController(t)
	defer mockCtl.Finish()
	mockTASService := mock_androidapi.NewMockTestArtifactsService(mockCtl)

	// Define a dummy path for the artifact (must exist or os.Open will fail)
	const testPath = "testdata/testfile.txt"
	const invID = "I123"
	const trID = "TR456"
	const wuID = "WU789"

	// The expected return value from the mocked service call
	expectedMetadata := &atp.BuildArtifactMetadata{
		Name: "testfile.txt",
	}

	// Setup the service under test
	aps := &AntsPublishService{
		metadata: &metadata.PublishAntsMetadata{AntsInvocationId: invID, ParentWorkUnitId: "PARENT_WU"},
		service:  &androidlib.Service{TestArtifactsService: mockTASService},
	}

	testCases := []struct {
		name         string
		path         string
		testResultID string
		workUnitID   string
		expectations func()
		wantErr      bool
	}{
		{
			name:         "successfulUpload",
			path:         testPath,
			testResultID: trID,
			workUnitID:   wuID,
			expectations: func() {
				// Expect the Update call with specific metadata name and the file content
				// We use gomock.Any() for the file and metadata as the exact structs are hard to compare
				mockTASService.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(expectedMetadata, nil).Times(1)
			},
			wantErr: false,
		},
		{
			name:         "fileOpenFails",
			path:         "nonExistentFile.txt", // This should cause os.Open to fail
			testResultID: trID,
			workUnitID:   wuID,
			expectations: func() {
				// No service call expected because os.Open fails first
			},
			wantErr: true,
		},
		// You could add a case for when mockTASService.Update returns an error
		// {
		//     name:         "serviceCallFails",
		//     path:         testPath,
		//     testResultID: trID,
		//     workUnitID:   wuID,
		//     expectations: func() {
		//         mockTASService.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("API error")).Times(1)
		//     },
		//     wantErr: true,
		// },
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mock expectations
			if tc.expectations != nil {
				tc.expectations()
			}

			// Run the function
			_, err := aps.uploadArtifact(tc.path, tc.testResultID, tc.workUnitID)

			// Check for expected error
			if (err != nil) != tc.wantErr {
				t.Errorf("uploadArtifact() error = %v, wantErr %v", err, tc.wantErr)
				return
			}
		})
	}
}

func TestTestProperties(t *testing.T) {
	trProps := []*atp.Property{
		{Name: "board", Value: "brya"},
		{Name: "model", Value: "mithrax"},
	}
	schedArgs := map[string]string{
		"suite":      "v2/al-tse-team/al_cts_depq_test_brya_redrix",
		"label-pool": "al-dev",
	}

	testCases := []struct {
		name                string
		dut                 *labapi.Dut
		invID               string
		accountID           string
		abiTag              *api.TestCase_Tag
		wantProps           []*atp.Property
		wantIdentifierProps []*atp.Property
	}{
		{
			name: "crosDut",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{
							BuildTarget: "brya",
							ModelName:   "mithrax",
						},
						Sku: "pujja_10G",
					},
				},
			},
			wantProps: []*atp.Property{
				{Name: luciInvPropName, Value: ""},
				{Name: "account_id", Value: "1"},
			},
			wantIdentifierProps: trProps,
		},
		{
			name: "crosDutWithResultTags",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{
							BuildTarget: "brya",
							ModelName:   "mithrax",
						},
						Sku: "pujja_10G",
					},
				},
			},
			abiTag: &api.TestCase_Tag{Value: "abi:x86"},
			wantProps: []*atp.Property{
				{Name: luciInvPropName, Value: ""},
				{Name: "account_id", Value: "1"},
			},
			wantIdentifierProps: trProps,
		},
		{
			name: "crosDutAndInv",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{
							BuildTarget: "brya",
							ModelName:   "mithrax",
						},
						Sku: "pujja_10G",
					},
				},
			},
			invID: "inv/12345678",
			wantProps: []*atp.Property{
				{Name: luciInvPropName, Value: "inv/12345678"},
				{Name: "account_id", Value: "1"},
			},
			wantIdentifierProps: trProps,
		},
		{
			name: "AndroidDut",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Android_{
					Android: &labapi.Dut_Android{
						DutModel: &labapi.DutModel{
							BuildTarget: "brya",
							ModelName:   "mithrax",
						},
					},
				},
			},
			wantProps: []*atp.Property{
				{Name: luciInvPropName, Value: ""},
				{Name: "account_id", Value: "1"},
			},
			wantIdentifierProps: trProps,
		},
		{
			name: "PartnerDut",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Android_{
					Android: &labapi.Dut_Android{
						DutModel: &labapi.DutModel{
							BuildTarget: "brya",
							ModelName:   "mithrax",
						},
					},
				},
			},
			accountID: "5",
			wantProps: []*atp.Property{
				{Name: luciInvPropName, Value: ""},
				{Name: "account_id", Value: "5"},
			},
			wantIdentifierProps: trProps,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			aps := &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{
					PrimaryExecutionInfo: &artifact.ExecutionInfo{
						DutInfo: &artifact.DutInfo{Dut: tc.dut},
					},
					SchedulingMetadata: &artifact.SchedulingMetadata{
						SchedulingArgs: schedArgs,
					},
				},
			}
			if tc.invID != "" {
				aps.metadata.LuciInvocationId = tc.invID
			}
			if tc.accountID != "" {
				aps.metadata.AccountId = tc.accountID
			}

			skuProp := &atp.Property{Name: "sku", Value: ""}
			if _, ok := tc.dut.GetDutType().(*labapi.Dut_Chromeos); ok {
				skuProp.Value = "pujja_10G"
			}

			result := &api.TestCaseResult{}
			if tc.abiTag != nil {
				result.Tags = []*api.TestCase_Tag{tc.abiTag}
				tc.wantIdentifierProps = append(tc.wantIdentifierProps, &atp.Property{Name: moduleAbiKeyName, Value: "x86"})
			}
			tc.wantIdentifierProps = append(tc.wantIdentifierProps, skuProp)
			tc.wantProps = append(tc.wantProps, tc.wantIdentifierProps...)
			for k, v := range schedArgs {
				tc.wantProps = append(tc.wantProps, &atp.Property{Name: k, Value: v})
			}

			gotProps, gotIdentifierProps, err := aps.testProperties(result)
			if err != nil {
				t.Errorf("error calling dut properties: %q", err)
			}

			sortFn := cmpopts.SortSlices(func(m1, m2 *atp.Property) bool { return m1.Name < m2.Name })
			if diff := cmp.Diff(tc.wantProps, gotProps, protocmp.Transform(), sortFn); diff != "" {
				t.Errorf("Unexpected properties diff: diff: %s", diff)
			}
			if diff := cmp.Diff(tc.wantIdentifierProps, gotIdentifierProps, protocmp.Transform(), sortFn); diff != "" {
				t.Errorf("Unexpected identifier properties diff: diff: %s", diff)
			}
		})
	}
}

func TestResultEntries(t *testing.T) {
	mockCtl := gomock.NewController(t)
	defer mockCtl.Finish()
	mockWU := mock_androidapi.NewMockWorkUnitService(mockCtl)
	parentWU := &atp.WorkUnit{Id: "WU1", Name: "Parent WU"}
	returnWUID := "WUTR123"

	moduleParameters := []*atp.Property{
		{Name: "board", Value: "brya"},
		{Name: "model", Value: "vell"},
		{Name: "sku", Value: "pujj_10G"},
	}
	moduleParametersWithAbi := append(slices.Clone(moduleParameters), &atp.Property{Name: moduleAbiKeyName, Value: "x86"})

	luciInvID := "inv/12345678"
	trProps := []*atp.Property{
		{Name: luciInvPropName, Value: luciInvID},
		{Name: "account_id", Value: "1"},
		{Name: "board", Value: "brya"},
		{Name: "model", Value: "vell"},
		{Name: "sku", Value: "pujj_10G"},
	}
	trPropsWithAbi := append(slices.Clone(trProps), &atp.Property{Name: moduleAbiKeyName, Value: "x86"})

	executionInfo := &artifact.ExecutionInfo{
		DutInfo: &artifact.DutInfo{
			Dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{BuildTarget: "brya", ModelName: "vell"},
						Sku:      "pujj_10G",
					},
				},
			},
		},
	}
	aps := &AntsPublishService{
		service: &androidlib.Service{
			WorkUnitService: mockWU,
		},
		metadata: &metadata.PublishAntsMetadata{
			PrimaryExecutionInfo: executionInfo,
			LuciInvocationId:     luciInvID,
		},
		testResultMap:     make(map[string]map[string][2]string),
		moduleWorkUnitMap: make(map[string]string),
	}
	buildInfo := &atp.BuildDescriptor{Branch: "git-main_cl_dev"}
	testCases := []struct {
		name        string
		wu          *atp.WorkUnit
		expectWU    *atp.WorkUnit
		results     []*api.TestCaseResult
		wantResults []*atp.TestResult
	}{
		{
			name: "crash",
			results: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "tradefed.cts.CtsWrapWrapNoDebugTestCases"},
					Verdict:    &api.TestCaseResult_Crash_{},
				},
			},
			wantResults: []*atp.TestResult{
				{
					TestIdentifier: &atp.TestIdentifier{
						Module:           parentWU.Name,
						ModuleParameters: moduleParameters,
						TestClass:        parentWU.Name,
						Method:           "tradefed.cts.CtsWrapWrapNoDebugTestCases",
					},
					TestStatus:       "testError",
					Properties:       trProps,
					WorkUnitId:       parentWU.Id,
					Timing:           &atp.Timing{},
					PrimaryBuildInfo: buildInfo,
				},
			},
		},
		{
			name: "skip",
			results: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "tradefed.cts.CtsWrapWrapNoDebugTestCases"},
					Verdict:    &api.TestCaseResult_Skip_{},
					Reason:     "skip reason",
				},
			},
			wantResults: []*atp.TestResult{
				{
					TestIdentifier: &atp.TestIdentifier{
						Module:           parentWU.Name,
						ModuleParameters: moduleParameters,
						TestClass:        parentWU.Name,
						Method:           "tradefed.cts.CtsWrapWrapNoDebugTestCases",
					},
					TestStatus:       "testSkipped",
					Properties:       trProps,
					WorkUnitId:       parentWU.Id,
					Timing:           &atp.Timing{},
					PrimaryBuildInfo: buildInfo,
					SkippedReason:    &atp.SkippedReason{ReasonMessage: "skip reason"},
				},
			},
		},
		{
			name: "Mobly_Pass",
			results: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "testclass.testmethod"},
					Verdict:    &api.TestCaseResult_Pass_{},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
			expectWU: &atp.WorkUnit{
				Name:       "testclass",
				ParentId:   parentWU.Id,
				Type:       "TF_TEST_RUN",
				Properties: trProps, ModuleInfo: &atp.ModuleInfo{
					Name:             "testclass",
					ModuleParameters: moduleParameters,
				},
				RunCount: 1,
			},
			wantResults: []*atp.TestResult{
				{
					TestIdentifier: &atp.TestIdentifier{
						Module:           parentWU.Name,
						ModuleParameters: moduleParameters,
						TestClass:        "testclass",
						Method:           "testmethod",
					},
					TestStatus:       "pass",
					Properties:       trProps,
					WorkUnitId:       returnWUID,
					Timing:           &atp.Timing{},
					PrimaryBuildInfo: buildInfo,
				},
			},
		},
		{
			name: "TF_Pass",
			results: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "testcase#test1a#test1b"},
					Verdict:    &api.TestCaseResult_Pass_{},
					StartTime:  &timestamppb.Timestamp{Seconds: 1733521299, Nanos: 52000000},
					Duration:   &durationpb.Duration{Seconds: 421},
					Tags:       []*api.TestCase_Tag{{Value: "abi:x86"}},
				},
				{
					TestCaseId: &api.TestCase_Id{Value: "testcase#testname2"},
					Verdict:    &api.TestCaseResult_Fail_{},
					Errors:     []*api.TestCaseResult_Error{{Message: "error", StackTrace: "error\n\tat TestClass(test.java:123)"}},
				},
			},
			expectWU: &atp.WorkUnit{
				Name:       "testcase",
				ParentId:   parentWU.Id,
				Type:       "TF_TEST_RUN",
				Properties: trProps,
				ModuleInfo: &atp.ModuleInfo{
					Name:             "testcase",
					ModuleParameters: moduleParameters,
				},
				RunCount: 1,
			},
			wantResults: []*atp.TestResult{
				{
					TestIdentifier: &atp.TestIdentifier{
						Module:           parentWU.Name,
						ModuleParameters: moduleParametersWithAbi,
						TestClass:        "testcase",
						Method:           "test1a#test1b",
					},
					TestStatus: "pass",
					Properties: trPropsWithAbi,
					WorkUnitId: returnWUID,
					Timing: &atp.Timing{
						CreationTimestamp: 1733521299052,
						CompleteTimestamp: 1733521720052,
					},
					PrimaryBuildInfo: buildInfo,
				},
				{
					TestIdentifier: &atp.TestIdentifier{
						Module:           parentWU.Name,
						ModuleParameters: moduleParameters,
						TestClass:        "testcase",
						Method:           "testname2",
					},
					TestStatus:       "fail",
					Properties:       trProps,
					WorkUnitId:       returnWUID,
					Timing:           &atp.Timing{},
					PrimaryBuildInfo: buildInfo,
					DebugInfo: &atp.DebugInfo{
						ErrorMessage: "error",
						Trace:        "error\n\tat TestClass(test.java:123)",
					},
				},
			},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.expectWU != nil {
				returnWU := &atp.WorkUnit{
					Name:         tc.expectWU.Name,
					Id:           returnWUID,
					ParentId:     tc.expectWU.ParentId,
					Properties:   tc.expectWU.Properties,
					ModuleInfo:   tc.expectWU.ModuleInfo,
					InvocationId: tc.expectWU.InvocationId,
					RunCount:     tc.expectWU.RunCount,
				}
				mockWU.EXPECT().Insert(ctx, tc.expectWU).Return(returnWU, nil)
			}
			gotEntries, gotToken, err := aps.resultEntries(ctx, parentWU, 0, tc.results, buildInfo)
			if err != nil {
				t.Errorf("Unexpected error: %q", err)
			}
			if gotToken != int64(len(tc.results)) {
				t.Errorf("Unexpected token: got %d, want %d", gotToken, len(tc.results))
			}

			for i, entry := range gotEntries {
				if diff := cmp.Diff(entry.TestResult, tc.wantResults[i], protocmp.Transform()); diff != "" {
					t.Errorf("%s", diff)
				}
			}
		})
	}
}

func TestUploadResults(t *testing.T) {
	invID := "I123"
	parentCtx := context.Background()
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	mockCtl := gomock.NewController(t)
	defer mockCtl.Finish()
	mockTRService := mock_androidapi.NewMockTestResultService(mockCtl)

	trResponse := &atp.TestResultBatchInsertResponse{
		InsertErrors: []*atp.BatchInsertError{
			{ErrorCode: 503, ErrorMessage: "err"},
		},
		ServerResponse: googleapi.ServerResponse{HTTPStatusCode: 503},
	}
	aps := &AntsPublishService{
		metadata: &metadata.PublishAntsMetadata{AntsInvocationId: invID},
		service:  &androidlib.Service{TestResultService: mockTRService},
	}
	testCases := []struct {
		name         string
		entries      []*atp.BatchInsertEntry
		chunkSize    int
		expectations func()
	}{
		{
			name: "evenChunks",
			entries: []*atp.BatchInsertEntry{
				{TestResult: &atp.TestResult{AttemptNumber: 1}},
				{TestResult: &atp.TestResult{AttemptNumber: 2}},
			},
			chunkSize: 1,
			expectations: func() {
				mockTRService.EXPECT().BatchInsert(ctx, invID, gomock.Any()).Return(trResponse, nil).Times(2)
			},
		},
		{
			name: "oddChunks",
			entries: []*atp.BatchInsertEntry{
				{TestResult: &atp.TestResult{AttemptNumber: 1}},
				{TestResult: &atp.TestResult{AttemptNumber: 2}},
				{TestResult: &atp.TestResult{AttemptNumber: 3}},
			},
			chunkSize: 2,
			expectations: func() {
				mockTRService.EXPECT().BatchInsert(ctx, invID, gomock.Any()).Return(trResponse, nil).Times(2)
			},
		},
		{
			name: "noChunks",
			entries: []*atp.BatchInsertEntry{
				{TestResult: &atp.TestResult{AttemptNumber: 1}},
				{TestResult: &atp.TestResult{AttemptNumber: 2}},
				{TestResult: &atp.TestResult{AttemptNumber: 3}},
			},
			chunkSize: 5,
			expectations: func() {
				mockTRService.EXPECT().BatchInsert(ctx, invID, gomock.Any()).Return(trResponse, nil).Times(1)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.expectations != nil {
				tc.expectations()
			}

			err := aps.uploadResults(parentCtx, tc.entries, tc.chunkSize)
			if err != nil {
				t.Errorf("Unexpected error for uploadResults(): %q", err)
			}
		})
	}
}

func TestUploadResultPartners(t *testing.T) {
	ctx := context.Background()
	testCases := []struct {
		name      string
		accountID string
	}{
		{
			name:      "partner",
			accountID: "0",
		},
		{
			name:      "internal",
			accountID: "1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			aps := &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{
					AccountId: tc.accountID,
				},
			}

			err := aps.UploadToAnts(ctx)
			if err != nil {
				t.Errorf("Unexpected error for result upload.")
			}

			err = aps.UploadArtifacts(ctx)
			if err != nil {
				t.Errorf("Unexpected error for artifacts upload.")
			}
		})
	}
}

func TestUpdateParentWorkUnitProperties(t *testing.T) {
	mockCtl := gomock.NewController(t)
	defer mockCtl.Finish()
	mockWU := mock_androidapi.NewMockWorkUnitService(mockCtl)
	wuID := "WU123"

	testCases := []struct {
		name    string
		props   []*atp.Property
		wantErr bool
	}{
		{
			name: "existing",
			props: []*atp.Property{
				{Name: "pizza", Value: "cheese"},
			},
		},
		{
			name:    "error",
			wantErr: true,
		},
		{
			name: "none",
		},
	}
	executionInfo := &artifact.ExecutionInfo{
		DutInfo: &artifact.DutInfo{
			Dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{BuildTarget: "brya", ModelName: "vell"},
						Sku:      "pujj_10G",
					},
				},
			},
		},
	}

	aps := &AntsPublishService{
		service: &androidlib.Service{WorkUnitService: mockWU},
		metadata: &metadata.PublishAntsMetadata{
			ParentWorkUnitId:     wuID,
			PrimaryExecutionInfo: executionInfo,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			wu := &atp.WorkUnit{Id: wuID, Properties: tc.props}
			wantWU := &atp.WorkUnit{Id: wuID, Properties: tc.props}
			_, props, _ := aps.testProperties(nil)
			wantWU.Properties = append(wantWU.Properties, props...)
			mockWU.EXPECT().Get(wuID).Return(wu, nil)
			if tc.wantErr {
				mockWU.EXPECT().Update(wuID, gomock.Any()).Return(nil, errors.New("err"))
			} else {
				mockWU.EXPECT().Update(wuID, wantWU).Return(wu, nil)
			}
			err := aps.updateParentWorkUnitProperties()
			if tc.wantErr != (err != nil) {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestShouldSkipResultUpload(t *testing.T) {
	tradefedTestResult := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "tradefed",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "tradefed.test_hello"},
					Verdict:    &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Tradefed_{
							Tradefed: &api.TestHarness_Tradefed{},
						},
					},
				},
			},
		},
	}

	nonTradefedTestResult := []*api.CrosTestResponse_GivenTestResult{
		{
			ParentTest: "mobly",
			ChildTestCaseResults: []*api.TestCaseResult{
				{
					TestCaseId: &api.TestCase_Id{Value: "mobly.test_hello"},
					Verdict:    &api.TestCaseResult_Pass_{Pass: &api.TestCaseResult_Pass{}},
					TestHarness: &api.TestHarness{
						TestHarnessType: &api.TestHarness_Mobly_{
							Mobly: &api.TestHarness_Mobly{},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name string
		aps  *AntsPublishService
		want bool
	}{
		{
			name: "PluginDisabled_NotTradefed",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: false},
				results:  nonTradefedTestResult,
			},
			want: false,
		},
		{
			name: "PluginDisabled_IsTradefed",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: false},
				results:  tradefedTestResult,
			},
			want: false,
		},
		{
			name: "PluginEnabled_NotTradefed",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: true},
				results:  nonTradefedTestResult,
			},
			want: false,
		},
		{
			name: "PluginEnabled_IsTradefed",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: true},
				results:  tradefedTestResult,
			},
			want: true,
		},
		{
			name: "MetadataNil_IsTradefed",
			aps: &AntsPublishService{
				metadata: nil, // GetIsTfPluginEnabled must handle nil
				results:  tradefedTestResult,
			},
			want: false, // Because metadata.GetIsTfPluginEnabled() should be false
		},
		{
			name: "PluginEnabled_NilResults",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: true},
				results:  nil, // IsTradeFedHarness returns false
			},
			want: false,
		},
		{
			name: "PluginEnabled_EmptyResults",
			aps: &AntsPublishService{
				metadata: &metadata.PublishAntsMetadata{IsTfPluginEnabled: true},
				results:  []*api.CrosTestResponse_GivenTestResult{}, // IsTradeFedHarness returns false
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.aps.shouldSkipResultUpload()
			if got != tc.want {
				t.Errorf("shouldSkipResultUpload() = %v, want %v", got, tc.want)
			}
		})
	}
}

func mockArtifactServiceData() *AntsPublishService {
	testResultMap := map[string]map[string][2]string{
		"ClassA": {
			"Method1": {"TR1001", "WU2001"},
			"Method2": {"TR1002", "WU2001"},
		},
		"ClassB": {
			"Method3": {"TR1003", "WU2002"},
		},
		"SpecialClass": {
			"SpecificMethod": {"TR1004", "WU2003"},
		},
	}

	moduleWorkUnitMap := map[string]string{
		"ClassA":       "WU3001",
		"SpecialClass": "WU3003",
	}

	return &AntsPublishService{
		testResultMap:     testResultMap,
		moduleWorkUnitMap: moduleWorkUnitMap,
	}
}

func TestGetArtifactTestIDs(t *testing.T) {
	const testBed = "LocalTestBed/"
	aps := mockArtifactServiceData()
	prefix := artifactsDir + testBed

	testCases := []struct {
		name                string
		artifactPath        string
		initialCache        map[string][2]string
		wantResultID        string
		wantWorkUnitID      string
		wantCacheEntryKey   string
		wantCacheEntryValue [2]string
	}{
		{
			name:                "DirectCacheHit",
			artifactPath:        prefix + "ClassB/results/file.log",
			initialCache:        map[string][2]string{"LocalTestBed/ClassB/results": {"TR9999", "WU9999"}},
			wantResultID:        "TR9999",
			wantWorkUnitID:      "WU9999",
			wantCacheEntryKey:   "", // No change expected
			wantCacheEntryValue: [2]string{},
		},
		{
			name:                "SpecificMethodMatch_ClassA_Method1",
			artifactPath:        prefix + "ClassA/Method1/artifact.txt",
			initialCache:        make(map[string][2]string),
			wantResultID:        "TR1001",
			wantWorkUnitID:      "WU2001",
			wantCacheEntryKey:   testBed + "ClassA/Method1",
			wantCacheEntryValue: [2]string{"TR1001", "WU2001"},
		},
		{
			name:                "SpecificMethodMatch_ComplexPath",
			artifactPath:        prefix + "foo/SpecialClass-SpecificMethod-xyz/dump.log",
			initialCache:        make(map[string][2]string),
			wantResultID:        "TR1004",
			wantWorkUnitID:      "WU2003",
			wantCacheEntryKey:   testBed + "foo/SpecialClass-SpecificMethod-xyz",
			wantCacheEntryValue: [2]string{"TR1004", "WU2003"},
		},
		{
			name:                "ModuleFallback_FoundClassButNoMethodMatch",
			artifactPath:        prefix + "ClassA/some_generic_artifact.zip",
			initialCache:        make(map[string][2]string),
			wantResultID:        noMatch,
			wantWorkUnitID:      "WU3001",
			wantCacheEntryKey:   testBed + "ClassA",
			wantCacheEntryValue: [2]string{noMatch, "WU3001"},
		},
		{
			name:                "NoMatch_NoClassOrMethodFound",
			artifactPath:        prefix + "Unknown/Artifacts/log.txt",
			initialCache:        make(map[string][2]string),
			wantResultID:        noMatch,
			wantWorkUnitID:      noMatch,
			wantCacheEntryKey:   testBed + "Unknown/Artifacts",
			wantCacheEntryValue: [2]string{noMatch, noMatch},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cache := make(map[string][2]string)
			for k, v := range tc.initialCache {
				cache[k] = v
			}
			initialCacheSize := len(cache)

			gotResultID, gotWorkUnitID := aps.getArtifactTestIDs(tc.artifactPath, cache)

			if gotResultID != tc.wantResultID {
				t.Errorf("ResultID mismatch. Got %s, want %s", gotResultID, tc.wantResultID)
			}
			if gotWorkUnitID != tc.wantWorkUnitID {
				t.Errorf("WorkUnitID mismatch. Got %s, want %s", gotWorkUnitID, tc.wantWorkUnitID)
			}

			if tc.wantCacheEntryKey != "" {
				if _, ok := tc.initialCache[tc.wantCacheEntryKey]; !ok {
					if len(cache) != initialCacheSize+1 {
						t.Fatalf("Cache size mismatch. Expected %d entries, got %d", initialCacheSize+1, len(cache))
					}
				}

				gotIDs, ok := cache[tc.wantCacheEntryKey]
				if !ok {
					t.Errorf("Expected cache key %q was not set.", tc.wantCacheEntryKey)
				}
				if gotIDs != tc.wantCacheEntryValue {
					t.Errorf("Cache value for key %q mismatch. Got %v, want %v", tc.wantCacheEntryKey, gotIDs, tc.wantCacheEntryValue)
				}
			} else if len(cache) != initialCacheSize {
				t.Errorf("Cache size mismatch. Expected %d entries, got %d", initialCacheSize, len(cache))
			}
		})
	}
}
