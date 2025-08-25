// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"os"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func TestConvert_Run(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name           string
		args           []string
		unitNames      []string
		lSNexusMap     lsnexusFlag
		labserviceAddr string
		resultDir      string
		tfMode         bool
		mhMode         bool
		wantRet        int
		wantErr        bool // Add a field to indicate expected error
	}

	testCases := []testCase{
		{
			name:           "valid input",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with default logdir",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-tf", "-mh"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "logs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with empty unit",
			args:           []string{"-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        1, // Expect error due to missing unit
			wantErr:        true,
		},
		{
			name:           "valid input with empty lsnexus",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-labservice", "testlab", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     nil,
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "missing labservice",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        1, // Expect error due to missing labservice
			wantErr:        true,
		},
		{
			name:           "valid input with tf only",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-tf", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         false,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with mh only",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         false,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with no tf or mh",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         false,
			mhMode:         false,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "missing unit and labservice",
			args:           []string{"-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        1, // Expect error due to missing unit and labservice
			wantErr:        true,
		},
		{
			name:           "invalid logdir value",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "dut1=localhost:9101", "-lsnexus", "dut2=localhost:9102", "-labservice", "testlab", "-tf", "-mh", "-logdir", ""},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusMap:     lsnexusFlag{"dut1": "localhost:9101", "dut2": "localhost:9102"},
			labserviceAddr: "testlab",
			resultDir:      "",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0, // Should still run, logdir is optional
			wantErr:        false,
		},
	}

	trans := cmp.Transformer("Sort", func(in []int) []int {
		out := append([]int(nil), in...) // Copy input to avoid mutating it
		sort.Ints(out)
		return out
	})
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := ConvertCmd.CommandRun().(*convert)
			err := cmd.Flags.Parse(tc.args)
			if err != nil {
				t.Fatalf("failed to parse flags: %v", err)
			}
			if len(cmd.unitNames) == 0 && len(tc.unitNames) == 0 {
				// Both are empty
			} else if diff := cmp.Diff(cmd.unitNames, tc.unitNames, trans); diff != "" {
				t.Errorf("Units = %v, want %v, diff = %v", cmd.unitNames, tc.unitNames, diff)
			}
			if diff := cmp.Diff(cmd.lSNexusMap, tc.lSNexusMap); diff != "" {
				t.Errorf("LSNexusMap = %v, want %v, diff = %v", cmd.lSNexusMap, tc.lSNexusMap, diff)
			}
			if cmd.labserviceAddr != tc.labserviceAddr {
				t.Errorf("Labservice = %v, want %v", cmd.labserviceAddr, tc.labserviceAddr)
			}
			if cmd.tfMode != tc.tfMode {
				t.Errorf("tfMode = %v, want %v", cmd.tfMode, tc.tfMode)
			}
			if cmd.mhMode != tc.mhMode {
				t.Errorf("mhMode = %v, want %v", cmd.mhMode, tc.mhMode)
			}
			if cmd.resultDir != tc.resultDir {
				t.Errorf("LogDir = %v, want %v", cmd.resultDir, tc.resultDir)
			}
		})
	}
}

func TestGenerateTFConfig(t *testing.T) {
	t.Parallel()
	c := &convert{
		allDuts: []*labapi.Dut{
			{
				Id: &labapi.Dut_Id{Value: "dut1"},
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Ssh: &labapi.IpEndpoint{Address: "192.168.1.1", Port: 22},
					},
				},
			},
		},
		lSNexusMap: lsnexusFlag{"dut1": "localhost:9101"},
	}
	params, err := c.generateTFConfig()
	if err != nil {
		t.Fatalf("generateTFConfig failed: %v", err)
	}
	if len(params) == 0 {
		t.Errorf("generateTFConfig returned no params")
	}
}

func TestGenerateMHConfig(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()
	c := &convert{
		allDuts: []*labapi.Dut{
			{
				Id: &labapi.Dut_Id{Value: "my-test-dut"},
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Ssh:  &labapi.IpEndpoint{Address: "my-test-dut", Port: 22},
						Name: "my-test-dut",
						BluetoothPeers: []*labapi.BluetoothPeer{
							{Hostname: "my-test-dut-btpeer1"},
							{Hostname: "my-test-dut-btpeer2"},
							{Hostname: "my-test-dut-btpeer3"},
							{Hostname: "my-test-dut-btpeer4"},
						},
						Chameleon: &labapi.Chameleon{
							Hostname: "my-test-dut-chameleon",
						},
					},
				},
			},
		},
		lSNexusMap:   lsnexusFlag{"my-test-dut": "localhost:9100"},
		resultDir:    tmpDir,
		mhConfigName: "test_config.yml",
	}
	logFile, err := createLogFile(tmpDir)
	if err != nil {
		t.Fatalf("failed to create log file: %v", err)
	}
	defer logFile.Close()
	logger := newLogger(logFile)
	configPath, err := c.generateMHConfig(logger)
	if err != nil {
		t.Fatalf("generateMHConfig failed: %v", err)
	}
	if configPath == "" {
		t.Errorf("generateMHConfig returned empty config path")
	}

	// Verify the content of the generated file.
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read generated config file: %v", err)
	}

	wantContent := `TestBeds:
- Name: LocalTestBed
  TestParams:
    lsnexus_my-test-dut: localhost:9100
  Controllers:
    AndroidDevice:
    - serial: my-test-dut:5555
      role: source_device
    BtReferenceDevice:
    - hostname: my-test-dut-btpeer1
      username: root
      password: test0000
    - hostname: my-test-dut-btpeer2
      username: root
      password: test0000
    - hostname: my-test-dut-btpeer3
      username: root
      password: test0000
    - hostname: my-test-dut-btpeer4
      username: root
      password: test0000
    ChameleonDevice:
    - chameleon_ip: my-test-dut-chameleon
      chameleon_xmlrpc_port: "9992"
`
	if diff := cmp.Diff(wantContent, string(content)); diff != "" {
		t.Errorf("config file content mismatch (-want +got):\n%s", diff)
	}
}
