// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import "go.chromium.org/infra/cros/recovery/tlw"

// setAllowFail updates allowFail property and return plan.
func setAllowFail(p *Plan, allowFail bool) *Plan {
	p.AllowFail = allowFail
	return p
}

// CrosRepairConfig provides config for repair cros setup in the lab task.
func CrosRepairConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanDolos,
			PlanAMT,
			PlanServo,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanCrOS,
			PlanChameleon,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:         setAllowFail(servoRepairPlan(), true),
			PlanCrOSBase:      setAllowFail(crosBasePlan(basePlanTypeRepair), false),
			PlanCrOS:          setAllowFail(crosRepairPlan(), false),
			PlanChameleon:     setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer: setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:    setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:           setAllowFail(hmrRepairPlan(), true),
			PlanDolos:         setAllowFail(dolosRepairPlan(), true),
			PlanAMT:           setAllowFail(amtRepairPlan(), true),
			PlanPASIT:         setAllowFail(pasitRepairPlan(), true),
			PlanClosing:       setAllowFail(crosClosePlan(), true),
		}}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// CrosVerifyConfig provides config for verify testbed in the lab.
func CrosVerifyConfig(ds tlw.DUTSetupType) *Configuration {
	c := CrosRepairConfig(ds)
	conf := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanCrOS,
		},
		Plans: make(map[string]*Plan),
	}
	// remove all plans except required.
	for _, pn := range conf.PlanNames {
		conf.Plans[pn] = c.GetPlans()[pn]
	}
	// Override cros plan.
	conf.Plans[PlanCrOSBase] = setAllowFail(crosBasePlan(basePlanTypeVerify), false)
	removeRecoveries(conf)
	return conf
}

// CrosRepairWithDeepRepairConfig provides config for combination of deep repair + normal repair.
func CrosRepairWithDeepRepairConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanDolos,
			PlanAMT,
			PlanServoDeepRepair,
			PlanCrOSDeepRepair,
			PlanServo,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanCrOS,
			PlanChameleon,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServoDeepRepair: setAllowFail(deepRepairServoPlan(), true),
			// We allow CrOSDeepRepair to fail(so the task continue) as some of actions in it may result to a later normal repair success.
			PlanCrOSDeepRepair: setAllowFail(deepRepairCrosPlan(), true),
			PlanServo:          setAllowFail(servoRepairPlan(), true),
			PlanCrOSBase:       setAllowFail(crosBasePlan(basePlanTypeRepair), false),
			PlanCrOS:           setAllowFail(crosRepairPlan(), false),
			PlanChameleon:      setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer:  setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:     setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:            setAllowFail(hmrRepairPlan(), true),
			PlanDolos:          setAllowFail(dolosRepairPlan(), true),
			PlanAMT:            setAllowFail(amtRepairPlan(), true),
			PlanPASIT:          setAllowFail(pasitRepairPlan(), true),
			PlanClosing:        setAllowFail(crosClosePlan(), true),
		}}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// MHRepairConfig provides config for repair AndroidOS setup.
func MHRepairConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanDolos,
			PlanAMT,
			PlanServo,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanCrOS,
			PlanChameleon,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:         setAllowFail(servoRepairPlan(), true),
			PlanCrOSBase:      setAllowFail(crosBasePlan(basePlanTypeRepair), false),
			PlanCrOS:          setAllowFail(mhRepairPlan(), false),
			PlanChameleon:     setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer: setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:    setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:           setAllowFail(hmrRepairPlan(), true),
			PlanDolos:         setAllowFail(dolosRepairPlan(), true),
			PlanAMT:           setAllowFail(amtRepairPlan(), true),
			PlanPASIT:         setAllowFail(pasitRepairPlan(), true),
			PlanClosing:       setAllowFail(crosClosePlan(), true),
		},
	}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY || ds == tlw.DUTSetupType_ANDROID {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// MHVerifyConfig provides config for verify AndroidOS setup.
func MHVerifyConfig(ds tlw.DUTSetupType) *Configuration {
	c := MHRepairConfig(ds)
	conf := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanCrOS,
		},
		Plans: make(map[string]*Plan),
	}
	// remove all plans except required.
	for _, pn := range conf.PlanNames {
		conf.Plans[pn] = c.GetPlans()[pn]
	}
	// Override cros plan.
	conf.Plans[PlanCrOSBase] = setAllowFail(crosBasePlan(basePlanTypeVerify), false)
	removeRecoveries(conf)
	return conf
}

