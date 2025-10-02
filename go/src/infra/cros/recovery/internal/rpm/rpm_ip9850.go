// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package rpm wraps xmlrpc communications to rpm service.
package rpm

import (
	"context"
	"errors"
)

// setPowerStateIP9850 sets power state for IPPower 9850 RPM over HTTP based on RPMPowerRequest.
// https://www.aviosys.com/products/9850.php
func setPowerStateIP9850(ctx context.Context, req *RPMPowerRequest) error {
	return errors.New("Not implemented")
}
