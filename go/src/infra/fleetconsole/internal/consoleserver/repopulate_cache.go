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
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/devicemanagerclient"
	"go.chromium.org/infra/fleetconsole/internal/metrics"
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
)

// RepopulateCache repopulates the AlloyDB cache.
func (frontend *FleetConsoleFrontend) RepopulateCache(ctx context.Context, req *fleetconsolerpc.RepopulateCacheRequest) (_ *fleetconsolerpc.RepopulateCacheResponse, err error) {
	deviceManagerClient, err := frontend.deviceManagerClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		logging.Errorf(ctx, "Failed to create Device Manager client, proceeding without it: %v", err)
		deviceManagerClient = nil
	}
	// Device manager always uses prod ufs even in it's dev environment,
	// this means that we also need to use ufs prod in our dev, otherwise
	// we will not be able to match deviceManager devices with ufs devices
	ufsClient, err := frontend.ufsClient(ctx, true)
	if err != nil {
		return nil, err
	}

	devices, err := getAllDevices(ctx, deviceManagerClient, ufsClient)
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
				namespaceDevices[i] = chromeosdevicedb.FromUfsDevice(d, state)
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

func getAllDevices(ctx context.Context, deviceManagerClient *devicemanagerclient.Client, ufsClient ufsclient.Client) ([]*chromeosdevicedb.DeviceDAO, error) {
	var wg sync.WaitGroup

	var states map[string]api.DeviceState
	var dmErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		if deviceManagerClient != nil {
			states, dmErr = getDeviceManagerStates(ctx, deviceManagerClient)
		} else {
			states = make(map[string]api.DeviceState)
		}
	}()

	wg.Wait()

	if dmErr != nil {
		logging.Errorf(ctx, "Failed to get device states from Device Manager, proceeding without them: %v", dmErr)
		states = make(map[string]api.DeviceState)
	}

	allDevices, err := getUfsDevices(ctx, ufsClient, states)
	if err != nil {
		return nil, err
	}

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

	tx, err := dbConnection.BeginTx(ctx, nil)
	if err != nil {
		logging.Errorf(ctx, "Failed to start transaction: %v", err)
		return
	}

	for devicesChunk := range slices.Chunk(devices, maxQueryParametersCount/parametersPerDevice) {
		args := utils.FlatMap(devicesChunk, func(d *chromeosdevicedb.DeviceDAO) []any { return d.AsDBArguments() })

		result, err := tx.ExecContext(ctx,
			fmt.Sprintf(q, queryutils.ValuesString(len(args), parametersPerDevice)),
			args...)
		if err != nil {
			logging.Errorf(ctx, "Failed to write device chunk: %v", err)
			if err := tx.Rollback(); err != nil {
				logging.Errorf(ctx, "Failed to rollback transaction: %v", err)
			}
			return
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			logging.Warningf(ctx, "Failed to get rows affected: %v", err)
			continue
		}
		upsertedDevicesN += rowsAffected
	}

	if err := tx.Commit(); err != nil {
		logging.Errorf(ctx, "Failed to commit transaction: %v", err)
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
