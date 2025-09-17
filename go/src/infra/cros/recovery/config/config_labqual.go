// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// TODO - test this prototype config to establish the AL Labqual workflow
//
// ALVerifyConfig provides config to verify lab qualification
// on AL devices setup.
func LabqualConfig() *Configuration {
	androidPlan := labqualPlan()
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanAndroid,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:   setAllowFail(servoRepairPlan(), false),
			PlanAndroid: setAllowFail(androidPlan, false),
			PlanClosing: setAllowFail(androidClosePlan(), true),
		},
	}
}

// TODO: b/433569601 - Remove ChromeOS-only related actions
func labqualPlan() *Plan {
	plan := mhRepairPlan()
	actions := plan.GetActions()
	// Deleting-Nothing Call
	delete(actions, "")
	return &Plan{
		CriticalActions: plan.GetCriticalActions(),
		Actions:         actions,
	}
}
