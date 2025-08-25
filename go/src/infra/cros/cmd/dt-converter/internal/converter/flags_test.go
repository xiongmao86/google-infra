// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLsnexusFlag_Set(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		input     string
		initial   lsnexusFlag
		want      lsnexusFlag
		expectErr bool
	}{
		{
			name:    "valid input",
			input:   "dut1=localhost:9100",
			initial: make(lsnexusFlag),
			want:    lsnexusFlag{"dut1": "localhost:9100"},
		},
		{
			name:    "another valid input",
			input:   "dut2=192.168.1.1:1234",
			initial: lsnexusFlag{"dut1": "localhost:9100"},
			want:    lsnexusFlag{"dut1": "localhost:9100", "dut2": "192.168.1.1:1234"},
		},
		{
			name:      "invalid format - no equals",
			input:     "dut1localhost:9100",
			initial:   make(lsnexusFlag),
			expectErr: true,
		},
		{
			name:      "invalid format - empty dut name",
			input:     "=localhost:9100",
			initial:   make(lsnexusFlag),
			expectErr: true,
		},
		{
			name:      "invalid format - empty address",
			input:     "dut1=",
			initial:   make(lsnexusFlag),
			expectErr: true,
		},
		{
			name:      "invalid format - missing dut name",
			input:     "=localhost:9100",
			initial:   make(lsnexusFlag),
			expectErr: true,
		},
		{
			name:    "nil map initialization",
			input:   "dut1=localhost:9100",
			initial: nil,
			want:    lsnexusFlag{"dut1": "localhost:9100"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.initial
			err := f.Set(tc.input)

			if tc.expectErr {
				if err == nil {
					t.Errorf("Expected an error, but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if diff := cmp.Diff(tc.want, f); diff != "" {
					t.Errorf("Flag value mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestLsnexusFlag_String(t *testing.T) {
	t.Parallel()
	f := lsnexusFlag{"dut1": "localhost:9100", "dut2": "192.168.1.1:1234"}
	// The order of elements in a map is not guaranteed, so we check for both possibilities.
	want1 := "map[dut1:localhost:9100 dut2:192.168.1.1:1234]"
	want2 := "map[dut2:192.168.1.1:1234 dut1:localhost:9100]"
	got := f.String()
	if got != want1 && got != want2 {
		t.Errorf("String() = %q, want %q or %q", got, want1, want2)
	}
}
