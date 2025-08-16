// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"strings"
	"testing"
)

func TestCIPDBuildDeps(t *testing.T) {
	if !strings.Contains(cipdBuildDeps, cipdBuildDepsOnBestEffortPlatforms) {
		t.Errorf("cipdBuildDeps is not a superset of cipdBuildDepsOnBestEffortPlatforms (its version modified to suit best-effort platforms)")
	}
}
