// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kbqpb

import (
	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/karte/internal/scalars"
)

// Save takes in a failure and produces a record to be inserted into bigquery and
// an insertID used for best-effort deduplication.
//
// This is needed because we use the implementation of ValueSaver in the bigquery
// package and the method Save() is defined in the bigquery.ValueSaver interface.
func (f *Failure) Save() (row map[string]bigquery.Value, insertID string, err error) {
	if f == nil {
		return nil, "", errors.New("failure save: refusing to insert empty failure")
	}
	if f.GetName() == "" {
		return nil, "", errors.New("failure save: refusing to insert failure with empty name")
	}

	// NOTE: The NoDedupeID feature is experimental.
	insertID = bigquery.NoDedupeID

	row = make(map[string]bigquery.Value)
	row["name"] = f.GetName()
	row["swarming_task_id"] = f.GetSwarmingTaskId()
	row["buildbucket_id"] = f.GetBuildbucketId()
	row["device_id"] = f.GetDeviceId()
	row["device_name"] = f.GetDeviceName()
	row["device_state"] = f.GetDeviceState()
	row["device_model"] = f.GetDeviceModel()
	row["device_board"] = f.GetDeviceBoard()
	row["device_os_build"] = f.GetDeviceOsBuild()
	row["device_os_type"] = f.GetDeviceOsType()
	row["failure_type"] = f.GetFailureType()
	row["failure_reason"] = f.GetFailureReason()
	row["created_time"] = scalars.ConvertTimestampPtrToTime(f.GetCreatedTime())

	return
}
