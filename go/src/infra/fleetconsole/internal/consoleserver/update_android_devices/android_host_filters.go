// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import "go.chromium.org/infra/fleetconsole/internal/utils"

const (
	// Labs
	atcLab = "atc"
	acsLab = "acs"
	mtvLab = "mtv"
	sjcLab = "sjc"
)

// Host groups
var mtvAllowedHostGroups = utils.NewSet(
	"adapt:1600",
	"adapt:900",
)

var sjcHostGroupsToExclude = utils.NewSet(
	"wear:r11_platform_syshealth",
	"wear:ate-cw-standalone-common-tf",
	"wear:seluna_power_platform_ff_sa",
	"wear:seluna_power_platform_ff",
)

// labFilters maps a lab name to a function that determines if a host from that lab should be processed.
var labFilters = map[string]func(hostGroup []string) bool{
	atcLab: func(_ []string) bool { return true },
	acsLab: func(_ []string) bool { return true },
	mtvLab: func(hostGroup []string) bool {
		for _, hg := range hostGroup {
			if mtvAllowedHostGroups.Contains(hg) {
				return true
			}
		}
		return false
	},
	sjcLab: func(hostGroup []string) bool {
		for _, hg := range hostGroup {
			if sjcHostGroupsToExclude.Contains(hg) {
				return false
			}
		}
		return true
	},
}

// shouldProcessHost checks if a host meets the criteria to be processed.
func shouldProcessHost(labName string, hostGroup []string) bool {
	if filter, ok := labFilters[labName]; ok {
		return filter(hostGroup)
	}
	return false
}
