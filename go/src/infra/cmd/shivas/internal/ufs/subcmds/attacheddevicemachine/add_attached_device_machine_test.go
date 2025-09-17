// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package attacheddevicemachine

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

func TestAddAttachedDeviceMachineParseArgs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddAttachedDeviceMachineParseArgs", t, func(t *ftt.Test) {
		t.Run("", func(t *ftt.Test) {
			c := &addAttachedDeviceMachine{
				machineName:   "machine-1",
				zoneName:      "at1",
				rackName:      "rack-1",
				serialNumber:  "serial-1",
				manufacturer:  "man-1",
				deviceType:    "android_phone",
				buildTarget:   "build-target-1",
				model:         "model-1",
				tags:          []string{"tag1", "tag2"},
				storageCap:    "128GB",
				simTypes:      []string{"physical", "esim"},
				batteryStatus: "physical",
			}
			req := &ufsAPI.MachineRegistrationRequest{}
			c.parseArgs(req)
			assert.That(t, req.Machine.Name, should.Equal("machine-1"))
			assert.That(t, req.Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_AT1))
			assert.That(t, req.Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, req.Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_AT1.String())))
			assert.That(t, req.Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Manufacturer, should.Equal("man-1"))
			assert.That(t, req.Machine.GetAttachedDevice().DeviceType, should.Equal(ufspb.AttachedDeviceType_ATTACHED_DEVICE_TYPE_ANDROID_PHONE))
			assert.That(t, req.Machine.GetAttachedDevice().BuildTarget, should.Equal("build-target-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Model, should.Equal("model-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Storage.Capacity, should.Equal(int64(128000000000)))
			assert.That(t, req.Machine.GetAttachedDevice().Sim.Types, should.Match([]ufspb.AttachedDevice_SIM_SIMType{ufspb.AttachedDevice_SIM_SIM_TYPE_PHYSICAL, ufspb.AttachedDevice_SIM_SIM_TYPE_ESIM}))
			assert.That(t, req.Machine.GetAttachedDevice().BatteryStatus, should.Equal(ufspb.AttachedDevice_BATTERY_STATUS_PHYSICAL))
			assert.Loosely(t, req.Machine.Tags, should.Match([]string{"tag1", "tag2"}))
		})
	})
}

func TestAddAttachedDeviceMachineValidateArgs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    *addAttachedDeviceMachine
	}{
		{
			name: "validate args - no name",
			c:    &addAttachedDeviceMachine{},
		},
		{
			name: "validate args - no zone",
			c:    &addAttachedDeviceMachine{machineName: "machine-1"},
		},
		{
			name: "validate args - invalid zone",
			c: &addAttachedDeviceMachine{
				machineName: "machine-1",
				zoneName:    "invalid",
			},
		},
		{
			name: "validate args - file and name",
			c: &addAttachedDeviceMachine{
				newSpecsFile: "file.csv",
				machineName:  "machine-1",
			},
		},
		{
			name: "validate args - no serial",
			c: &addAttachedDeviceMachine{
				machineName: "machine-1",
				zoneName:    "sfo36_os",
			},
		},
		{
			name: "validate args - no manufacturer",
			c: &addAttachedDeviceMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				serialNumber: "serial-1",
			},
		},
		{
			name: "validate args - no device type",
			c: &addAttachedDeviceMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				serialNumber: "serial-1",
				manufacturer: "man-1",
			},
		},
		{
			name: "validate args - invalid device type",
			c: &addAttachedDeviceMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				serialNumber: "serial-1",
				manufacturer: "man-1",
				deviceType:   "invalid",
			},
		},
		{
			name: "validate args - no model",
			c: &addAttachedDeviceMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				serialNumber: "serial-1",
				manufacturer: "man-1",
				deviceType:   "apple_phone",
			},
		},
		{
			name: "validate args - invalid battery status",
			c: &addAttachedDeviceMachine{
				machineName:   "machine-1",
				zoneName:      "sfo36_os",
				serialNumber:  "serial-1",
				manufacturer:  "man-1",
				deviceType:    "apple_phone",
				model:         "model-1",
				batteryStatus: "invalid",
			},
		},
		{
			name: "validate args - invalid sim type",
			c: &addAttachedDeviceMachine{
				machineName:  "machine-1",
				zoneName:     "sfo36_os",
				serialNumber: "serial-1",
				manufacturer: "man-1",
				deviceType:   "apple_phone",
				model:        "model-1",
				simTypes:     []string{"invalid"},
			},
		},
	}
	ftt.Run("TestAddAttachedDeviceMachineValidateArgs", t, func(t *ftt.Test) {
		for _, tt := range cases {
			t.Run(tt.name, func(t *ftt.Test) {
				err := tt.c.validateArgs()
				assert.Loosely(t, err, should.NotBeNil)
			})
		}
	})
}

