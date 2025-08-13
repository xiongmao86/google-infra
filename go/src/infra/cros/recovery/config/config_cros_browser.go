// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// simplifyConfigurationForBrowser removes extra plan from configs.
// Some peripherals are not used by browser so we do not need them in configs.
func simplifyConfigurationForBrowser(c *Configuration) {
	extraPlans := map[string]bool{
		PlanChameleon:     true,
		PlanBluetoothPeer: true,
		PlanWifiRouter:    true,
		PlanHMR:           true,
		PlanDolos:         true,
		PlanAMT:           true,
		PlanPASIT:         true,
	}
	var npl []string
	for _, pn := range c.PlanNames {
		if extraPlans[pn] {
			continue
		}
		npl = append(npl, pn)
	}
	c.PlanNames = npl
	for pn := range extraPlans {
		delete(c.Plans, pn)
	}
}
