// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duttopology

import (
	"fmt"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

type TradefedConfig struct {
	// CMDParams list of parameters, with key and value as separate elements.
	// Example: []string{"-c", "serial1", "-c", "serial2"}
	CMDParams []string
	// CombinedParams is a list where the key and value are one list element.
	// For example: []string{"-c serial1", "-c serial2"}
	CombinedParams []string
}

func NewTradefedConfig(serials []string, lsnexuses []*labapi.IpEndpoint, servos []*labapi.Servo) *TradefedConfig {
	tr := &TradefedConfig{
		CMDParams:      []string{},
		CombinedParams: []string{},
	}
	// Add device's serials.
	for _, s := range serials {
		tr.CMDParams = append(tr.CMDParams, "-s", s)
		tr.CombinedParams = append(tr.CombinedParams, "-s "+s)
	}
	const invocationDataParam = "--invocation-data"
	for _, lsnexus := range lsnexuses {
		if lsnexus == nil {
			continue
		}
		tr.CMDParams = append(tr.CMDParams,
			invocationDataParam, fmt.Sprintf("lsnexus_primary.host=%s", lsnexus.GetAddress()),
			invocationDataParam, fmt.Sprintf("lsnexus_primary.port=%d", lsnexus.GetPort()),
		)
		tr.CombinedParams = append(tr.CombinedParams,
			fmt.Sprintf("%s lsnexus_primary.host=%s", invocationDataParam, lsnexus.GetAddress()),
			fmt.Sprintf("%s lsnexus_primary.port=%d", invocationDataParam, lsnexus.GetPort()),
		)
	}
	// Servo is provided temporarily as testing is planned to be moved to LsNexus.
	for _, servo := range servos {
		addr := servo.GetServodAddress()
		if addr.GetAddress() == "" || addr.GetPort() == 0 {
			continue
		}
		tr.CMDParams = append(tr.CMDParams,
			invocationDataParam, fmt.Sprintf("servo.host=%s", addr.GetAddress()),
			invocationDataParam, fmt.Sprintf("servo.port=%d", addr.GetPort()),
		)
		tr.CombinedParams = append(tr.CombinedParams,
			fmt.Sprintf("%s servo.host=%s", invocationDataParam, addr.GetAddress()),
			fmt.Sprintf("%s servo.port=%d", invocationDataParam, addr.GetPort()),
		)
	}
	return tr
}
