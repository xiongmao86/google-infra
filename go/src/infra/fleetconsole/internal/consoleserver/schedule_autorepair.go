// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/dutstate"
	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/bbclient"
	"go.chromium.org/infra/libs/fleet/admintask"
	"go.chromium.org/infra/libs/fleet/device"
	"go.chromium.org/infra/libs/fleet/scheduling/schedulers"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsutil "go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	// TODO: b/394429368 - Determine builder and bucket.
	// The shivas command uses flags for bucket and builder with defaults.
	// The Fleet Console RPC should probably allow specifying these, or the backend
	// should use sensible defaults or configuration. For now, using hardcoded defaults
	// similar to shivas.
	builderBucket         = "labpack_runner"
	builderName           = "repair" // TODO: b/432058230 This will be overridden to "verify" if onlyVerify is true (not supported yet)
	fleetConsoleClientTag = "client:fleet-console"
	maxAutorepairTasks    = 100
)

func (frontend *FleetConsoleFrontend) ScheduleAutorepair(ctx context.Context, req *fleetconsolerpc.ScheduleAutorepairRequest) (_ *fleetconsolerpc.ScheduleAutorepairResponse, err error) {
	if len(req.UnitNames) == 0 {
		return nil, errors.Fmt("at least one unit name is required")
	}

	if len(req.UnitNames) > maxAutorepairTasks {
		return nil, errors.Fmt("cannot schedule more than %d autorepair jobs at once", maxAutorepairTasks)
	}

	ufsClient, err := frontend.ufsClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		return nil, errors.Fmt("failed to get ufs client: %w", err)
	}

	bbclient, err := bbclient.CreateBBClient(ctx)
	if err != nil {
		return nil, errors.Fmt("failed to create bbclient: %w", err)
	}

	latest := false
	for _, flag := range req.Flags {
		if flag == fleetconsolerpc.ScheduleAutorepairRequest_LATEST {
			latest = true
			break
		}
	}
	version := frontend.cipdVersion
	if latest {
		version = buildbucket.CIPDLatest
	}

	adminClient := &admintask.Client{
		UFSClient:               ufsClient,
		BBClient:                bbclient,
		AdminServiceAddress:     frontend.adminServiceAddress,
		InventoryServiceAddress: frontend.inventoryServiceAddress,
		InventoryNamespace:      frontend.inventoryNamespace,
		Version:                 version,
	}

	sessionID := uuid.New().String()
	results := make([]*fleetconsolerpc.ScheduleAutorepairResult, len(req.UnitNames))

	tags := []string{
		fmt.Sprintf("admin-session:%s", sessionID),
		"task:recovery",
		fleetConsoleClientTag,
		fmt.Sprintf("version:%s", frontend.cipdVersion),
	}

	deepRepair := false
	for _, flag := range req.Flags {
		if flag == fleetconsolerpc.ScheduleAutorepairRequest_DEEP_REPAIR {
			deepRepair = true
		}
	}

	task := admintask.Task{
		UpdateInventory: true,
		ExtraTags:       tags,
		BuilderName:     builderName,
		BuilderBucket:   builderBucket,
	}

	var wg sync.WaitGroup
	for i, unitName := range req.UnitNames {
		wg.Add(1)
		go func(i int, unitName string) {
			defer wg.Done()
			localAdminClient := *adminClient

			md := metadata.Pairs(ufsutil.Namespace, frontend.inventoryNamespace)
			callCtx := metadata.NewOutgoingContext(ctx, md)

			var schedukeErr error
			pools, err := device.GetPools(callCtx, ufsClient, unitName)
			if err != nil {

				schedukeErr = errors.Fmt("failed to get pools for device %q: %w", unitName, err)
			} else if len(pools) == 0 {
				schedukeErr = errors.Fmt("no pools found for device %q", unitName)
			} else {
				pool := pools[0]
				schedukeAPI, err := schedulers.NewSchedukeClientForAutomation(callCtx, pool)
				if err != nil {
					schedukeErr = errors.Fmt("failed to create Scheduke client for device %q: %w", unitName, err)
				} else {
					localAdminClient.SchedukeClient = schedukeAPI
				}
			}

			if schedukeErr != nil {
				dutStateInfo := dutstate.Read(callCtx, ufsClient, unitName)
				if dutStateInfo.State == dutstate.Unknown || dutStateInfo.State == dutstate.Ready {
					scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
						UnitName: unitName,
						Result: &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
							ErrorMessage: schedukeErr.Error(),
						},
					}
					results[i] = scheduleResult
					return
				}
				logging.Warningf(callCtx, "%s, but proceeding as device is in state %s", schedukeErr.Error(), dutStateInfo.State)
			}

			repairTaskRequest := &admintask.RepairTaskRequest{
				Task:       task,
				UnitName:   unitName,
				DeepRepair: deepRepair,
				OnlyVerify: false, // TODO: b/432058230 add support for onlyVerify on fleet console
			}

			result, err := (&localAdminClient).ScheduleRepairTask(callCtx, repairTaskRequest)
			scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
				UnitName: unitName,
			}
			if err != nil {
				scheduleResult.Result = &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
					ErrorMessage: err.Error(),
				}
			} else {
				scheduleResult.Result = &fleetconsolerpc.ScheduleAutorepairResult_TaskUrl{
					TaskUrl: result.TaskURL,
				}
			}
			results[i] = scheduleResult
		}(i, unitName)
	}
	wg.Wait()

	return &fleetconsolerpc.ScheduleAutorepairResponse{
		SessionId: sessionID,
		Results:   results,
	}, nil
}
