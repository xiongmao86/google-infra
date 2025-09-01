// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androiddevicedb

import (
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

var (
	Id           = queryutils.NewColumn("id").Build()
	LabName      = queryutils.NewColumn("lab_name").Build()
	HostGroup    = queryutils.NewColumn("host_group").WithColumnType(queryutils.ColumnTypeArray).Build()
	RunTarget    = queryutils.NewColumn("run_target").Build()
	State        = queryutils.NewColumn("state").Build()
	HostName     = queryutils.NewColumn("hostname").Build()
	LabelsColumn = queryutils.NewColumn("labels").WithColumnType(
		queryutils.ColumnTypeJSONB).WithJSONFullPath(func(fields ...string) []string {
		pathComponents := []string{}
		pathComponents = append(pathComponents, fields...)
		//TODO: check with vaghinak the correct path
		// pathComponents = append(pathComponents, "Values")
		return pathComponents
	}).Build()

	AndroidDevicesTable = queryutils.NewTableBuilder("android_devices").WithColumns(
		Id,
		LabName,
		HostGroup,
		RunTarget,
		State,
		HostName,
	).Build()
)
