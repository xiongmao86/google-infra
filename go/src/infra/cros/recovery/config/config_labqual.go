// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import "go.chromium.org/infra/cros/recovery/tlw"

// LabqualConfig provides config to verify lab qualification
// on devices setup.
func LabqualConfig(ds tlw.DUTSetupType) *Configuration {
	return customLabqualConfig(ds)
}

func customLabqualConfig(ds tlw.DUTSetupType) *Configuration {
	//conf := MHVerifyConfig(ds)
	conf := defaultLabqualConfiguration()
	switch ds {
	case tlw.DUTSetupType_ANDROID:
		// TODO: b/433569601 - change loadConfig Test in recovery.go
		conf.PlanNames = append(conf.PlanNames, []string{PlanAndroid}...)
		conf.Plans[PlanAndroid] = setAllowFail(androidRepairPlan(), false)
	case tlw.DUTSetupType_CLANK_ONLY:
		// TODO: b/433569601 - Update this config + change loadConfig Test in recovery.go
	case tlw.DUTSetupType_CROS_ANDROID:
		// TODO: b/433569601 - Update this config + change loadConfig Test in recovery.go
	}
	removeRecoveries(conf)
	return conf
}

func defaultLabqualConfiguration() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOSBase: setAllowFail(crosBasePlan(basePlanTypeVerify), false),
			PlanCrOS:     setAllowFail(mhRepairPlan(), false),
		},
	}
}
