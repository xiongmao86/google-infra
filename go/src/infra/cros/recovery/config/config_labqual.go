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
	conf := defaultLabqualConfiguration()
	switch ds {
	case tlw.DUTSetupType_CROS_ANDROID:
		conf.PlanNames = append(conf.PlanNames, []string{PlanCrOS}...)
		conf.Plans[PlanCrOS] = setAllowFail(mhRepairPlan(), false)
	}
	removeRecoveries(conf)
	return conf
}

func defaultLabqualConfiguration() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
		},
		Plans: map[string]*Plan{
			PlanCrOSBase: setAllowFail(crosBasePlan(basePlanTypeVerify), false),
		},
	}
}
