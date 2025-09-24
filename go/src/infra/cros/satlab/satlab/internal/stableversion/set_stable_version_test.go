// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stableversion

import (
	"testing"
)

func TestValidateBoardModelArgs(t *testing.T) {
	var tests = []struct {
		name string
		sv   setStableVersionRun
		err  bool
	}{
		{"All params", setStableVersionRun{board: "zork", model: "gumboz", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false, osType: "cros"}, false},
		{"Minimal required params", setStableVersionRun{board: "zork", model: "gumboz", isDesktop: false}, false},
		{"Lack of a board name", setStableVersionRun{model: "gumboz", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false}, true},
		{"Lack of a model name", setStableVersionRun{board: "zork", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false}, true},
		{"CrOS and true isDesktop", setStableVersionRun{board: "zork", model: "gumboz", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: true}, true},
		{"CrOS and osType androidos", setStableVersionRun{board: "zork", model: "gumboz", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", osType: "androidos"}, true},
		{"Android and false isDesktop", setStableVersionRun{board: "zork", model: "gumboz", os: "123456", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false}, true},
		{"Android and osType cros", setStableVersionRun{board: "zork", model: "gumboz", os: "123456", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", osType: "cros"}, true},
		{"empty os", setStableVersionRun{board: "zork", model: "gumboz", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false}, false},
		{"Using flex as a Partner", setStableVersionRun{board: "zork", model: "gumboz", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isFlex: true, isDesktop: false}, true},
		{"Partial version info", setStableVersionRun{board: "zork", model: "gumboz", os: "R115-15474.70.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false}, false},
		{"Android and osType androidos and false isDesktop", setStableVersionRun{board: "zork", model: "gumboz", os: "123456", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0", isDesktop: false, osType: "androidos"}, false},
	}
	for _, tt := range tests {
		tt.sv.osType = preprocessOSType(tt.sv.osType, tt.sv.isDesktop)
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.sv.validateBoardModelArgs()
			if tt.err && err == nil {
				t.Fatal("want an error for invalid args")
			}
			if !tt.err && err != nil {
				t.Fatalf("got an error (%s) for valid args", err.Error())
			}
		})
	}
}

func TestValidateHostnameArgs(t *testing.T) {
	var tests = []struct {
		name string
		sv   setStableVersionRun
		err  bool
	}{
		{"All required params", setStableVersionRun{hostname: "satlab-11111111-host1", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0"}, false},
		{"Lack of hostname", setStableVersionRun{os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", fwImage: "zork-firmware/R87-13434.819.0"}, true},
		{"Only hostname", setStableVersionRun{hostname: "satlab-11111111-host1"}, true},
		{"Only hostname with os", setStableVersionRun{hostname: "satlab-11111111-host1", os: "R115-15474.70.0"}, true},
		{"Hostname with os and flex", setStableVersionRun{hostname: "satlab-11111111-host1", os: "R115-15474.70.0", isFlex: true}, false},
		{"Flex with fw version", setStableVersionRun{hostname: "satlab-11111111-host1", os: "R115-15474.70.0", fw: "Google_Berknip.13434.356.0", isFlex: true}, true},
		{"Flex with fwImage version", setStableVersionRun{hostname: "satlab-11111111-host1", os: "R115-15474.70.0", fwImage: "zork-firmware/R87-13434.819.0", isFlex: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.sv.validateHostnameArgs()
			if tt.err && err == nil {
				t.Fatal("want an error for invalid args")
			}
			if !tt.err && err != nil {
				t.Errorf("got an error (%s) for valid args", err.Error())
			}
		})
	}
}
