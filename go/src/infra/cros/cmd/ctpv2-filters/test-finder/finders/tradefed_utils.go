// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package finders

import (
	"encoding/json"
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
)

type TFTestInfo struct {
	Version     string        `json:"version"`
	Suite       string        `json:"suite"`
	Branch      string        `json:"branch"`
	Targets     []string      `json:"targets"`
	BuildID     string        `json:"build_id"`
	Modules     []Module      `json:"modules"`
	TargetBuild []TargetBuild `json:"target_build"`
}

type Module struct {
	Name         string   `json:"name"`
	Parameters   []string `json:"parameters"`
	Abis         []string `json:"abis"`
	BugComponent []int32  `json:"bug_components"`
}

type TargetBuild struct {
	Target  string `json:"target"`
	BuildId string `json:"build_id"`
	Abi     string `json:"abi"`
}

func TranslateTFSrcToMetadata(src [][]byte) (metaData []*api.TestCaseMetadata) {
	for _, srcInfo := range src {
		var testInfoListLocal TFTestInfo
		err := json.Unmarshal(srcInfo, &testInfoListLocal)
		if err != nil {
			fmt.Println("issue unmarshalling JSON: ", err)
			return nil
		}
		fmt.Println("~~~~~~this is message for cq testing, remove it~~~~~~")
		for _, testModule := range testInfoListLocal.Modules {
			if len(testModule.Parameters) > 0 {
				fmt.Println("The module has parameters, create a separate test case for each one.")
				for _, param := range testModule.Parameters {
					// Append the parameter to the module name, e.g., "CtsOsTestCases[instant]".
					moduleNameWithParam := fmt.Sprintf("%s[%s]", testModule.Name, param)
					metaData = append(metaData, createTestCase(moduleNameWithParam, testModule, testInfoListLocal))
				}
			}

			// Always create a test case for the base module.
			metaData = append(metaData, createTestCase(testModule.Name, testModule, testInfoListLocal))
		}
	}

	return metaData
}

// createTestCase is a helper function to build a TestCaseMetadata object.
// It uses the provided moduleName, which will now include parameters when applicable.
func createTestCase(moduleName string, testModule Module, testInfoListLocal TFTestInfo) *api.TestCaseMetadata {

	return &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Name: formatName(moduleName, testInfoListLocal.Suite),
			Tags: formatTFTags(
				testInfoListLocal.Suite,
				testInfoListLocal.Branch,
				testInfoListLocal.BuildID,
				testModule.Parameters,
				testInfoListLocal.TargetBuild,
				testModule.Abis,
				testInfoListLocal.Version,
				testInfoListLocal.Targets,
			),
			Id: &api.TestCase_Id{
				// Use the full parameterized name for the ID.
				Value: fmt.Sprintf("tradefed.%s.%s", testInfoListLocal.Suite, moduleName),
			},
		},
		TestCaseInfo: &api.TestCaseInfo{
			Owners:       []*api.Contact{},
			BugComponent: bugComponent(testModule.BugComponent),
		},
		TestCaseExec: &api.TestCaseExec{
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Tradefed_{
					Tradefed: &api.TestHarness_Tradefed{},
				},
			},
		},
	}
}

func createTestCaseFromTFTestInfo(testInfo Module, suiteName string, branch string, targets []string, buildID string, targetBuilds []TargetBuild, version string) *api.TestCaseMetadata {
	return &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Name: formatName(testInfo.Name, suiteName),
			Tags: formatTFTags(suiteName, branch, buildID, testInfo.Parameters, targetBuilds, testInfo.Abis, version, targets),
			Id: &api.TestCase_Id{
				Value: fmt.Sprintf("tradefed.%s", formatName(testInfo.Name, suiteName)),
			},
		},
		TestCaseInfo: &api.TestCaseInfo{
			Owners:       []*api.Contact{},
			BugComponent: bugComponent(testInfo.BugComponent),
		},
		TestCaseExec: &api.TestCaseExec{
			TestHarness: &api.TestHarness{
				TestHarnessType: &api.TestHarness_Tradefed_{
					Tradefed: &api.TestHarness_Tradefed{},
				},
			},
		},
	}
}
func bugComponent(bugComponents []int32) *api.BugComponent {
	var bugComponentList []*api.BugComponent
	for _, bugComponent := range bugComponents {
		bugComponentList = append(bugComponentList, &api.BugComponent{
			Value: fmt.Sprintf("%d", bugComponent),
		})
	}
	if len(bugComponentList) == 0 {
		return nil
	} else {
		return bugComponentList[0]
	}

}

func formatName(name string, suite string) string {
	return fmt.Sprintf("%s.%s", suite, name)

}

func formatTFTags(
	suiteName string,
	branch string,
	buildID string,
	parameters []string,
	targetBuilds []TargetBuild,
	abis []string,
	version string,
	targets []string) (tagList []*api.TestCase_Tag) {
	for _, param := range parameters {
		tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("param:%s", param)})
	}
	if suiteName != "" {
		tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("suite:%s", suiteName)})
	}
	if branch != "" {
		tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("branch:%s", branch)})
	}
	if buildID != "" {
		tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("build_id:%s", buildID)})
	}

	for _, target := range targets {
		tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("target:%s", target)})
	}

	if version == "1.5" && len(targetBuilds) > 0 {
		for _, targetBuild := range targetBuilds {
			tagList = append(tagList, &api.TestCase_Tag{
				Value: fmt.Sprintf("target_build=target:%s,build_id:%s,abi:%s", targetBuild.Target, targetBuild.BuildId, targetBuild.Abi)},
			)
		}
	} else {
		for _, abi := range abis {
			tagList = append(tagList, &api.TestCase_Tag{Value: fmt.Sprintf("build_id:%s", abi)})
		}
	}

	return tagList
}

// func createExtraInfo(testInfo TestInfo) map[string]string {
// 	extraInfo := make(map[string]string)
// 	extraInfo["executable_name"] = testInfo.ExtraInfo[0].ExecutableName
// 	return extraInfo
// }
