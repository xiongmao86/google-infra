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

func getDeviceManagerStates(ctx context.Context, client *devicemanagerclient.Client) (map[string]api.DeviceState, error) {
	states := make(map[string]api.DeviceState)
	devices, err := devicemanagerclient.GetAllDmDevices(ctx, client)
	if err != nil {
		return nil, err
	}
	deviceManagerDevicesN = int64(len(devices))
	for _, d := range devices {
		states[d.Id] = d.State
	}
	return states, nil
}

func getSwarmingInfo(ctx context.Context, client swarmingclient.Client) (map[string]map[string][]string, error) {
	bots, err := swarmingclient.GetAllBots(ctx, client, nil)
	if err != nil {
		return nil, err
	}
	swarmingBotsN = int64(len(bots))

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
	return swarmingInfo, nil
}

func getUfsDevices(ctx context.Context, ufsClient ufsclient.Client, states map[string]api.DeviceState) ([]*chromeosdevicedb.DeviceDAO, error) {
	var allDevices []*chromeosdevicedb.DeviceDAO
	var ufsErr error
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, namespace := range ufsNamespaces {
		wg.Add(1)
		go func(namespace string) {
			defer wg.Done()
			devicesUfs, err := ufsclient.GetAllUfsDevicesByNamespace(ctx, ufsClient, namespace)
			if err != nil {
				// Log and store the first error encountered.
				mu.Lock()
				if ufsErr == nil {
					ufsErr = fmt.Errorf("failed on namespace %s: %w", namespace, err)
				}
				mu.Unlock()
				return
			}
			logging.Infof(ctx, "Found %d devices in namespace %s", len(devicesUfs), namespace)

			namespaceDevices := make([]*chromeosdevicedb.DeviceDAO, len(devicesUfs))
			for i, d := range devicesUfs {
				state := states[chromeosdevicedb.IdFromUfsName(d.Name)].String()
				namespaceDevices[i] = chromeosdevicedb.FromUfsDevice(d, state, namespace)
			}

			mu.Lock()
			allDevices = append(allDevices, namespaceDevices...)
			mu.Unlock()
		}(namespace)
	}

	wg.Wait()
	if ufsErr != nil {
		return nil, ufsErr
	}

	ufsDevicesN = int64(len(allDevices))
	return allDevices, nil
}

func getAllDevices(ctx context.Context, deviceManagerClient *devicemanagerclient.Client, ufsClient ufsclient.Client, swarmingClient swarmingclient.Client) ([]*chromeosdevicedb.DeviceDAO, error) {
	var wg sync.WaitGroup

	var states map[string]api.DeviceState
	var dmErr error
	wg.Add(1)
	go func() {
		states, dmErr = getDeviceManagerStates(ctx, deviceManagerClient)
		wg.Done()
	}()

	var swarmingInfo map[string]map[string][]string
	var swarmingErr error
	wg.Add(1)
	go func() {
		swarmingInfo, swarmingErr = getSwarmingInfo(ctx, swarmingClient)
		wg.Done()
	}()

	wg.Wait()

	if dmErr != nil || swarmingErr != nil {
		return nil, fmt.Errorf("failed to get device data: dmErr=%w, swarmingErr=%w", dmErr, swarmingErr)
	}

	allDevices, err := getUfsDevices(ctx, ufsClient, states)
	if err != nil {
		return nil, err
	}

	mergeSwarmingInfo(ctx, allDevices, swarmingInfo)

	return allDevices, nil
}

func mergeSwarmingInfo(ctx context.Context, devices []*chromeosdevicedb.DeviceDAO, swarmingInfo map[string]map[string][]string) {
	mergedCount := 0
	for _, d := range devices {
		if swarmingData, ok := swarmingInfo[d.Id]; ok {
			mergedCount++
			if d.DeviceSpec.Labels == nil {
				d.DeviceSpec.Labels = make(map[string]*devicesdb.LabelValuesDAO)
			}
			for key, values := range swarmingData {
				if _, ok := d.DeviceSpec.Labels[key]; !ok {
					d.DeviceSpec.Labels[key] = &devicesdb.LabelValuesDAO{Values: values}
				}
			}
		}
	}
	logging.Infof(ctx, "Merged swarming info for %d devices", mergedCount)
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
