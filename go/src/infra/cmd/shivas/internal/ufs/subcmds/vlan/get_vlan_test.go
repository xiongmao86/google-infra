// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vlan

import (
	"context"
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"google.golang.org/grpc"

	"go.chromium.org/infra/libs/skylab/common/heuristics"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// mockFleetClient mocks the fleet client.
type mockFleetClient struct {
	ufsAPI.FleetClient
}

// ListIPs mocks the list IPs function.
func (c *mockFleetClient) ListIPs(ctx context.Context, in *ufsAPI.ListIPsRequest, opts ...grpc.CallOption) (*ufsAPI.ListIPsResponse, error) {
	return &ufsAPI.ListIPsResponse{
		Ips: []*ufspb.IP{
			{
				Id:       "a",
				Occupied: true,
				Reserve:  false,
				Vlan:     "vlan-1",
				Ipv4Str:  "1",
			},
			{
				Id:       "b",
				Occupied: false,
				Reserve:  true,
				Vlan:     "vlan-1",
				Ipv4Str:  "2",
			},
			{
				Id:       "c",
				Occupied: false,
				Reserve:  false,
				Vlan:     "vlan-1",
				Ipv4Str:  "3",
			},
		},
	}, nil
}

// TestValidateGetVlanArgs tests how we parse and validate arguments to `shivas get vlan`.
func TestValidateGetVlanArgs(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		args []string
		ok   bool
	}{
		{
			name: "no args",
			args: []string{},
			ok:   true,
		},
		{
			name: "ips with vlan",
			args: []string{"-ips", "fake-vlan"},
			ok:   true,
		},
		{
			name: "ips with two vlans BAD",
			args: []string{"-ips", "fake-vlan", "fake-vlan2"},
			ok:   false,
		},
		{
			name: "all-ips with vlan",
			args: []string{"-all-ips", "fake-vlan"},
			ok:   true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := heuristics.ParseUsingCommand(GetVlanCmd, tt.args, func(c subcommands.CommandRun) error {
				return c.(*getVlan).validateArgs()
			})

			switch {
			case err == nil && !tt.ok:
				t.Error("error is unexpectedly nil")
			case err != nil && tt.ok:
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

// TestPrintIPs tests the printIPs function.
func TestPrintIPs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		allIPs     bool
		wantLength int
	}{
		{
			name:       "all ips",
			allIPs:     true,
			wantLength: 3,
		},
		{
			name:       "occupied/reserved ips",
			allIPs:     false,
			wantLength: 2,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := []proto.Message{
				&ufspb.Vlan{
					Name: "vlan-1",
				},
			}
			toPrint, err := getIPsToPrint(context.Background(), &mockFleetClient{}, res, tt.allIPs)
			if err != nil {
				t.Fatalf("getIPsToPrint failed: %s", err)
			}
			if len(toPrint) != tt.wantLength {
				t.Errorf("got %d ips, want %d", len(toPrint), tt.wantLength)
			}
		})
	}
}
