// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package metrics defines custom tsmon metrics exported by Device Manager.
package metrics

import (
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
)

var (
	RepopulateCacheDeviceCount = metric.NewInt(
		"fleet_console/repopulate_cache/device/count",
		"Counts of devices affected by cache update actions",
		nil,
		field.String("project"),
		field.String("action"),
	)
)
