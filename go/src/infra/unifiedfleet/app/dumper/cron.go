// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"context"

	"github.com/golang/protobuf/ptypes/empty"

	api "go.chromium.org/infra/unifiedfleet/api/v1/cron"
)

type CronServerImpl struct {
	api.UnsafeCronServer
	acl func(context.Context, string) error
}

// TriggerCronJob triggers the given cron job to run. Fails if the Job is already running.
func (c *CronServerImpl) TriggerCronJob(ctx context.Context, job *api.TriggerCronJobReq) (*empty.Empty, error) {
	if err := c.acl(ctx, "TriggerCronJob"); err != nil {
		return nil, err
	}
	if err := job.Validate(); err != nil {
		return nil, err
	}
	return &empty.Empty{}, TriggerJob(job.JobName)
}
