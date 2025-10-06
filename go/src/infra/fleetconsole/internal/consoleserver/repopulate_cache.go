// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sync"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/distribution"
	"go.chromium.org/luci/server/sqldb"
	swarmingv2 "go.chromium.org/luci/swarming/proto/api_v2"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	chromeosdevicedb "go.chromium.org/infra/fleetconsole/internal/database/chromeos_devicedb"
	"go.chromium.org/infra/fleetconsole/internal/database/devicesdb"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/devicemanagerclient"
	"go.chromium.org/infra/fleetconsole/internal/metrics"
	"go.chromium.org/infra/fleetconsole/internal/swarmingclient"
	"go.chromium.org/infra/fleetconsole/internal/ufsclient"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

// The sql library doesn't support more than this number of parameters
const maxQueryParametersCount = 65535
const parametersPerDevice = 8

var ufsNamespaces = []string{"os", "os-partner"}

// Metrics
var (
	upsertedDevicesN      int64 = 0
	deletedDevicesN       int64 = 0
	deviceManagerDevicesN int64 = 0
	ufsDevicesN           int64 = 0
	swarmingBotsN         int64 = 0
)

// RepopulateCache repopulates the AlloyDB cache.
func (frontend *FleetConsoleFrontend) RepopulateCache(ctx context.Context, req *fleetconsolerpc.RepopulateCacheRequest) (_ *fleetconsolerpc.RepopulateCacheResponse, err error) {
	deviceManagerClient, err := frontend.deviceManagerClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		return nil, err
	}
	// Device manager always uses prod ufs even in it's dev environment,
	// this means that we also need to use ufs prod in our dev, otherwise
	// we will not be able to match deviceManager devices with ufs devices
	ufsClient, err := frontend.ufsClient(ctx, true)
	if err != nil {
		return nil, err
	}
	swarmingClient, err := frontend.swarmingClient(ctx, true)
	if err != nil {
		return nil, err
	}

	devices, err := getAllDevices(ctx, deviceManagerClient, ufsClient, swarmingClient)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "Got %d devices", len(devices))

	saveDevices(ctx, sqldb.MustGetDB(ctx), devices)

	err = deleteOtherDevices(ctx, sqldb.MustGetDB(ctx), devices)
	if err != nil {
		logging.Warningf(ctx, "Error while deleting old devices", err)
	}

	publishMetrics(ctx, frontend.cloudProject)

	return &fleetconsolerpc.RepopulateCacheResponse{}, nil
}

// publishMetrics publishes metrics for this job.
func publishMetrics(ctx context.Context, project string) {
	m := distribution.New(metrics.UpdateCacheDevicesPerAction.Bucketer())
	m.Add(float64(upsertedDevicesN))
	metrics.UpdateCacheDevicesPerAction.Set(ctx, m, project, "upserted")

	m = distribution.New(metrics.UpdateCacheDevicesPerAction.Bucketer())
	m.Add(float64(deletedDevicesN))
	metrics.UpdateCacheDevicesPerAction.Set(ctx, m, project, "deleted")

	m = distribution.New(metrics.UpdateCacheDevicesPerAction.Bucketer())
	m.Add(float64(deviceManagerDevicesN))
	metrics.UpdateCacheDevicesPerAction.Set(ctx, m, project, "device_manager_devices_processed")

	m = distribution.New(metrics.UpdateCacheDevicesPerAction.Bucketer())
	m.Add(float64(ufsDevicesN))
	metrics.UpdateCacheDevicesPerAction.Set(ctx, m, project, "ufs_devices_processed")

	m = distribution.New(metrics.UpdateCacheDevicesPerAction.Bucketer())
	m.Add(float64(swarmingBotsN))
	metrics.UpdateCacheDevicesPerAction.Set(ctx, m, project, "swarming_bots_processed")
}

func processUfsDevices(ctx context.Context, ufsClient ufsclient.Client, namespace string, states map[string]api.DeviceState) ([]*chromeosdevicedb.DeviceDAO, error) {
	devicesUfs, err := ufsclient.GetAllUfsDevicesByNamespace(ctx, ufsClient, namespace)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "Found %d devices in namespace %s", len(devicesUfs), namespace)

	devices := make([]*chromeosdevicedb.DeviceDAO, len(devicesUfs))
	for i, d := range devicesUfs {
		state := states[chromeosdevicedb.IdFromUfsName(d.Name)].String()
		devices[i] = chromeosdevicedb.FromUfsDevice(d, state, namespace)
	}
	return devices, nil
}

