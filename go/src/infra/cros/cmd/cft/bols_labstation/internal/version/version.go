// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package version provides runner for version of CLI.
package version

import (
	"context"
	"log"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

// GetVersion returns a summary of the current executable's version information,
// falling back to "unknown" if build information is not available.
func GetVersion() string {
	if v, _, ok := common.Version(); ok {
		return v
	}
	return "unknown"
}

type versioner struct {
}

func New() *versioner {
	return &versioner{}
}

func (v *versioner) Run(ctx context.Context) error {
	log.Printf("Version: %q", GetVersion())
	return nil
}