func TestAddAttachedDeviceMachineParseMCSV(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddAttachedDeviceMachineParseMCSV", t, func(t *ftt.Test) {
		t.Run("happy path", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,manufacturer,devicetype,buildtarget,model,revision,chipid,imei1,imei2,batterystatus,storageman,storagecap,simtypes,simeid,tags\n" +
				"machine-1,sfo36_os,rack-1,serial-1,man-1,apple_phone,build-target-1,model-1,rev-1,chip-1,imei1-1,imei2-1,physical,storage-man-1,128GB,physical esim,eid-1,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceMachine{newSpecsFile: tmpfile.Name()}
			reqs, err := c.parseMCSV()
			assert.NoErr(t, err)
			assert.That(t, len(reqs), should.Equal(1))

			req := reqs[0]
			assert.That(t, req.Machine.Name, should.Equal("machine-1"))
			assert.That(t, req.Machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_SFO36_OS))
			assert.That(t, req.Machine.Location.Rack, should.Equal("rack-1"))
			assert.That(t, req.Machine.Realm, should.Equal(ufsUtil.ToUFSRealm(ufspb.Zone_ZONE_SFO36_OS.String())))
			assert.That(t, req.Machine.SerialNumber, should.Equal("serial-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Manufacturer, should.Equal("man-1"))
			assert.That(t, req.Machine.GetAttachedDevice().DeviceType, should.Equal(ufspb.AttachedDeviceType_ATTACHED_DEVICE_TYPE_APPLE_PHONE))
			assert.That(t, req.Machine.GetAttachedDevice().BuildTarget, should.Equal("build-target-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Model, should.Equal("model-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Revision, should.Equal("rev-1"))
			assert.That(t, req.Machine.GetAttachedDevice().ChipId, should.Equal("chip-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Imei1, should.Equal("imei1-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Imei2, should.Equal("imei2-1"))
			assert.That(t, req.Machine.GetAttachedDevice().BatteryStatus, should.Equal(ufspb.AttachedDevice_BATTERY_STATUS_PHYSICAL))
			assert.That(t, req.Machine.GetAttachedDevice().Storage.Manufacturer, should.Equal("storage-man-1"))
			assert.That(t, req.Machine.GetAttachedDevice().Storage.Capacity, should.Equal(int64(128000000000)))
			assert.That(t, req.Machine.GetAttachedDevice().Sim.Types, should.Match([]ufspb.AttachedDevice_SIM_SIMType{ufspb.AttachedDevice_SIM_SIM_TYPE_PHYSICAL, ufspb.AttachedDevice_SIM_SIM_TYPE_ESIM}))
			assert.That(t, req.Machine.GetAttachedDevice().Sim.Eid, should.Equal("eid-1"))
			assert.Loosely(t, req.Machine.Tags, should.Match([]string{"tag1", "tag2"}))
		})

		t.Run("missing required field", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,manufacturer,devicetype,buildtarget,model,revision,chipid,imei1,imei2,batterystatus,storageman,storagecap,simtypes,simeid,tags\n" +
				"machine-1,sfo36_os,,serial-1,man-1,apple_phone,build-target-1,model-1,rev-1,chip-1,imei1-1,imei2-1,physical,storage-man-1,128GB,physical esim,eid-1,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.That(t, err, should.ErrLike("Error in line 0.\nNeed rack to create as asset. rack"))
		})

		t.Run("invalid value", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,manufacturer,devicetype,buildtarget,model,revision,chipid,imei1,imei2,batterystatus,storageman,storagecap,simtypes,simeid,tags\n" +
				"machine-1,invalid,rack-1,serial-1,man-1,apple_phone,build-target-1,model-1,rev-1,chip-1,imei1-1,imei2-1,physical,storage-man-1,128GB,physical esim,eid-1,tag1 tag2")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.That(t, err, should.ErrLike("Error in line 0.\ninvalid is not a valid zone name."))
		})

		t.Run("mismatched header", func(t *ftt.Test) {
			content := []byte("name,zone,rack,serial,manufacturer,devicetype,buildtarget,model,revision,chipid,imei1,imei2,batterystatus,storageman,storagecap,simtypes,simeid,tags,extra\n" +
				"machine-1,sfo36_os,rack-1,serial-1,man-1,apple_phone,build-target-1,model-1,rev-1,chip-1,imei1-1,imei2-1,physical,storage-man-1,128GB,physical esim,eid-1,tag1 tag2,extra")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			c := &addAttachedDeviceMachine{newSpecsFile: tmpfile.Name()}
			_, err = c.parseMCSV()
			assert.That(t, err, should.ErrLike("Error reading CSV header: Unexpected header extra"))
		})
	})
}

func TestAddAttachedDeviceMachine_json(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddAttachedDeviceMachine json", t, func(t *ftt.Test) {
		content := []byte(`{
			"name": "machine-json",
			"location": {
				"zone": "ZONE_AT1",
				"rack": "rack-json"
			},
			"serialNumber": "serial-json",
			"attached_device": {
				"manufacturer": "man-json",
				"deviceType": "ATTACHED_DEVICE_TYPE_ANDROID_PHONE",
				"model": "model-json"
			}
		}`)
		tmpfile, err := os.CreateTemp("", "test*.json")
		assert.NoErr(t, err)
		defer os.Remove(tmpfile.Name())
		_, err = tmpfile.Write(content)
		assert.NoErr(t, err)
		err = tmpfile.Close()
		assert.NoErr(t, err)

		c := &addAttachedDeviceMachine{newSpecsFile: tmpfile.Name()}

		var machine ufspb.Machine
		err = utils.ParseJSONFile(c.newSpecsFile, &machine)
		assert.NoErr(t, err)
		assert.That(t, machine.Name, should.Equal("machine-json"))
		assert.That(t, machine.Location.Zone, should.Equal(ufspb.Zone_ZONE_AT1))
		assert.That(t, machine.Location.Rack, should.Equal("rack-json"))
		assert.That(t, machine.SerialNumber, should.Equal("serial-json"))
		assert.That(t, machine.GetAttachedDevice().Manufacturer, should.Equal("man-json"))
		assert.That(t, machine.GetAttachedDevice().DeviceType, should.Equal(ufspb.AttachedDeviceType_ATTACHED_DEVICE_TYPE_ANDROID_PHONE))
		assert.That(t, machine.GetAttachedDevice().Model, should.Equal("model-json"))
	})
}
