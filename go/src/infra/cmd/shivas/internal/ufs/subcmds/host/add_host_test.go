// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package host

import (
	"context"
	"fmt"
	"os"
	"testing"

	"google.golang.org/grpc"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"go.chromium.org/infra/cmd/shivas/utils"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// mockFleetClient is a mock of ufsAPI.FleetClient for testing.
type mockFleetClient struct {
	ufsAPI.FleetClient
	GetMachineFunc func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error)
}

func (m *mockFleetClient) GetMachine(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
	if m.GetMachineFunc != nil {
		return m.GetMachineFunc(ctx, in, opts...)
	}
	return nil, nil
}

func TestAddHostParseArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddHostParseArgs", t, func(t *ftt.Test) {
		t.Run("parse args chromeos", func(t *ftt.Test) {
			c := &addHost{
				hostName:    "host-1",
				machineName: "machine-1",
				prototype:   "prototype-1",
				tags:        []string{"tag1", "tag2"},
			}
			lse := &ufspb.MachineLSE{}
			c.parseArgs(lse, ufspb.Zone_ZONE_SFO36_OS)
			assert.That(t, lse.Hostname, should.Equal("host-1"))
			assert.That(t, lse.Name, should.Equal("host-1"))
			assert.That(t, lse.MachineLsePrototype, should.Equal("prototype-1"))
			assert.Loosely(t, lse.Machines, should.Match([]string{"machine-1"}))
			assert.Loosely(t, lse.Tags, should.Match([]string{"tag1", "tag2"}))
			assert.Loosely(t, lse.GetChromeosMachineLse(), should.NotBeNil)
		})

		t.Run("parse args browser", func(t *ftt.Test) {
			c := &addHost{
				hostName:    "host-1",
				machineName: "machine-1",
				prototype:   "prototype-1",
				osVersion:   "os-1",
				vmCapacity:  10,
			}
			lse := &ufspb.MachineLSE{}
			c.parseArgs(lse, ufspb.Zone_ZONE_SFO36_BROWSER)
			assert.That(t, lse.Hostname, should.Equal("host-1"))
			assert.That(t, lse.GetChromeBrowserMachineLse().GetOsVersion().GetValue(), should.Equal("os-1"))
			assert.That(t, lse.GetChromeBrowserMachineLse().GetVmCapacity(), should.Equal(int32(10)))
		})

		t.Run("parse args android", func(t *ftt.Test) {
			c := &addHost{
				hostName:      "host-1",
				machineName:   "machine-1",
				prototype:     "prototype-1",
				osVersion:     "os-1",
				switchName:    "switch-1",
				switchPort:    "port-1",
				usbHub:        "pluggable",
				biosVersion:   "bios-1",
				kernelVersion: "kernel-1",
			}
			lse := &ufspb.MachineLSE{}
			c.parseArgs(lse, ufspb.Zone_ZONE_AT1)
			assert.That(t, lse.Hostname, should.Equal("host-1"))
			assert.That(t, lse.GetAndroidHostLse().GetOsVersion().GetValue(), should.Equal("os-1"))
			assert.That(t, lse.GetAndroidHostLse().GetSwitchInterface().GetSwitch(), should.Equal("switch-1"))
			assert.That(t, lse.GetAndroidHostLse().GetSwitchInterface().GetPortName(), should.Equal("port-1"))
			assert.That(t, lse.GetAndroidHostLse().GetUsbHub(), should.Equal(ufspb.AndroidHostLSE_USB_HUB_PLUGGABLE))
			assert.That(t, lse.GetAndroidHostLse().GetBiosVersion(), should.Equal("bios-1"))
			assert.That(t, lse.GetAndroidHostLse().GetKernelVersion(), should.Equal("kernel-1"))
		})
	})
}

func TestAddHostValidateArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddHostValidateArgs", t, func(t *ftt.Test) {
		t.Run("validate args - no name", func(t *ftt.Test) {
			c := &addHost{}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - no machine", func(t *ftt.Test) {
			c := &addHost{hostName: "host-1"}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - no prototype", func(t *ftt.Test) {
			c := &addHost{hostName: "host-1", machineName: "machine-1"}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - file and name", func(t *ftt.Test) {
			c := &addHost{
				newSpecsFile: "file.csv",
				hostName:     "host-1",
			}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - invalid usb hub", func(t *ftt.Test) {
			c := &addHost{
				hostName:    "host-1",
				machineName: "machine-1",
				prototype:   "prototype-1",
				usbHub:      "invalid",
			}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestAddHostParseMCSV(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddHostParseMCSV", t, func(t *ftt.Test) {
		t.Run("parse csv", func(t *ftt.Test) {
			content := []byte("hostname,machinename,vlanname,nicname,ip,switchname,switchport,deploymentticket,prototype,osversion,vmcapacity,usbhub,biosversion,kernelversion,tags\n" +
				"host-1,machine-browser,vlan-1,nic-1,,,,,prototype-1,os-1,10,,,,tag1 tag2\n" +
				"host-2,machine-android,,nic-2,1.2.3.4,switch-2,port-2,,prototype-2,os-2,,thundersync,bios-2,kernel-2,tag3\n" +
				"host-3,machine-os,,,,,,,prototype-3,,,,,,tag4\n")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					switch in.Name {
					case "machines/machine-browser":
						return &ufspb.Machine{Location: &ufspb.Location{Zone: ufspb.Zone_ZONE_SFO36_BROWSER}}, nil
					case "machines/machine-android":
						return &ufspb.Machine{Location: &ufspb.Location{Zone: ufspb.Zone_ZONE_AT1}}, nil
					case "machines/machine-os":
						return &ufspb.Machine{Location: &ufspb.Location{Zone: ufspb.Zone_ZONE_SFO36_OS}}, nil
					}
					return nil, fmt.Errorf("machine not found: %s", in.Name)
				},
			}

			c := &addHost{newSpecsFile: tmpfile.Name()}
			reqs, err := c.parseMCSV(context.Background(), mockClient)
			assert.NoErr(t, err)
			assert.That(t, len(reqs), should.Equal(3))

			// Browser host
			assert.That(t, reqs[0].MachineLSE.Name, should.Equal("host-1"))
			assert.Loosely(t, reqs[0].MachineLSE.Machines, should.Match([]string{"machine-browser"}))
			assert.That(t, reqs[0].MachineLSE.MachineLsePrototype, should.Equal("prototype-1"))
			assert.That(t, reqs[0].MachineLSE.GetChromeBrowserMachineLse().GetOsVersion().GetValue(), should.Equal("os-1"))
			assert.That(t, reqs[0].MachineLSE.GetChromeBrowserMachineLse().GetVmCapacity(), should.Equal(int32(10)))
			assert.Loosely(t, reqs[0].MachineLSE.Tags, should.Match([]string{"tag1", "tag2"}))
			assert.That(t, reqs[0].NetworkOption.Vlan, should.Equal("vlan-1"))
			assert.That(t, reqs[0].NetworkOption.Nic, should.Equal("nic-1"))

			// Android host
			assert.That(t, reqs[1].MachineLSE.Name, should.Equal("host-2"))
			assert.Loosely(t, reqs[1].MachineLSE.Machines, should.Match([]string{"machine-android"}))
			assert.That(t, reqs[1].MachineLSE.MachineLsePrototype, should.Equal("prototype-2"))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetOsVersion().GetValue(), should.Equal("os-2"))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetSwitchInterface().GetSwitch(), should.Equal("switch-2"))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetSwitchInterface().GetPortName(), should.Equal("port-2"))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetUsbHub(), should.Equal(ufspb.AndroidHostLSE_USB_HUB_THUNDERSYNC))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetBiosVersion(), should.Equal("bios-2"))
			assert.That(t, reqs[1].MachineLSE.GetAndroidHostLse().GetKernelVersion(), should.Equal("kernel-2"))
			assert.Loosely(t, reqs[1].MachineLSE.Tags, should.Match([]string{"tag3"}))
			assert.That(t, reqs[1].NetworkOption.Ip, should.Equal("1.2.3.4"))
			assert.That(t, reqs[1].NetworkOption.Nic, should.Equal("nic-2"))

			// ChromeOS host
			assert.That(t, reqs[2].MachineLSE.Name, should.Equal("host-3"))
			assert.Loosely(t, reqs[2].MachineLSE.Machines, should.Match([]string{"machine-os"}))
			assert.Loosely(t, reqs[2].MachineLSE.GetChromeosMachineLse(), should.NotBeNil)
			assert.Loosely(t, reqs[2].MachineLSE.Tags, should.Match([]string{"tag4"}))
		})

		t.Run("parse csv - missing hostname", func(t *ftt.Test) {
			content := []byte("hostname,machinename,vlanname,nicname,ip,switchname,switchport,deploymentticket,prototype,osversion,vmcapacity,usbhub,biosversion,kernelversion,tags\n" +
				",machine-1,,,,,,,prototype-1,,,,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), nil)
			assert.That(t, err, should.ErrLike("'hostname' is required"))
		})

		t.Run("parse csv - missing machine", func(t *ftt.Test) {
			content := []byte("hostname,machinename,vlanname,nicname,ip,switchname,switchport,deploymentticket,prototype,osversion,vmcapacity,usbhub,biosversion,kernelversion,tags\n" +
				"host-1,,,,,,,,prototype-1,,,,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), nil)
			assert.That(t, err, should.ErrLike("'machinename' is required"))
		})

		t.Run("parse csv - missing prototype", func(t *ftt.Test) {
			content := []byte("hostname,machinename,vlanname,nicname,ip,switchname,switchport,deploymentticket,prototype,osversion,vmcapacity,usbhub,biosversion,kernelversion,tags\n" +
				"host-1,machine-1,,,,,,,,,,,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{Location: &ufspb.Location{Zone: ufspb.Zone_ZONE_AT1}}, nil
				},
			}

			c := &addHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), mockClient)
			assert.That(t, err, should.ErrLike("'prototype' is required"))
		})

		t.Run("parse csv - mismatched header", func(t *ftt.Test) {
			content := []byte("invalid,header\nvalue1,value2\n")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), nil)
			assert.That(t, err, should.ErrLike("Unexpected header invalid"))
		})

		t.Run("parse csv - invalid value", func(t *ftt.Test) {
			content := []byte("hostname,machinename,vlanname,nicname,ip,switchname,switchport,deploymentticket,prototype,osversion,vmcapacity,usbhub,biosversion,kernelversion,tags\n" +
				"host-1,machine-1,,,,,,,prototype-1,,,invalid,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			mockClient := &mockFleetClient{
				GetMachineFunc: func(ctx context.Context, in *ufsAPI.GetMachineRequest, opts ...grpc.CallOption) (*ufspb.Machine, error) {
					return &ufspb.Machine{Location: &ufspb.Location{Zone: ufspb.Zone_ZONE_AT1}}, nil
				},
			}

			c := &addHost{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV(context.Background(), mockClient)
			assert.That(t, err, should.ErrLike("Invalid 'usbhub' value"))
		})
	})
}

func TestAddHost_json(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddHost json", t, func(t *ftt.Test) {
		t.Run("happy path", func(t *ftt.Test) {
			content := []byte(`{
				"name": "host-json",
				"hostname": "host-json",
				"machineLsePrototype": "prototype-json",
				"machines": ["machine-json"],
				"chromeBrowserMachineLse": {
					"osVersion": {
						"value": "os-json"
					},
					"vmCapacity": 20
				},
				"tags": ["tag-json"]
			}`)
			tmpfile, err := os.CreateTemp("", "test*.json")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			var lse ufspb.MachineLSE
			err = utils.ParseJSONFile(tmpfile.Name(), &lse)
			assert.NoErr(t, err)
			assert.That(t, lse.Name, should.Equal("host-json"))
		})
	})
}
