// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duttopology

import (
	"log"
	"testing"

	"github.com/google/go-cmp/cmp"
	"gopkg.in/yaml.v2"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// TestGenerateConfigs verifies the Mobly config generation.
func TestGenerateConfigs(t *testing.T) {
	tests := []struct {
		name     string
		expected MoblyTestConfig
		serials  []string
		devices  []*labapi.Dut
		metadata []*api.Arg
		lsnexues map[string]string
	}{
		{
			name:    "full_config",
			serials: []string{"SERIAL_1", "SERIAL_2"},
			metadata: []*api.Arg{
				{
					Flag:  "test-params",
					Value: "foo:bar,foo2:bar2",
				},
				{
					Flag:  "openwrt-params",
					Value: "skip_init_reboot:True,primary-router,primary-pcap",
				},
				{
					Flag:  "bpi-openwrt-params",
					Value: "skip_init_reboot:False,secondary-router,secondary-pcap",
				},
				{
					Flag:  "btreference-params",
					Value: "fake_global_param:True,primary-btpeer1,fake_peer1_param:False,primary-btpeer2,primary-btpeer3,primary-btpeer4",
				},
				{
					Flag:  "extra-test-params",
					Value: "passport_switch_service_host:10.0.0.2,passport_switch_service_port:12345",
				},
				{
					Flag:  "passport-params",
					Value: "foo:bar,foo2:bar2",
				},
				{
					Flag:  "chameleon-params",
					Value: "foo:bar,foo2:bar2",
				},
				{
					Flag:  "starfish-params",
					Value: "foo:bar,foo2:bar2",
				},
				{
					Flag:  "starfish.carrier",
					Value: "VERIZON",
				},
				{
					// Test with driverArg: prefix that gets added when passed from ABTD
					Flag:  "driverArg:extra-test-params",
					Value: "foo8:bar8,foo9:bar9",
				},
			},
			devices: []*labapi.Dut{
				{
					DutType: &labapi.Dut_Chromeos{
						Chromeos: &labapi.Dut_ChromeOS{
							BluetoothPeers: []*labapi.BluetoothPeer{
								{
									Hostname: "SERIAL_1-btpeer1",
								},
								{
									Hostname: "SERIAL_1-btpeer2",
								},
								{
									Hostname: "SERIAL_1-btpeer5",
								},
							},
							Wifi: &labapi.Wifi{
								WifiRouters: []*labapi.WifiRouter{
									{
										Hostname:   "SERIAL_1-router",
										DeviceType: labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT,
									},
									{
										Hostname:   "SERIAL_1-foo",
										DeviceType: labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT,
									},
									{
										Hostname:   "SERIAL_1-pcap",
										DeviceType: labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT,
									},
								},
							},
							Cellular: &labapi.Cellular{
								Carrier: "VERIZON",
							},
							ModemInfo: &labapi.ModemInfo{
								Type:           labapi.ModemType_MODEM_TYPE_LCUK54,
								Imei:           "123456789",
								SupportedBands: "1,2,3,4,5",
								SimCount:       2,
								ModelVariant:   "test_variant",
							},
							SimInfos: []*labapi.SIMInfo{
								{
									SlotId: 1,
									Type:   *labapi.SIMType_SIM_UNKNOWN.Enum(),
									ProfileInfo: []*labapi.SIMProfileInfo{
										{
											Iccid:       "1",
											SimPin:      "1111",
											SimPuk:      "49830420",
											CarrierName: *labapi.NetworkProvider_NETWORK_TMOBILE.Enum(),
											OwnNumber:   "123456789",
										},
									},
								},
								{
									SlotId: 2,
									Type:   *labapi.SIMType_SIM_PHYSICAL.Enum(),
									ProfileInfo: []*labapi.SIMProfileInfo{
										{
											Iccid:       "2",
											SimPin:      "2222",
											SimPuk:      "49830420",
											CarrierName: *labapi.NetworkProvider_NETWORK_ATT.Enum(),
											OwnNumber:   "987654321",
										},
									},
								},
							},
							PasitHost: &labapi.PasitHost{
								Devices: []*labapi.PasitHost_Device{
									{
										Id:   "SERIAL_1",
										Type: labapi.PasitHost_Device_DUT,
									},
									{
										Id:   "dock_switch",
										Type: labapi.PasitHost_Device_SWITCH_FIXTURE,
									},
									{
										Id:   "dock_1",
										Type: labapi.PasitHost_Device_DOCKING_STATION,
									},
									{
										Id:   "hdmi_switch",
										Type: labapi.PasitHost_Device_SWITCH_FIXTURE,
									},
									{
										Id:   "monitor_1",
										Type: labapi.PasitHost_Device_MONITOR,
									},
									{
										Id:   "dp_switch",
										Type: labapi.PasitHost_Device_SWITCH_FIXTURE,
									},
									{
										Id:   "monitor_2",
										Type: labapi.PasitHost_Device_MONITOR,
									},
									{
										Id:   "eth_switch",
										Type: labapi.PasitHost_Device_SWITCH_FIXTURE,
									},
									{
										Id:   "network_1",
										Type: labapi.PasitHost_Device_NETWORK,
									},
								},
								Connections: []*labapi.PasitHost_Connection{
									{
										Type:     "USBC",
										ParentId: "SERIAL_1",
										ChildId:  "dock_switch",
									},
									{
										Type:     "USBC",
										ParentId: "dock_Switch",
										ChildId:  "dock_1",
									},
									{
										Type:     "HDMI",
										ParentId: "dock_1",
										ChildId:  "dp_switch",
									},
									{
										Type:     "HDMI",
										ParentId: "dp_switch",
										ChildId:  "monitor_2",
									},
									{
										Type:     "HDMI",
										ParentId: "hdmi_switch",
										ChildId:  "monitor_1",
									},
									{
										Type:     "HDMI",
										ParentId: "dock_1",
										ChildId:  "hdmi_switch",
									},
									{
										Type:     "ETHERNET",
										ParentId: "dock_1",
										ChildId:  "eth_switch",
									},
									{
										Type:     "ETHERNET",
										ParentId: "eth_switch",
										ChildId:  "network_1",
									},
								},
							},
							Chameleon: &labapi.Chameleon{
								Hostname: "dut-chameleon",
							},
						},
					},
				},
				{
					DutType: &labapi.Dut_Chromeos{
						Chromeos: &labapi.Dut_ChromeOS{
							Wifi: &labapi.Wifi{
								WifiRouters: []*labapi.WifiRouter{
									{
										Hostname:   "SERIAL_2-router",
										DeviceType: labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT,
										Model:      BpiOpenWrtModel,
									},
									{
										Hostname:   "SERIAL_2-pcap",
										DeviceType: labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT,
										Model:      BpiOpenWrtModel,
									},
								},
							},
						},
					},
				},
			},
			lsnexues: map[string]string{
				"lsnexus_device1":         "lsnexus_primary",
				"lsnexus_companiondevice": "lsnexus_companion_1:2345",
			},
			expected: fullConfig,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := NewMoblyConfig(log.Default(), test.serials, test.metadata, test.devices, test.lsnexues)
			// Convert to yaml to make it easier to compare.
			yamlWant, err := yaml.Marshal(&test.expected)
			if err != nil {
				panic(err)
			}
			yamlGot, err := yaml.Marshal(config)
			if err != nil {
				panic(err)
			}
			if diff := cmp.Diff(string(yamlGot), string(yamlWant)); diff != "" {
				t.Errorf("Got unexpected argument from NewMoblyConfig (-got +want):\n%s\n%v\n--\n%v\n", string(yamlGot), string(yamlWant), diff)
			}
		})
	}
}

