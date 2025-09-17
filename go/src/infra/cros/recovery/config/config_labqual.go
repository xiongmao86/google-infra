// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// TODO - test this prototype config to establish the AL Labqual workflow
//
// ALVerifyConfig provides config to verify lab qualification
// on AL devices setup.
func LabqualConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanAndroid,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:   setAllowFail(servoRepairPlan(), false),
			PlanAndroid: setAllowFail(mhRepairPlan(), false),
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}