// MHRepairWithDeepRepairConfig provides config for combination of deep repair + normal repair.
func MHRepairWithDeepRepairConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanDolos,
			PlanAMT,
			PlanServoDeepRepair,
			PlanCrOSDeepRepair,
			PlanServo,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanCrOS,
			PlanChameleon,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServoDeepRepair: setAllowFail(deepRepairServoPlan(), true),
			// We allow DeepRepair to fail(so the task continue) as some of actions in it may result to a later normal repair success.
			PlanCrOSDeepRepair: setAllowFail(deepMHRepairCrosPlan(), true),
			PlanServo:          setAllowFail(servoRepairPlan(), true),
			PlanCrOSBase:       setAllowFail(crosBasePlan(basePlanTypeRepair), false),
			PlanCrOS:           setAllowFail(mhRepairPlan(), false),
			PlanChameleon:      setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer:  setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:     setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:            setAllowFail(hmrRepairPlan(), true),
			PlanDolos:          setAllowFail(dolosRepairPlan(), true),
			PlanAMT:            setAllowFail(amtRepairPlan(), true),
			PlanPASIT:          setAllowFail(pasitRepairPlan(), true),
			PlanClosing:        setAllowFail(crosClosePlan(), true),
		}}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// CrosDeployConfig provides config for deploy cros setup in the lab.
func CrosDeployConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanServoFwUpdate,
			PlanDolos,
			PlanAMT,
			PlanServo,
			PlanCrOSDeploy,
			PlanCrOS,
			PlanChameleon,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:         setAllowFail(servoRepairPlan(), false),
			PlanServoFwUpdate: setAllowFail(servoPreDeployPlan(), false),
			PlanCrOSDeploy:    setAllowFail(crosDeployPlan(), false),
			PlanCrOSBase:      setAllowFail(crosBasePlan(basePlanTypeDeploy), false),
			PlanCrOS:          setAllowFail(crosRepairPlan(), false),
			PlanChameleon:     setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer: setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:    setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:           setAllowFail(hmrRepairPlan(), true),
			PlanDolos:         setAllowFail(dolosRepairPlan(), true),
			PlanAMT:           setAllowFail(amtRepairPlan(), true),
			PlanPASIT:         setAllowFail(pasitRepairPlan(), true),
			PlanClosing:       setAllowFail(crosClosePlan(), true),
		},
	}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// MHDeployConfig provides config for deploy cros setup in the MH.
func MHDeployConfig(ds tlw.DUTSetupType) *Configuration {
	c := &Configuration{
		PlanNames: []string{
			PlanCrOSBase,
			PlanServoFwUpdate,
			PlanDolos,
			PlanAMT,
			PlanServo,
			PlanCrOSDeploy,
			PlanCrOS,
			PlanChameleon,
			PlanBluetoothPeer,
			PlanWifiRouter,
			PlanHMR,
			PlanPASIT,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:         setAllowFail(servoRepairPlan(), false),
			PlanServoFwUpdate: setAllowFail(servoPreDeployPlan(), false),
			PlanCrOSDeploy:    setAllowFail(mhDeployPlan(), false),
			PlanCrOSBase:      setAllowFail(crosBasePlan(basePlanTypeDeploy), false),
			PlanCrOS:          setAllowFail(mhRepairPlan(), false),
			PlanChameleon:     setAllowFail(chameleonPlan(), true),
			PlanBluetoothPeer: setAllowFail(btpeerRepairPlan(), true),
			PlanWifiRouter:    setAllowFail(wifiRouterRepairPlan(), true),
			PlanHMR:           setAllowFail(hmrRepairPlan(), true),
			PlanDolos:         setAllowFail(dolosRepairPlan(), true),
			PlanAMT:           setAllowFail(amtRepairPlan(), true),
			PlanPASIT:         setAllowFail(pasitRepairPlan(), true),
			PlanClosing:       setAllowFail(crosClosePlan(), true),
		},
	}
	// Browser does not need many plans.
	if ds == tlw.DUTSetupType_CROS_BROWSER || ds == tlw.DUTSetupType_CLANK_ONLY {
		simplifyConfigurationForBrowser(c)
	}
	return c
}

// crosClosePlan provides plan to close cros repair/deploy tasks.
func crosClosePlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Update AMT state",
			"Update peripheral wifi state",
			"Update wifi router features",
			"Update chameleon state for chameleonless dut",
			"Update DUT state based on servo state",
			"Update DUT state for failures more than threshold",
			"Update cellular modem state for non-cellular pools",
			"Detect and report repair failure",
			"Close Servo-host",
		},
		Actions: crosRepairClosingActions(),
	}
}