func getAllDevices(ctx context.Context, deviceManagerClient *devicemanagerclient.Client, ufsClient ufsclient.Client, swarmingClient swarmingclient.Client) ([]*chromeosdevicedb.DeviceDAO, error) {
	var wg sync.WaitGroup

	wg.Add(1)
	states := make(map[string]api.DeviceState)
	var dmErr error
	go func() {
		devices, errInner := devicemanagerclient.GetAllDmDevices(ctx, deviceManagerClient)
		if errInner != nil {
			dmErr = errInner
			return
		}
		deviceManagerDevicesN = int64(len(devices))

		for _, d := range devices {
			states[d.Id] = d.State
		}
		wg.Done()
	}()

	var allDevices []*chromeosdevicedb.DeviceDAO
	var ufsErr error
	for _, namespace := range ufsNamespaces {
		devices, err := processUfsDevices(ctx, ufsClient, namespace, states)
		if err != nil {
			ufsErr = err
		}
		allDevices = append(allDevices, devices...)
	}
	ufsDevicesN = int64(len(allDevices))

	wg.Add(1)
	var bots []*swarmingv2.BotInfo
	var swarmingErr error
	go func() {
		bots, swarmingErr = swarmingclient.GetAllBots(ctx, swarmingClient, nil)
		swarmingBotsN = int64(len(bots))
		wg.Done()
	}()
	wg.Wait()

	if dmErr != nil || ufsErr != nil || swarmingErr != nil {
		return nil, fmt.Errorf("Got an error while fetching data, dmErr = %w, ufsErr = %w, swarmingErr = %w", dmErr, ufsErr, swarmingErr)
	}

	// Even thought we might eventually decouple swarming bots from DUTs,
	// it should be possible for a single DUT to be associated with multiple bots.
	swarmingInfo := make(map[string]map[string][]string)
	for _, bot := range bots {
		var dutName string
		for _, dimension := range bot.Dimensions {
			if dimension.Key == "dut_name" {
				dutName = dimension.Value[0]
				break
			}
		}
		if dutName == "" {
			continue
		}
		if _, ok := swarmingInfo[dutName]; !ok {
			swarmingInfo[dutName] = make(map[string][]string)
		}
		for _, dimension := range bot.Dimensions {
			swarmingInfo[dutName][dimension.Key] = append(swarmingInfo[dutName][dimension.Key], dimension.Value...)
		}
		swarmingInfo[dutName]["bot_id"] = append(swarmingInfo[dutName]["bot_id"], bot.BotId)
	}

	logging.Infof(ctx, "Collected swarming info for %d bots", len(swarmingInfo))
	if len(swarmingInfo) > 0 {
		for k, v := range swarmingInfo {
			logging.Infof(ctx, "Swarming info for %s: %v", k, v)
			break
		}
	}

	mergedCount := 0
	for _, d := range allDevices {
		if swarmingData, ok := swarmingInfo[d.Id]; ok {
			mergedCount++
			for key, values := range swarmingData {
				if d.DeviceSpec.Labels == nil {
					d.DeviceSpec.Labels = make(map[string]*devicesdb.LabelValuesDAO)
				}
				d.DeviceSpec.Labels[key] = &devicesdb.LabelValuesDAO{Values: values}
			}
		}
	}
	logging.Infof(ctx, "Merged swarming info for %d devices", mergedCount)

	return allDevices, nil
}

func saveDevices(ctx context.Context, dbConnection *sql.DB, devices []*chromeosdevicedb.DeviceDAO) {
	q := `INSERT INTO "Devices" (
			id,
			dut_id,
			host,
			port,
			type,
			state,
			labels,
			realm
		)
		VALUES %s
		ON CONFLICT (id) DO UPDATE SET
			dut_id=EXCLUDED.dut_id,
			host=EXCLUDED.host,
			port=EXCLUDED.port,
			type=EXCLUDED.type,
			state=EXCLUDED.state,
			labels=EXCLUDED.labels,
			realm=EXCLUDED.realm
		`

	for devicesChunk := range slices.Chunk(devices, maxQueryParametersCount/parametersPerDevice) {
		args := utils.FlatMap(devicesChunk, func(d *chromeosdevicedb.DeviceDAO) []any { return d.AsDBArguments() })

		result, err := dbConnection.ExecContext(ctx,
			fmt.Sprintf(q, queryutils.ValuesString(len(args), parametersPerDevice)),
			args...)
		if err != nil {
			logging.Warningf(ctx, "Failed to write device %v\n", err)
			continue
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			logging.Warningf(ctx, "Failed to write device %v\n", err)
			continue
		}
		upsertedDevicesN += rowsAffected
	}
}

func deleteOtherDevices(ctx context.Context, dbConnection *sql.DB, devices []*chromeosdevicedb.DeviceDAO) error {
	if len(devices) > maxQueryParametersCount {
		return fmt.Errorf("cannot perform delete with more than %d devices, got %d", maxQueryParametersCount, len(devices))
	}

	deviceIds := make([]any, len(devices))
	for i, d := range devices {
		deviceIds[i] = d.Id
	}

	res, err := dbConnection.ExecContext(
		ctx,
		fmt.Sprintf(`DELETE FROM "Devices" where id NOT IN (%s)`, queryutils.ValuesString(len(devices), 1)),
		deviceIds...,
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	deletedDevicesN += n
	logging.Infof(ctx, "Deleted %d devices\n", n)
	return err
}
