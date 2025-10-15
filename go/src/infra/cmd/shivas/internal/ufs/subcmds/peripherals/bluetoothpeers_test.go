// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package peripherals

import (
	"fmt"
	"sort"
	"testing"

	"github.com/golang/protobuf/proto"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	lab "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
)

// Mock ParseJSONFile for testing purposes
func mockParseJSONFile(filePath string, obj proto.Message) error {
	if filePath == "valid.json" {
		if p, ok := obj.(*lab.Peripherals); ok {
			p.BluetoothPeers = []*lab.BluetoothPeer{
				CreateBluetoothPeer("btp-json-1"),
				CreateBluetoothPeer("btp-json-2"),
			}
			return nil
		}
	}
	if filePath == "invalid.json" {
		return fmt.Errorf("json parse error")
	}
	return fmt.Errorf("file not found")
}

func TestCreateBluetoothPeer(t *testing.T) {
	t.Parallel()
	ftt.Run("TestCreateBluetoothPeer", t, func(t *ftt.Test) {
		t.Run("create a new bluetooth peer", func(t *ftt.Test) {
			hostname := "test-btp-host"
			btp := CreateBluetoothPeer(hostname)
			assert.Loosely(t, btp, should.NotBeNil)
			assert.Loosely(t, btp.GetRaspberryPi(), should.NotBeNil)
			assert.That(t, btp.GetRaspberryPi().GetHostname(), should.Equal(hostname))
			assert.That(t, btp.GetRaspberryPi().GetState(), should.Equal(lab.PeripheralState_UNKNOWN))
		})
	})
}

func TestCleanAndValidateFlags(t *testing.T) {
	t.Parallel()
	ftt.Run("TestCleanAndValidateFlags", t, func(t *ftt.Test) {
		// Save original ParseJSONFile and restore after tests
		oldParseJSONFile := parseJSONFile
		defer func() { parseJSONFile = oldParseJSONFile }()

		t.Run("missing dut name", func(t *ftt.Test) {
			c := &manageBTPsCmd{}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike(errDUTMissing))
		})

		t.Run("no hostnames provided", func(t *ftt.Test) {
			c := &manageBTPsCmd{dutName: "dut-1"}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike(errNoHostname))
		})

		t.Run("duplicate hostnames", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				dutName:   "dut-1",
				hostnames: []string{"host-1", "host-2", "host-1"},
			}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike(fmt.Sprintf("%s: %s", errDuplicateHostname, "host-1")))
		})

		t.Run("empty hostname", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				dutName:   "dut-1",
				hostnames: []string{"host-1", "", "host-2"},
			}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike(errEmptyHostname))
		})

		t.Run("valid hostnames", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				dutName:   "dut-1",
				hostnames: []string{"host-1", "host-2"},
			}
			err := c.cleanAndValidateFlags()
			assert.NoErr(t, err)
			assert.That(t, len(c.hostsMap), should.Equal(2))
			_, ok1 := c.hostsMap["host-1"]
			assert.That(t, ok1, should.BeTrue)
			_, ok2 := c.hostsMap["host-2"]
			assert.That(t, ok2, should.BeTrue)
		})

		t.Run("valid hostnames with leading/trailing spaces", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				dutName:   "dut-1",
				hostnames: []string{"  host-1  ", "host-2 "},
			}
			err := c.cleanAndValidateFlags()
			assert.NoErr(t, err)
			assert.That(t, len(c.hostsMap), should.Equal(2))
			_, ok1 := c.hostsMap["host-1"]
			assert.That(t, ok1, should.BeTrue)
			_, ok2 := c.hostsMap["host-2"]
			assert.That(t, ok2, should.BeTrue)
		})

		t.Run("json file parsing - happy path", func(t *ftt.Test) {
			parseJSONFile = mockParseJSONFile
			c := &manageBTPsCmd{
				dutName:      "dut-1",
				newSpecsFile: "valid.json",
			}
			err := c.cleanAndValidateFlags()
			assert.NoErr(t, err)
			assert.That(t, len(c.hostsMap), should.Equal(2))
			_, ok1 := c.hostsMap["btp-json-1"]
			assert.That(t, ok1, should.BeTrue)
			_, ok2 := c.hostsMap["btp-json-2"]
			assert.That(t, ok2, should.BeTrue)
		})

		t.Run("json file parsing - invalid json", func(t *ftt.Test) {
			parseJSONFile = mockParseJSONFile
			c := &manageBTPsCmd{
				dutName:      "dut-1",
				newSpecsFile: "invalid.json",
			}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("json parse error"))
		})

		t.Run("json file parsing - empty hostname in json", func(t *ftt.Test) {
			parseJSONFile = func(filePath string, obj proto.Message) error {
				if p, ok := obj.(*lab.Peripherals); ok {
					p.BluetoothPeers = []*lab.BluetoothPeer{
						CreateBluetoothPeer(""),
					}
					return nil
				}
				return nil
			}
			c := &manageBTPsCmd{
				dutName:      "dut-1",
				newSpecsFile: "empty_hostname.json",
			}
			err := c.cleanAndValidateFlags()
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("invalid BTP hostname"))
		})
	})
}

