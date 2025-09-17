// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package attacheddevicehost

import (
	"context"
	"os"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// mockFleetClient is a mock of ufsAPI.FleetClient for testing.
type mockFleetClient struct {
	ufsAPI.FleetClient
	GetMachineFunc    func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error)
	GetMachineLSEFunc func(ctx context.Context, in *ufsAPI.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error)
}

func (m *mockFleetClient) GetMachine(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
	if m.GetMachineFunc != nil {
		return m.GetMachineFunc(ctx, in, opts...)
	}
	return nil, nil
}

func (m *mockFleetClient) GetMachineLSE(ctx context.Context, in *ufsAPI.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error) {
	if m.GetMachineLSEFunc != nil {
		return m.GetMachineLSEFunc(ctx, in, opts...)
	}
	return nil, nil
}

func TestAddAttachedDeviceHostParseArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddAttachedDeviceHostParseArgs", t, func(t *ftt.Test) {
		c := &addAttachedDeviceHost{
			hostName:      "test-host",
			machineName:   "test-machine",
			manufacturer:  "test-manufacturer",
			osVersion:     "test-os",
			assocHostname: "associated-host",
			assocHostPort: "1234",
			wlanMac:       "00:11:22:33:44:55",
			sim1:          "sim1-data",
			sim2:          "sim2-data",
			schedulable:   true,
			tags:          []string{"tag1", "tag2"},
		}
		lse := &ufspb.MachineLSE{}
		c.parseArgs(lse)

		assert.That(t, lse.Hostname, should.Equal("test-host"))
		assert.That(t, lse.Name, should.Equal("test-host"))
		assert.Loosely(t, lse.Machines, should.Match([]string{"test-machine"}))
		assert.That(t, lse.Manufacturer, should.Equal("test-manufacturer"))
		assert.That(t, lse.Schedulable, should.BeTrue)
		assert.Loosely(t, lse.Tags, should.Match([]string{"tag1", "tag2"}))

		adhLse := lse.GetAttachedDeviceLse()
		assert.Loosely(t, adhLse, should.NotBeNil)
		assert.That(t, adhLse.GetOsVersion().GetValue(), should.Equal("test-os"))
		assert.That(t, adhLse.GetAssociatedHostname(), should.Equal("associated-host"))
		assert.That(t, adhLse.GetAssociatedHostPort(), should.Equal("1234"))
		assert.That(t, adhLse.GetWlanMacAddress(), should.Equal("00:11:22:33:44:55"))
		assert.That(t, adhLse.GetSim1(), should.Equal("sim1-data"))
		assert.That(t, adhLse.GetSim2(), should.Equal("sim2-data"))
	})
}

func TestAddAttachedDeviceHostValidateArgs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    *addAttachedDeviceHost
	}{
		{
			name: "validate args - no name",
			c:    &addAttachedDeviceHost{},
		},
		{
			name: "validate args - no machine",
			c:    &addAttachedDeviceHost{hostName: "host-1"},
		},
		{
			name: "validate args - no associated-hostname",
			c:    &addAttachedDeviceHost{hostName: "host-1", machineName: "machine-1"},
		},
		{
			name: "validate args - file and name",
			c: &addAttachedDeviceHost{
				newSpecsFile: "file.json",
				hostName:     "host-1",
			},
		},
	}
	ftt.Run("TestAddAttachedDeviceHostValidateArgs", t, func(t *ftt.Test) {
		for _, tt := range cases {
			t.Run(tt.name, func(t *ftt.Test) {
				err := tt.c.validateArgs()
				assert.Loosely(t, err, should.NotBeNil)
			})
		}
	})
}