// TestGenerateConfigs verifies the Mobly config generation does not crash
// if Metadata is nil.
func TestGenerateConfigsNoMetadata(t *testing.T) {
	lsnexues := map[string]string{
		"lsnexus_device1":         "lsnexus_primary",
		"lsnexus_companiondevice": "lsnexus_companion_1:2345",
	}
	expected := &MoblyTestConfig{
		TestBeds: []*TestBed{
			{
				Name: "LocalTestBed",
				Controllers: &Controllers{
					BpiOpenWrtDevices: []*BpiOpenWrtDevice{},
					OpenWrtDevices:    []*OpenWrtDevice{},
					AndroidDevices:    []*AndroidDevice{},
					BtReferenceDevice: []*BtReferenceDevice{},
					ChameleonDevice:   []*ChameleonDevice{},
				},
				TestParams: &TestParams{
					Params: paramMap{
						"lsnexus_device1":         "lsnexus_primary",
						"lsnexus_companiondevice": "lsnexus_companion_1:2345",
					},
				},
			},
		},
	}

	config := NewMoblyConfig(log.Default(), nil, nil, nil, lsnexues)
	if diff := cmp.Diff(config, expected); diff != "" {
		t.Errorf("Got unexpected argument from NewMoblyConfig (-got +want):\n%s", diff)
	}
}
