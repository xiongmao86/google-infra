// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package finders contains the implementations of the abstract finder interface.
package finders

import (
	"encoding/json"
	"fmt"
	"log"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/finder"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/test-finder/common"
)

// intentionally commented out. Useful for debugging E2E on real artifacts, but not suited for a real unittest.
// func TestFoo(t *testing.T) {
// 	te, err := getSourceData(context.Background(), "mobly_priv_artifacts/out")
// 	fmt.Println(err)

// 	metadata := translateSrcToMetadata(te)
// 	// fmt.Println(metadata)

// 	internalTestPlan := &api.InternalTestplan{
// 		SuiteInfo: common.GenerateSuiteInfo(),
// 	}
// 	tests, err := matchTests(metadata, internalTestPlan)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	fmt.Println(tests)

// 	t.Fatalf("intentionalFail")

// 	return
// }

func TestSuiteFromTestplan(t *testing.T) {
	internalTestPlan := &api.InternalTestplan{
		SuiteInfo: common.GenerateSuiteInfo(),
	}

	suites, err := TPtoSuite(internalTestPlan)
	if err != nil {
		t.Fatalf("got err: %s", err)
	}

	tests, err := finder.MatchedTestsForSuites(log.Default(), common.GenerateTestMetadata(), suites)
	if err != nil {
		t.Fatalf("got err: %s", err)
	}
	fmt.Println(tests)
	if len(tests) != 1 {
		t.Fatal("Found incorrect num of tests")
	}
	if tests[0].GetTestCase().GetName() != "fakeTest1" {
		t.Fatalf("wrong test matched")
	}

}

func TestTranslateG3SrcToMetadata(t *testing.T) {
	testInfo := TestInfo{
		Name: "fakeTest1",
		Tags: []string{"suite:billy_demo"},
		ExtraInfo: ExtraInfo{
			ExecutableName: "fake_executable",
			ModuleName:     "fake_module",
			TrendyTeamID:   "1234567890",
		},
	}
	src, err := json.Marshal([]TestInfo{testInfo})
	if err != nil {
		t.Fatalf("failed to marshal test info: %v", err)
	}

	metadata, err := TranslateG3SrcToMetadata([][]byte{src})
	if err != nil {
		t.Fatalf("failed to translate metadata: %v", err)
	}

	if len(metadata) != 1 {
		t.Fatalf("expected 1 test case metadata, got %d", len(metadata))
	}

	tc := metadata[0]
	if tc.GetTestCase().GetName() != "fakeTest1" {
		t.Errorf("expected test case name 'fakeTest1', got '%s'", tc.GetTestCase().GetName())
	}

	extraInfo := tc.GetTestCaseInfo().GetExtraInfo()
	if extraInfo["module_name"] != "fake_module" {
		t.Errorf("expected module_name 'fake_module', got '%s'", extraInfo["module_name"])
	}
	if extraInfo["executable_name"] != "fake_executable" {
		t.Errorf("expected executable_name 'fake_executable', got '%s'", extraInfo["executable_name"])
	}
	if extraInfo["trendy_team_id"] != "1234567890" {
		t.Errorf("expected trendy_team_id '1234567890', got '%s'", extraInfo["trendy_team_id"])
	}
}