func TestValidateAttachedDeviceLse(t *testing.T) {
	t.Parallel()
	ftt.Run("TestValidateAttachedDeviceLse", t, func(t *ftt.Test) {
		c := &addAttachedDeviceHost{}
		ctx := context.Background()

		t.Run("happy path", func(t *ftt.Test) {
			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{
						Name: "machines/test-machine",
						Device: &ufspb.Machine_AttachedDevice{
							AttachedDevice: &ufspb.AttachedDevice{},
						},
					}, nil
				},
				GetMachineLSEFunc: func(ctx context.Context, in *ufsAPI.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error) {
					return &ufspb.MachineLSE{Name: "machineLSEs/associated-host"}, nil
				},
			}
			lse := &ufspb.MachineLSE{
				Machines: []string{"test-machine"},
				Lse: &ufspb.MachineLSE_AttachedDeviceLse{
					AttachedDeviceLse: &ufspb.AttachedDeviceLSE{
						AssociatedHostname: "associated-host",
					},
				},
			}
			err := c.validateAttachedDeviceLse(ctx, mockClient, lse)
			assert.Loosely(t, err, should.BeNil)
		})

		t.Run("no machines", func(t *ftt.Test) {
			mockClient := &mockFleetClient{}
			lse := &ufspb.MachineLSE{}
			err := c.validateAttachedDeviceLse(ctx, mockClient, lse)
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("machine not found", func(t *ftt.Test) {
			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return nil, status.Errorf(codes.NotFound, "machine not found")
				},
			}
			lse := &ufspb.MachineLSE{Machines: []string{"test-machine"}}
			err := c.validateAttachedDeviceLse(ctx, mockClient, lse)
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("not an attached device machine", func(t *ftt.Test) {
			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{Name: "machines/test-machine"}, nil
				},
			}
			lse := &ufspb.MachineLSE{Machines: []string{"test-machine"}}
			err := c.validateAttachedDeviceLse(ctx, mockClient, lse)
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("associated host not found", func(t *ftt.Test) {
			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{
						Name: "machines/test-machine",
						Device: &ufspb.Machine_AttachedDevice{
							AttachedDevice: &ufspb.AttachedDevice{},
						},
					}, nil
				},
				GetMachineLSEFunc: func(ctx context.Context, in *ufsAPI.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error) {
					return nil, status.Errorf(codes.NotFound, "host not found")
				},
			}
			lse := &ufspb.MachineLSE{
				Machines: []string{"test-machine"},
				Lse: &ufspb.MachineLSE_AttachedDeviceLse{
					AttachedDeviceLse: &ufspb.AttachedDeviceLSE{
						AssociatedHostname: "associated-host",
					},
				},
			}
			err := c.validateAttachedDeviceLse(ctx, mockClient, lse)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestAddAttachedDeviceHostParseMCSV(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddAttachedDeviceHostParseMCSV", t, func(t *ftt.Test) {
		t.Run("happy path", func(t *ftt.Test) {
			content := []byte("hostname,machinename,manufacturer,osversion,associatedhostname,associatedhostport,wlanmac,sim1,sim2,schedulable,tags\n" +
				"host-1,machine-1,man-1,os-1,assoc-1,1234,00:11:22:33:44:55,sim1-1,sim2-1,true,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{
						Name: "machines/machine-1",
						Device: &ufspb.Machine_AttachedDevice{
							AttachedDevice: &ufspb.AttachedDevice{},
						},
					}, nil
				},
				GetMachineLSEFunc: func(ctx context.Context, in *ufsAPI.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error) {
					return &ufspb.MachineLSE{Name: "machineLSEs/assoc-1"}, nil
				},
			}

			c := &addAttachedDeviceHost{newSpecsFile: tmpfile.Name()}
			reqs, err := c.parseMCSV(context.Background(), mockClient)
			assert.NoErr(t, err)
			assert.That(t, len(reqs), should.Equal(1))

			req := reqs[0]
			assert.That(t, req.MachineLSE.Name, should.Equal("host-1"))
			assert.Loosely(t, req.MachineLSE.Machines, should.Match([]string{"machine-1"}))
			assert.That(t, req.MachineLSE.Manufacturer, should.Equal("man-1"))
			assert.That(t, req.MachineLSE.Schedulable, should.BeTrue)
			assert.Loosely(t, req.MachineLSE.Tags, should.Match([]string{"tag1", "tag2"}))

			adhLse := req.MachineLSE.GetAttachedDeviceLse()
			assert.Loosely(t, adhLse, should.NotBeNil)
			assert.That(t, adhLse.GetOsVersion().GetValue(), should.Equal("os-1"))
			assert.That(t, adhLse.GetAssociatedHostname(), should.Equal("assoc-1"))
			assert.That(t, adhLse.GetAssociatedHostPort(), should.Equal("1234"))
			assert.That(t, adhLse.GetWlanMacAddress(), should.Equal("00:11:22:33:44:55"))
			assert.That(t, adhLse.GetSim1(), should.Equal("sim1-1"))
			assert.That(t, adhLse.GetSim2(), should.Equal("sim2-1"))
		})

		t.Run("missing required field", func(t *ftt.Test) {
			content := []byte("hostname,machinename,manufacturer,osversion,associatedhostname,associatedhostport,wlanmac,sim1,sim2,schedulable,tags\n" +
				"host-1,,man-1,os-1,assoc-1,1234,00:11:22:33:44:55,sim1-1,sim2-1,true,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), &mockFleetClient{})
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err.Error(), should.ContainSubstring("'machine' cannot be empty"))
		})

		t.Run("invalid value", func(t *ftt.Test) {
			content := []byte("hostname,machinename,manufacturer,osversion,associatedhostname,associatedhostport,wlanmac,sim1,sim2,schedulable,tags\n" +
				"host-1,machine-1,man-1,os-1,assoc-1,1234,00:11:22:33:44:55,sim1-1,sim2-1,not-a-bool,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), &mockFleetClient{})
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err.Error(), should.ContainSubstring("Could not parse 'schedulable' value"))
		})

		t.Run("mismatched header", func(t *ftt.Test) {
			content := []byte("hostname,wrongheader,manufacturer,osversion,associatedhostname,associatedhostport,wlanmac,sim1,sim2,schedulable,tags\n" +
				"host-1,machine-1,man-1,os-1,assoc-1,1234,00:11:22:33:44:55,sim1-1,sim2-1,true,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), &mockFleetClient{})
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err.Error(), should.ContainSubstring("Unexpected header wrongheader"))
		})
	})
}
