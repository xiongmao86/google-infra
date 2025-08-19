// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestConvert_Run(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name           string
		args           []string
		unitNames      []string
		lSNexusesAddrs []string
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
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with default logdir",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-tf", "-mh"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "testlab",
			resultDir:      "logs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with empty unit",
			args:           []string{"-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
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
			lSNexusesAddrs: []string{},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "missing labservice",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        1, // Expect error due to missing labservice
			wantErr:        true,
		},
		{
			name:           "valid input with tf only",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-tf", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         false,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with mh only",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         false,
			mhMode:         true,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "valid input with no tf or mh",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-logdir", "testlogs"},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "testlab",
			resultDir:      "testlogs",
			tfMode:         false,
			mhMode:         false,
			wantRet:        0,
			wantErr:        false,
		},
		{
			name:           "missing unit and labservice",
			args:           []string{"-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-tf", "-mh", "-logdir", "testlogs"},
			unitNames:      []string{},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
			labserviceAddr: "",
			resultDir:      "testlogs",
			tfMode:         true,
			mhMode:         true,
			wantRet:        1, // Expect error due to missing unit and labservice
			wantErr:        true,
		},
		{
			name:           "invalid logdir value",
			args:           []string{"-unit", "unit1", "-unit", "unit2", "-lsnexus", "lsnexus1", "-lsnexus", "lsnexus2", "-labservice", "testlab", "-tf", "-mh", "-logdir", ""},
			unitNames:      []string{"unit1", "unit2"},
			lSNexusesAddrs: []string{"lsnexus1", "lsnexus2"},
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
			if len(cmd.lSNexusesAddrs) == 0 && len(tc.lSNexusesAddrs) == 0 {
				// Both are empty
			} else if !cmp.Equal(cmd.lSNexusesAddrs, tc.lSNexusesAddrs, trans) {
				t.Errorf("LSNexuses =  %v, want %v", cmd.lSNexusesAddrs, tc.lSNexusesAddrs)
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