func TestAddBTPs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestAddBTPs", t, func(t *ftt.Test) {
		t.Run("add to empty list", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostsMap: map[string]*lab.BluetoothPeer{
					"host-1": CreateBluetoothPeer("host-1"),
					"host-2": CreateBluetoothPeer("host-2"),
				},
			}
			current := []*lab.BluetoothPeer{}
			newBTPs, err := c.addBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(2))
			sort.Slice(newBTPs, func(i, j int) bool {
				return newBTPs[i].GetRaspberryPi().GetHostname() < newBTPs[j].GetRaspberryPi().GetHostname()
			})
			assert.That(t, newBTPs[0].GetRaspberryPi().GetHostname(), should.Equal("host-1"))
			assert.That(t, newBTPs[1].GetRaspberryPi().GetHostname(), should.Equal("host-2"))
		})

		t.Run("add to existing list", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostsMap: map[string]*lab.BluetoothPeer{
					"host-3": CreateBluetoothPeer("host-3"),
				},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("host-1"),
				CreateBluetoothPeer("host-2"),
			}
			newBTPs, err := c.addBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(3))
			assert.That(t, newBTPs[0].GetRaspberryPi().GetHostname(), should.Equal("host-1"))
			assert.That(t, newBTPs[1].GetRaspberryPi().GetHostname(), should.Equal("host-2"))
			assert.That(t, newBTPs[2].GetRaspberryPi().GetHostname(), should.Equal("host-3"))
		})

		t.Run("add duplicate", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostsMap: map[string]*lab.BluetoothPeer{
					"host-1": CreateBluetoothPeer("host-1"),
				},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("host-1"),
				CreateBluetoothPeer("host-2"),
			}
			_, err := c.addBTPs(current)
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("BTP host host-1 already exists"))
		})
	})
}

func TestReplaceBTPs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestReplaceBTPs", t, func(t *ftt.Test) {
		t.Run("replace with new list returns new list", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostsMap: map[string]*lab.BluetoothPeer{
					"new-host-1": CreateBluetoothPeer("new-host-1"),
					"new-host-2": CreateBluetoothPeer("new-host-2"),
				},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("old-host-1"),
				CreateBluetoothPeer("old-host-2"),
			}
			newBTPs := c.replaceBTPs(current)
			assert.That(t, len(newBTPs), should.Equal(2))
			sort.Slice(newBTPs, func(i, j int) bool {
				return newBTPs[i].GetRaspberryPi().GetHostname() < newBTPs[j].GetRaspberryPi().GetHostname()
			})
			assert.That(t, newBTPs[0].GetRaspberryPi().GetHostname(), should.Equal("new-host-1"))
			assert.That(t, newBTPs[1].GetRaspberryPi().GetHostname(), should.Equal("new-host-2"))
		})

		t.Run("replace with empty list returns current", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostsMap: map[string]*lab.BluetoothPeer{},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("old-host-1"),
			}
			newBTPs := c.replaceBTPs(current)
			assert.That(t, len(newBTPs), should.Equal(len(current)))
		})
	})
}

