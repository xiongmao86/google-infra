// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package integrationtest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/testing/citest"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/integrationtest/common"
	ufspbm "go.chromium.org/infra/unifiedfleet/api/v1/models"
)

func TestWhenUserHasFullAccess_ThenReturnsAllDevices(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).WithDeviceWithId("device1").WithDeviceWithId("device2").Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
		},
		{
			Name:  "device2",
			Realm: "test-project:realm1",
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{})
	require.NoError(t, err)

	require.Len(t, devices.Devices, 2)
	require.Equal(t, "device1", devices.Devices[0].Id)
	require.Equal(t, "device2", devices.Devices[1].Id)
}

func TestWhenOrderByDesc_ThenReturnsDevicesInDescendingOrder(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).WithDeviceWithId("device1").WithDeviceWithId("device2").Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
		},
		{
			Name:  "device2",
			Realm: "test-project:realm1",
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{OrderBy: "id desc"})
	require.NoError(t, err)

	require.Len(t, devices.Devices, 2)
	require.Equal(t, "device2", devices.Devices[0].Id)
	require.Equal(t, "device1", devices.Devices[1].Id)
}

func TestWhenUserHasNoRealmAccess_ThenReturnsNoDevices(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).WithDeviceWithId("device1").WithDeviceWithId("device2").Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
		},
		{
			Name:  "device2",
			Realm: "test-project:realm1",
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm2").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{})
	require.NoError(t, err)

	require.Empty(t, devices.Devices)
}

func TestWhenUserHasPartialRealmAccess_ThenReturnsFilteredDevices(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).WithDeviceWithId("device1").WithDeviceWithId("device2").Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
		},
		{
			Name:  "device2",
			Realm: "test-project:realm2",
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm2").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{})
	require.NoError(t, err)

	require.Len(t, devices.Devices, 1)
	require.Equal(t, "device2", devices.Devices[0].Id)
}

func TestWhenFilterIsApplied_ThenReturnsFilteredDevices(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).
		WithDeviceWithId("device1").
		WithDeviceWithId("device2").
		WithDeviceWithId("device3").
		Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"zork"},
				"board": {"zork_board"},
			}),
		},
		{
			Name:  "device2",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"grunt"},
				"board": {"grunt_board"},
			}),
		},
		{
			Name:  "device3",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"zork"},
				"board": {"another_board"},
			}),
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{Filter: `labels.model = "zork"`})
	require.NoError(t, err)

	require.Len(t, devices.Devices, 2)
	require.ElementsMatch(t, []string{"device1", "device3"}, []string{devices.Devices[0].Id, devices.Devices[1].Id})
}

func TestWhenComplexFilterIsApplied_ThenReturnsFilteredDevices(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).
		WithDevice("device1", api.DeviceState_DEVICE_STATE_LEASED).
		WithDevice("device2", api.DeviceState_DEVICE_STATE_AVAILABLE).
		WithDevice("device3", api.DeviceState_DEVICE_STATE_AVAILABLE).
		WithDevice("device4", api.DeviceState_DEVICE_STATE_AVAILABLE).
		Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{
			Name:  "device1",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"zork"},
				"board": {"zork_board"},
			}),
		},
		{
			Name:  "device2",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"grunt"},
				"board": {"grunt_board"},
			}),
		},
		{
			Name:  "device3",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"zork"},
				"board": {"another_board"},
			}),
		},
		{
			Name:  "device4",
			Realm: "test-project:realm1",
			Labels: common.LabelsFromMap(map[string][]string{
				"model": {"grunt"},
				"board": {"another_board"},
			}),
		},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{Filter: `(labels.model = "zork" AND state = "DEVICE_STATE_LEASED") OR labels.board = "grunt_board"`})
	require.NoError(t, err)

	require.Len(t, devices.Devices, 2)
	require.ElementsMatch(t, []string{"device1", "device2"}, []string{devices.Devices[0].Id, devices.Devices[1].Id})
}

func TestWhenPageSizeIsUsed_ThenReturnsPaginatedResults(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewFakeDeviceManagerBuilder(env.MockCtl).
		WithDeviceWithId("device1").
		WithDeviceWithId("device2").
		WithDeviceWithId("device3").
		Build(env)

	common.NewFakeUFSBuilder(env.MockCtl).WithChromeOSDevices([]*ufspbm.DeviceLabels{
		{Name: "device1", Realm: "test-project:realm1"},
		{Name: "device2", Realm: "test-project:realm1"},
		{Name: "device3", Realm: "test-project:realm1"},
	}).Build(env)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	_, err := env.Frontend.RepopulateCache(env.Ctx, &fleetconsolerpc.RepopulateCacheRequest{})
	require.NoError(t, err)

	// Get the first page.
	firstPage, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{PageSize: 2, OrderBy: "id"})
	require.NoError(t, err)

	require.Len(t, firstPage.Devices, 2)
	require.Equal(t, "device1", firstPage.Devices[0].Id)
	require.Equal(t, "device2", firstPage.Devices[1].Id)
	require.NotEmpty(t, firstPage.NextPageToken)

	// Get the second page.
	secondPage, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{PageSize: 2, OrderBy: "id", PageToken: firstPage.NextPageToken})
	require.NoError(t, err)

	require.Len(t, secondPage.Devices, 1)
	require.Equal(t, "device3", secondPage.Devices[0].Id)
	require.Empty(t, secondPage.NextPageToken)
}

// This test also serves a purpose of making sure that the tests don't interfere with each other - each test should be receiving a clean slate to work with.
// If this test fails it's likely that devices from previous runs still exist in the db
func TestWhenRepopulateWasntExecuted_ThenListDevicesShouldReturnEmpty(t *testing.T) {
	citest.LocalOnlyBecause(t, "b/425632753")
	env := common.NewTestEnv(t)

	common.NewUserBuilder("user:test@example.com").WithRealm("test-project:realm1").Build(env)

	devices, err := env.Frontend.ListDevices(env.Ctx, &fleetconsolerpc.ListDevicesRequest{})
	require.NoError(t, err)

	require.Empty(t, devices.Devices)
}
