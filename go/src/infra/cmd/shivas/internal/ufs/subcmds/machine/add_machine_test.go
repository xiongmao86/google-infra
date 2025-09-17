// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package machine

import (
	"os"
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"go.chromium.org/infra/cmd/shivas/utils"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

func TestAddMachineParseArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddMachineParseArgs", t, func(t *ftt.Test) {
		t.Run("parse args chromeos", func(t *ftt.Test) {
			c := &addMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				rackName:     "rack-1",
				serialNumber: "serial-1",
				assetTag:     "asset-1",
				tags:         []string{"tag1", "tag2"},
			}
			req := &ufsAPI.MachineRegistrationRequest{}
			c.parseArgs(req)
			assert.That(t, req.Machine.Name, should.Equal("machine-1"))
			assert.That(t, req.Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_SFO36_OS))
			assert.That(t, req.Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, req.Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_SFO36_OS.String())))
			assert.That(t, req.Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, req.Machine.AssetTag, should.Equal("asset-1"))
			assert.Loosely(t, req.Machine.Tags, should.Match([]string{"tag1", "tag2"}))
			assert.Loosely(t, req.Machine.GetChromeosMachine(), should.NotBeNil)
		})

		t.Run("parse args browser", func(t *ftt.Test) {
			c := &addMachine{
				machineName:      "machine-1",
				zoneName:         "sfo36_browser",
				rackName:         "rack-1",
				serialNumber:     "serial-1",
				assetTag:         "asset-1",
				platform:         "platform-1",
				kvm:              "kvm-1",
				kvmPort:          "kvm-port-1",
				deploymentTicket: "ticket-1",
			}
			req := &ufsAPI.MachineRegistrationRequest{}
			c.parseArgs(req)
			assert.That(t, req.Machine.Name, should.Equal("machine-1"))
			assert.That(t, req.Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_SFO36_BROWSER))
			assert.That(t, req.Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, req.Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_SFO36_BROWSER.String())))
			assert.That(t, req.Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, req.Machine.AssetTag, should.Equal("asset-1"))
			assert.That(t, req.Machine.GetChromeBrowserMachine().ChromePlatform, should.Equal("platform-1"))
			assert.That(t, req.Machine.GetChromeBrowserMachine().GetKvmInterface().Kvm, should.Equal("kvm-1"))
			assert.That(t, req.Machine.GetChromeBrowserMachine().GetKvmInterface().PortName, should.Equal("kvm-port-1"))
			assert.That(t, req.Machine.GetChromeBrowserMachine().DeploymentTicket, should.Equal("ticket-1"))
		})

		t.Run("parse args android", func(t *ftt.Test) {
			c := &addMachine{
				machineName:  "machine-1",
				zoneName:     "at1",
				rackName:     "rack-1",
				serialNumber: "serial-1",
				assetTag:     "asset-1",
				model:        "model-1",
				cpuType:      "cpu-1",
				driveModel:   "drive-1",
				storage:      "1000GB",
				memory:       "128GB",
			}
			req := &ufsAPI.MachineRegistrationRequest{}
			c.parseArgs(req)
			assert.That(t, req.Machine.Name, should.Equal("machine-1"))
			assert.That(t, req.Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_AT1))
			assert.That(t, req.Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, req.Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_AT1.String())))
			assert.That(t, req.Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, req.Machine.AssetTag, should.Equal("asset-1"))
			assert.That(t, req.Machine.GetServerMachine().Model, should.Equal("model-1"))
			assert.That(t, req.Machine.GetServerMachine().CpuType, should.Equal("cpu-1"))
			assert.That(t, req.Machine.GetServerMachine().DriveModel, should.Equal("drive-1"))
			assert.That(t, req.Machine.GetServerMachine().Storage, should.Equal(int64(1000000000000)))
			assert.That(t, req.Machine.GetServerMachine().Memory, should.Equal(int64(128000000000)))
			assert.Loosely(t, req.Machine.GetServerMachine().GetAndroidHostMachine(), should.NotBeNil)
		})
	})
}

func TestAddMachineValidateArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddMachineValidateArgs", t, func(t *ftt.Test) {
		t.Run("validate args - no name", func(t *ftt.Test) {
			c := &addMachine{}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - no zone", func(t *ftt.Test) {
			c := &addMachine{machineName: "machine-1"}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - invalid zone", func(t *ftt.Test) {
			c := &addMachine{
				machineName: "machine-1",
				zoneName:    "invalid",
			}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})

		t.Run("validate args - file and name", func(t *ftt.Test) {
			c := &addMachine{
				newSpecsFile: "file.csv",
				machineName:  "machine-1",
			}
			err := c.validateArgs()
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestAddMachineParseMCSV(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddMachineParseMCSV", t, func(t *ftt.Test) {
		t.Run("parse csv", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,assettag,platform,kvm,kvmport,deploymentticket,model,cputype,drivemodel,storage,memory,tags\n" +
				"machine-1,sfo36_browser,rack-1,serial-1,asset-1,platform-1,kvm-1,kvm-port-1,ticket-1,,,,,,tag1 tag2\n" +
				"machine-2,at1,rack-2,serial-2,asset-2,,,,,model-2,cpu-2,drive-2,1000GB,128GB,tag3\n" +
				"machine-3,sfo36_os,rack-3,serial-3,asset-3,,,,,,,,,,tag4")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addMachine{newSpecsFile: tmpfile.Name()}
			reqs, err := c.parseMCSV()
			assert.NoErr(t, err)
			assert.That(t, len(reqs), should.Equal(3))

			// Browser machine
			assert.That(t, reqs[0].Machine.Name, should.Equal("machine-1"))
			assert.That(t, reqs[0].Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_SFO36_BROWSER))
			assert.That(t, reqs[0].Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, reqs[0].Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_SFO36_BROWSER.String())))
			assert.That(t, reqs[0].Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, reqs[0].Machine.AssetTag, should.Equal("asset-1"))
			assert.That(t, reqs[0].Machine.GetChromeBrowserMachine().ChromePlatform, should.Equal("platform-1"))
			assert.That(t, reqs[0].Machine.GetChromeBrowserMachine().GetKvmInterface().Kvm, should.Equal("kvm-1"))
			assert.That(t, reqs[0].Machine.GetChromeBrowserMachine().GetKvmInterface().PortName, should.Equal("kvm-port-1"))
			assert.That(t, reqs[0].Machine.GetChromeBrowserMachine().DeploymentTicket, should.Equal("ticket-1"))
			assert.Loosely(t, reqs[0].Machine.Tags, should.Match([]string{"tag1", "tag2"}))

			// Android machine
			assert.That(t, reqs[1].Machine.Name, should.Equal("machine-2"))
			assert.That(t, reqs[1].Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_AT1))
			assert.That(t, reqs[1].Machine.Location.Rack, should.Equal("rack-2"))
			assert.That(t, reqs[1].Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_AT1.String())))
			assert.That(t, reqs[1].Machine.SerialNumber, should.Equal("serial-2"))
			assert.That(t, reqs[1].Machine.AssetTag, should.Equal("asset-2"))
			assert.That(t, reqs[1].Machine.GetServerMachine().Model, should.Equal("model-2"))
			assert.That(t, reqs[1].Machine.GetServerMachine().CpuType, should.Equal("cpu-2"))
			assert.That(t, reqs[1].Machine.GetServerMachine().DriveModel, should.Equal("drive-2"))
			assert.That(t, reqs[1].Machine.GetServerMachine().Storage, should.Equal(int64(1000000000000)))
			assert.That(t, reqs[1].Machine.GetServerMachine().Memory, should.Equal(int64(128*1000*1000*1000)))
			assert.Loosely(t, reqs[1].Machine.Tags, should.Match([]string{"tag3"}))

			// ChromeOS machine
			assert.That(t, reqs[2].Machine.Name, should.Equal("machine-3"))
			assert.That(t, reqs[2].Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_SFO36_OS))
			assert.That(t, reqs[2].Machine.Location.Rack, should.Equal("rack-3"))
			assert.That(t, reqs[2].Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_SFO36_OS.String())))
			assert.That(t, reqs[2].Machine.SerialNumber, should.Equal("serial-3"))
			assert.That(t, reqs[2].Machine.AssetTag, should.Equal("asset-3"))
			assert.Loosely(t, reqs[2].Machine.GetChromeosMachine(), should.NotBeNil)
			assert.Loosely(t, reqs[2].Machine.Tags, should.Match([]string{"tag4"}))
		})

		t.Run("parse csv - missing required field", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,assettag,platform,kvm,kvmport,deploymentticket,model,cputype,drivemodel,storage,memory,tags\n" +
				"machine-1,,rack-1,,,,,,,,,,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("'zone' is required"))
		})

		t.Run("parse csv - invalid value", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,assettag,platform,kvm,kvmport,deploymentticket,model,cputype,drivemodel,storage,memory,tags\n" +
				"machine-1,invalid,rack-1,,,,,,,,,,,,")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("is not a valid zone name"))
		})

		t.Run("parse csv - mismatched header", func(t *ftt.Test) {
			content := []byte("name,zone,rack,invalid_header\n" +
				"machine-1,sfo36_os,rack-1,value")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("Error reading CSV header"))
		})
	})
}

func TestAddMachine_json(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddMachine json", t, func(t *ftt.Test) {
		t.Run("happy path", func(t *ftt.Test) {
			content := []byte(`{
				"name": "machine-json",
				"location": {
					"zone": "ZONE_SFO36_OS",
					"rack": "rack-json"
				},
				"serialNumber": "serial-json",
				"assetTag": "asset-json",
				"tags": ["tag-json"]
			}`)
			tmpfile, err := os.CreateTemp("", "test*.json")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addMachine{newSpecsFile: tmpfile.Name()}

			var machine ufspb.Machine
			err = utils.ParseJSONFile(c.newSpecsFile, &machine)
			assert.NoErr(t, err)
		})
	})
}