func TestDeleteBTPs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestDeleteBTPs", t, func(t *ftt.Test) {
		t.Run("delete existing peers", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostnames: []string{"host-1"},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("host-1"),
				CreateBluetoothPeer("host-2"),
			}
			newBTPs, err := c.deleteBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(1))
			assert.That(t, newBTPs[0].GetRaspberryPi().GetHostname(), should.Equal("host-2"))
		})

		t.Run("delete multiple existing peers", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostnames: []string{"host-1", "host-3"},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("host-1"),
				CreateBluetoothPeer("host-2"),
				CreateBluetoothPeer("host-3"),
			}
			newBTPs, err := c.deleteBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(1))
			assert.That(t, newBTPs[0].GetRaspberryPi().GetHostname(), should.Equal("host-2"))
		})

		t.Run("attempt to delete non-existent peer", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostnames: []string{"non-existent-host"},
			}
			current := []*lab.BluetoothPeer{
				CreateBluetoothPeer("host-1"),
			}
			_, err := c.deleteBTPs(current)
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("BTP host non-existent-host does not exist"))
		})

		t.Run("delete from empty list", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				hostnames: []string{"host-1"},
			}
			current := []*lab.BluetoothPeer{}
			_, err := c.deleteBTPs(current)
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("BTP host host-1 does not exist"))
		})
	})
}

func containsBTP(btps []*lab.BluetoothPeer, hostname string) bool {
	for _, btp := range btps {
		if btp.GetRaspberryPi().GetHostname() == hostname {
			return true
		}
	}
	return false
}

func TestNewBTPs(t *testing.T) {
	t.Parallel()
	ftt.Run("TestNewBTPs", t, func(t *ftt.Test) {
		current := []*lab.BluetoothPeer{
			CreateBluetoothPeer("existing-1"),
			CreateBluetoothPeer("existing-2"),
		}

		t.Run("actionAdd", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				mode: actionAdd,
				hostsMap: map[string]*lab.BluetoothPeer{
					"new-1": CreateBluetoothPeer("new-1"),
				},
			}
			newBTPs, err := c.newBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(3))
			assert.That(t, containsBTP(newBTPs, "existing-1"), should.BeTrue)
			assert.That(t, containsBTP(newBTPs, "existing-2"), should.BeTrue)
			assert.That(t, containsBTP(newBTPs, "new-1"), should.BeTrue)
		})

		t.Run("actionReplace", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				mode: actionReplace,
				hostsMap: map[string]*lab.BluetoothPeer{
					"replaced-1": CreateBluetoothPeer("replaced-1"),
				},
			}
			newBTPs, err := c.newBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(1))
			assert.That(t, containsBTP(newBTPs, "replaced-1"), should.BeTrue)
		})

		t.Run("actionDelete", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				mode:      actionDelete,
				hostnames: []string{"existing-1"},
			}
			newBTPs, err := c.newBTPs(current)
			assert.NoErr(t, err)
			assert.That(t, len(newBTPs), should.Equal(1))
			assert.That(t, containsBTP(newBTPs, "existing-2"), should.BeTrue)
		})

		t.Run("unknown action", func(t *ftt.Test) {
			c := &manageBTPsCmd{
				mode: 999, // Unknown action
			}
			_, err := c.newBTPs(current)
			assert.Loosely(t, err, should.NotBeNil)
			assert.That(t, err, should.ErrLike("unknown action 999"))
		})
	})
}
