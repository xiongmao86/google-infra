// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package admintask provides functions for scheduling admin tasks.
package admintask

import (
	"context"
	"fmt"

	luciauth "go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"

	"go.chromium.org/infra/libs/fleet/device"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	ClientTag = "client:fleet-admin-lib"
)

func (c *Client) ScheduleRepairTask(
	ctx context.Context,
	t *RepairTaskRequest,
) (result *ScheduleTaskResult, err error) {

	builderName, taskName := t.getBuilderAndTaskName()

	hive := ufsUtil.GetHiveForDut(t.UnitName, getHive(ctx, c.UFSClient, t.UnitName))
	realBuilderName := buildbucket.BuilderNamePerHive(builderName, hive)

	c.InventoryNamespace = readContextNamespace(ctx, ufsUtil.OSNamespace)
	if c.InventoryNamespace == ufsUtil.OSPartnerNamespace {
		// Partner do not have options with stable version.
		c.AdminServiceAddress = ""
	}

	di, err := device.GetDeviceInfo(ctx, c.UFSClient, t.UnitName)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get device info").Err()
	}

	tags := make([]string, len(t.ExtraTags))
	copy(tags, t.ExtraTags)

	var userEmail string
	if user := auth.CurrentUser(ctx); user != nil && user.Email != "" {
		userEmail = user.Email
	} else if c.AuthOptions != nil {
		// fall back to authenticator if user is not authenticated via luci-auth
		// not sure if SilentLogin is the best option here, but it should work for most cases
		authenticator := luciauth.NewAuthenticator(ctx, luciauth.SilentLogin, *c.AuthOptions)
		email, err := authenticator.GetEmail()
		if err != nil {
			logging.Warningf(ctx, "failed to get user email for client tag: %s", err)
		} else {
			userEmail = email
		}
	}

	if userEmail != "" {
		tags = append(tags, fmt.Sprintf("client_user:%s", userEmail))
	}
	url, _, err := buildbucket.CreateTask(
		ctx,
		c.BBClient,
		c.SchedukeClient,
		c.Version,
		&buildbucket.Params{
			UnitName:           t.UnitName,
			UnitID:             di.ID,
			TaskName:           taskName,
			BuilderName:        realBuilderName,
			BuilderBucket:      t.BuilderBucket,
			EnableRecovery:     !t.OnlyVerify,
			AdminService:       c.AdminServiceAddress,
			InventoryService:   c.InventoryServiceAddress,
			InventoryNamespace: c.InventoryNamespace,
			UpdateInventory:    t.UpdateInventory,
			ExtraTags:          tags,
		},
		ClientTag,
	)

	if err != nil {
		return nil, errors.Annotate(err, "failed to create task").Err()
	}
	result = &ScheduleTaskResult{
		TaskURL: url,
	}
	return result, nil
}

func (c *Client) ScheduleLabqualTask(ctx context.Context, t *LabqualTaskRequest) (result *ScheduleTaskResult, err error) {
	builderName := "labqual"
	taskName := "labqual"

	hive := ufsUtil.GetHiveForDut(t.UnitName, getHive(ctx, c.UFSClient, t.UnitName))
	realBuilderName := buildbucket.BuilderNamePerHive(builderName, hive)

	c.InventoryNamespace = readContextNamespace(ctx, ufsUtil.OSNamespace)
	if c.InventoryNamespace == ufsUtil.OSPartnerNamespace {
		// Partner do not have options with stable version.
		c.AdminServiceAddress = ""
	}

	di, err := device.GetDeviceInfo(ctx, c.UFSClient, t.UnitName)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get device info").Err()
	}

	tags := make([]string, len(t.ExtraTags))
	copy(tags, t.ExtraTags)

	var userEmail string
	if user := auth.CurrentUser(ctx); user != nil && user.Email != "" {
		userEmail = user.Email
	} else if c.AuthOptions != nil {
		// fall back to authenticator if user is not authenticated via luci-auth
		// not sure if SilentLogin is the best option here, but it should work for most cases
		authenticator := luciauth.NewAuthenticator(ctx, luciauth.SilentLogin, *c.AuthOptions)
		email, err := authenticator.GetEmail()
		if err != nil {
			logging.Warningf(ctx, "failed to get user email for client tag: %s", err)
		} else {
			userEmail = email
		}
	}

	if userEmail != "" {
		tags = append(tags, fmt.Sprintf("client_user:%s", userEmail))
	}
	url, _, err := buildbucket.CreateTask(
		ctx,
		c.BBClient,
		c.SchedukeClient,
		c.Version,
		&buildbucket.Params{
			UnitName:           t.UnitName,
			UnitID:             di.ID,
			TaskName:           taskName,
			BuilderName:        realBuilderName,
			BuilderBucket:      t.BuilderBucket,
			EnableRecovery:     false,
			AdminService:       c.AdminServiceAddress,
			InventoryService:   c.InventoryServiceAddress,
			InventoryNamespace: c.InventoryNamespace,
			UpdateInventory:    t.UpdateInventory,
			ExtraTags:          tags,
		},
		ClientTag,
	)

	if err != nil {
		return nil, errors.Annotate(err, "failed to create task").Err()
	}
	result = &ScheduleTaskResult{
		TaskURL: url,
	}
	return result, nil
}
