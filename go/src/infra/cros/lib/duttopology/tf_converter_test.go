// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duttopology

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func TestNewTradefedConfig(t *testing.T) {
	tests := []struct {
		name      string
		serials   []string
		lsnexuses []*labapi.IpEndpoint
		servos    []*labapi.Servo
		want      *TradefedConfig
	}{
		{
			name:      "empty",
			serials:   []string{},
			lsnexuses: []*labapi.IpEndpoint{},
			servos:    []*labapi.Servo{},
			want: &TradefedConfig{
				CMDParams:      []string{},
				CombinedParams: []string{},
			},
		},
		{
			name:      "serials only",
			serials:   []string{"serial1", "serial2"},
			lsnexuses: []*labapi.IpEndpoint{},
			servos:    []*labapi.Servo{},
			want: &TradefedConfig{
				CMDParams:      []string{"-s", "serial1", "-s", "serial2"},
				CombinedParams: []string{"-s serial1", "-s serial2"},
			},
		},
		{
			name:    "lsnexuses only",
			serials: []string{},
			lsnexuses: []*labapi.IpEndpoint{
				{Address: "lsnexus1", Port: 1234},
				{Address: "lsnexus2", Port: 5678},
			},
			servos: []*labapi.Servo{},
			want: &TradefedConfig{
				CMDParams: []string{
					"--invocation-data", "lsnexus_primary.host=lsnexus1",
					"--invocation-data", "lsnexus_primary.port=1234",
					"--invocation-data", "lsnexus_primary.host=lsnexus2",
					"--invocation-data", "lsnexus_primary.port=5678",
				},
				CombinedParams: []string{
					"--invocation-data lsnexus_primary.host=lsnexus1",
					"--invocation-data lsnexus_primary.port=1234",
					"--invocation-data lsnexus_primary.host=lsnexus2",
					"--invocation-data lsnexus_primary.port=5678",
				},
			},
		},
		{
			name:      "servos only",
			serials:   []string{},
			lsnexuses: []*labapi.IpEndpoint{},
			servos: []*labapi.Servo{
				{ServodAddress: &labapi.IpEndpoint{Address: "servo1", Port: 1234}},
				{ServodAddress: &labapi.IpEndpoint{Address: "servo2", Port: 5678}},
			},
			want: &TradefedConfig{
				CMDParams: []string{
					"--invocation-data", "servo.host=servo1",
					"--invocation-data", "servo.port=1234",
					"--invocation-data", "servo.host=servo2",
					"--invocation-data", "servo.port=5678",
				},
				CombinedParams: []string{
					"--invocation-data servo.host=servo1",
					"--invocation-data servo.port=1234",
					"--invocation-data servo.host=servo2",
					"--invocation-data servo.port=5678",
				},
			},
		},
		{
			name:    "all",
			serials: []string{"serial1"},
			lsnexuses: []*labapi.IpEndpoint{
				{Address: "lsnexus1", Port: 1234},
			},
			servos: []*labapi.Servo{
				{ServodAddress: &labapi.IpEndpoint{Address: "servo1", Port: 5678}},
			},
			want: &TradefedConfig{
				CMDParams: []string{
					"-s", "serial1",
					"--invocation-data", "lsnexus_primary.host=lsnexus1",
					"--invocation-data", "lsnexus_primary.port=1234",
					"--invocation-data", "servo.host=servo1",
					"--invocation-data", "servo.port=5678",
				},
				CombinedParams: []string{
					"-s serial1",
					"--invocation-data lsnexus_primary.host=lsnexus1",
					"--invocation-data lsnexus_primary.port=1234",
					"--invocation-data servo.host=servo1",
					"--invocation-data servo.port=5678",
				},
			},
		},
		{
			name:    "nil lsnexus",
			serials: []string{},
			lsnexuses: []*labapi.IpEndpoint{
				nil,
				{Address: "lsnexus2", Port: 5678},
			},
			servos: []*labapi.Servo{},
			want: &TradefedConfig{
				CMDParams: []string{
					"--invocation-data", "lsnexus_primary.host=lsnexus2",
					"--invocation-data", "lsnexus_primary.port=5678",
				},
				CombinedParams: []string{
					"--invocation-data lsnexus_primary.host=lsnexus2",
					"--invocation-data lsnexus_primary.port=5678",
				},
			},
		},
		{
			name:      "empty servo address",
			serials:   []string{},
			lsnexuses: []*labapi.IpEndpoint{},
			servos: []*labapi.Servo{
				{ServodAddress: &labapi.IpEndpoint{Address: "", Port: 0}},
				{ServodAddress: &labapi.IpEndpoint{Address: "", Port: 5678}},
				{ServodAddress: &labapi.IpEndpoint{Address: "servo2", Port: 0}},
				{ServodAddress: &labapi.IpEndpoint{Address: "servo2", Port: 5678}},
			},
			want: &TradefedConfig{
				CMDParams: []string{
					"--invocation-data", "servo.host=servo2",
					"--invocation-data", "servo.port=5678",
				},
				CombinedParams: []string{
					"--invocation-data servo.host=servo2",
					"--invocation-data servo.port=5678",
				},
			},
		},
		{
			name:    "multiple lsnexus and servos",
			serials: []string{"serial1"},
			lsnexuses: []*labapi.IpEndpoint{
				{Address: "lsnexus1", Port: 1234},
				{Address: "lsnexus2", Port: 5678},
			},
			servos: []*labapi.Servo{
				{ServodAddress: &labapi.IpEndpoint{Address: "servo1", Port: 4321}},
				{ServodAddress: &labapi.IpEndpoint{Address: "servo2", Port: 8765}},
			},
			want: &TradefedConfig{
				CMDParams: []string{
					"-s", "serial1",
					"--invocation-data", "lsnexus_primary.host=lsnexus1",
					"--invocation-data", "lsnexus_primary.port=1234",
					"--invocation-data", "lsnexus_primary.host=lsnexus2",
					"--invocation-data", "lsnexus_primary.port=5678",
					"--invocation-data", "servo.host=servo1",
					"--invocation-data", "servo.port=4321",
					"--invocation-data", "servo.host=servo2",
					"--invocation-data", "servo.port=8765",
				},
				CombinedParams: []string{
					"-s serial1",
					"--invocation-data lsnexus_primary.host=lsnexus1",
					"--invocation-data lsnexus_primary.port=1234",
					"--invocation-data lsnexus_primary.host=lsnexus2",
					"--invocation-data lsnexus_primary.port=5678",
					"--invocation-data servo.host=servo1",
					"--invocation-data servo.port=4321",
					"--invocation-data servo.host=servo2",
					"--invocation-data servo.port=8765",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NewTradefedConfig(tc.serials, tc.lsnexuses, tc.servos)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("NewTradefedConfig(%v, %v, %v) returned an unexpected diff (-want +got): %s", tc.serials, tc.lsnexuses, tc.servos, diff)
			}
		})
	}
}
