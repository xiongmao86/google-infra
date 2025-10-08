// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package serverlib contains the main server loop and the modules used.
package serverlib

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/rpcacl"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/pubsub"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/cmd/fleetconsoleserver/flags"
	"go.chromium.org/infra/fleetconsole/internal/consoleserver"
	"go.chromium.org/infra/fleetconsole/internal/devicemanagerclient"
	"go.chromium.org/infra/fleetconsole/internal/swarmingclient"
	"go.chromium.org/infra/fleetconsole/internal/ufsclient"
	omnilab_pubsub "go.chromium.org/infra/fleetconsole/omnilab/omnilab-pubsub"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	swarminggrpcpb "go.chromium.org/luci/swarming/proto/api_v2/grpcpb"
)

func Options() *server.Options {
	return &server.Options{
		OpenIDRPCAuthEnable: true,
	}
}

// Modules is the slice of luci server modules used by the fleet console.
func Modules() []module.Module {
	return []module.Module{
		gaeemulation.NewModuleFromFlags(),
		// For the database info and password.
		secrets.NewModuleFromFlags(),
		cron.NewModuleFromFlags(),
		pubsub.NewModuleFromFlags(),
		sqldb.NewModuleFromFlags(),
	}
}

var ACLMap rpcacl.Map = map[string]string{
	"/fleetconsole.FleetConsole/CleanExit":         "googlers",
	"/fleetconsole.FleetConsole/Ping":              "googlers",
	"/fleetconsole.FleetConsole/PingDB":            "googlers",
	"/fleetconsole.FleetConsole/PingBigQuery":      "googlers",
	"/fleetconsole.FleetConsole/PingDeviceManager": "googlers",
	"/fleetconsole.FleetConsole/PingUfs":           "googlers",
	"/fleetconsole.FleetConsole/PingSwarming":      "googlers",

	"/fleetconsole.FleetConsole/CountDevices":        "googlers",
	"/fleetconsole.FleetConsole/ExportDevicesToCSV":  "googlers",
	"/fleetconsole.FleetConsole/GetDeviceDimensions": "googlers",
	"/fleetconsole.FleetConsole/ListDevices":         "googlers",

	// ************** RESOURCE REQUEST INSIGHTS *********************
	"/fleetconsole.FleetConsole/ListResourceRequests":                       "googlers",
	"/fleetconsole.FleetConsole/GetResourceRequestsMultiselectFilterValues": "googlers",
	"/fleetconsole.FleetConsole/CountResourceRequests":                      "googlers",

	// ************** REPAIR METRICS *********************
	"/fleetconsole.FleetConsole/ListRepairMetrics":          "googlers",
	"/fleetconsole.FleetConsole/CountRepairMetrics":         "googlers",
	"/fleetconsole.FleetConsole/GetRepairMetricsDimensions": "googlers",
	"/fleetconsole.FleetConsole/ScheduleAutorepair":         "googlers",
	"/fleetconsole.FleetConsole/ScheduleBuild":              "googlers",

	"/fleetconsole.FleetConsole/RepopulateCache":      "mdb/fleet-console-eng",
	"/fleetconsole.FleetConsole/UpdateAndroidMetrics": "mdb/fleet-console-eng",
	"/fleetconsole.FleetConsole/UpdateAndroidDevices": "mdb/fleet-console-eng",

	"/discovery.Discovery/Describe": rpcacl.All,
	"/grpc.health.v1.Health/Watch":  rpcacl.All,
	"/grpc.health.v1.Health/Check":  rpcacl.All,
}

func ServerMain(srv *server.Server) error {
	logging.Infof(srv.Context, "Begin initialization of console server.")
	consoleFrontend := consoleserver.NewFleetConsoleFrontend().(*consoleserver.FleetConsoleFrontend)
	ConfigureCORS(srv.Context, srv)
	interceptor := rpcacl.Interceptor(ACLMap)
	srv.RegisterUnifiedServerInterceptors(interceptor, handleErrors)
	consoleserver.SetCloudProject(consoleFrontend, srv.Options.CloudProject)
	consoleserver.InstallServices(consoleFrontend, srv)
	consoleserver.SetDeviceManagerClient(consoleFrontend, GetDeviceManagerClient)
	consoleserver.SetUFSClient(consoleFrontend, GetUfsClient)
	consoleserver.SetSwarmingClient(consoleFrontend, GetSwarmingClient)

	inventoryServiceAddress, err := GetInventoryServiceAddress(srv.Context, consoleFrontend.IsProdEnvironment())
	if err != nil {
		return errors.Fmt("failed to get inventory service address: %w", err)
	}
	consoleserver.SetInventoryServiceAddress(consoleFrontend, inventoryServiceAddress)

	adminServiceAddress, err := GetAdminServiceAddress(srv.Context)
	if err != nil {
		return errors.Fmt("failed to get admin service address: %w", err)
	}
	consoleserver.SetAdminServiceAddress(consoleFrontend, adminServiceAddress)

	inventoryNamespace, err := GetInventoryNamespace(srv.Context)
	if err != nil {
		return errors.Fmt("failed to get inventory namespace: %w", err)
	}
	consoleserver.SetInventoryNamespace(consoleFrontend, inventoryNamespace)

	cipdVersion, err := GetCIPDVersion(srv.Context)
	if err != nil {
		return errors.Fmt("failed to get CIPD version: %w", err)
	}
	consoleserver.SetCIPDVersion(consoleFrontend, cipdVersion)

	cron.RegisterHandler("repopulate-cache", func(ctx context.Context) error {
		_, err := consoleFrontend.RepopulateCache(ctx, &fleetconsolerpc.RepopulateCacheRequest{})
		return err
	})
	cron.RegisterHandler("update-android-metrics", func(ctx context.Context) error {
		_, err := consoleFrontend.UpdateAndroidMetrics(ctx, &fleetconsolerpc.UpdateAndroidMetricsRequest{})
		return err
	})

	pubsub.RegisterJSONPBHandler("update-android-devices", func(ctx context.Context, msg pubsub.Message, tp *omnilab_pubsub.MonitoredRecord) error {
		_, err := consoleFrontend.UpdateAndroidDevices(ctx, &fleetconsolerpc.UpdateAndroidDevicesRequest{
			Host: tp,
		})
		return errors.WrapIf(err, "PUBSUB update-android-devices")
	})

	logging.Infof(srv.Context, "End initialization of console server.")
	return nil
}

var allowedOrigins = []*regexp.Regexp{
	// Currently we are safe to allow localhost, especially as we are not storing auth state in a cookie.
	// In future, it would be preferable to only allow localhost for dev environment and not on prod environment.
	regexp.MustCompile(`^http://localhost$`),
	regexp.MustCompile(`^http://localhost:8080$`),
	regexp.MustCompile(`^https://ci[.]chromium[.]org$`),
	regexp.MustCompile(`^https://(staging[.])?luci[.]app$`),
	regexp.MustCompile(`^https://([A-Za-z0-9-_]+-dot-)?luci-milo(-dev)?[.]appspot[.]com$`),
}

func controlPRPCAccess(ctx context.Context, origin string) prpc.AccessControlDecision {
	for _, re := range allowedOrigins {
		if re.MatchString(origin) {
			return prpc.AllowOriginAll(ctx, origin)
		}
	}
	return prpc.AccessControlDecision{
		AllowCrossOriginRequests: false,
		AllowCredentials:         false,
	}
}

func ConfigureCORS(ctx context.Context, srv *server.Server) {
	srv.ConfigurePRPC(func(prpcSrv *prpc.Server) {
		prpcSrv.AccessControl = controlPRPCAccess
	})
}

func GetDeviceManagerClient(ctx context.Context, isProd bool) (*devicemanagerclient.Client, error) {
	deviceManagerAddr := devicemanagerclient.DMDevURL
	if isProd {
		deviceManagerAddr = devicemanagerclient.DMProdURL
	}
	deviceManagerPort := devicemanagerclient.DMLeasesPort
	if *flags.UseLocalDeviceManager {
		logging.Infof(ctx, "using local device manager")
		deviceManagerAddr = "localhost"
		deviceManagerPort = 8800
	}
	if *flags.DeviceManagerAddr != "" {
		logging.Infof(ctx, "parsing device manager from flag: %s", *flags.DeviceManagerAddr)
		res := strings.Split(*flags.DeviceManagerAddr, ":")
		deviceManagerAddr = res[0]
		port, err := strconv.Atoi(res[1])
		if err != nil {
			return nil, errors.Fmt("parsing device manager port from flag: %w", err)
		}

		deviceManagerPort = port
	}
	logging.Infof(ctx, "Initializing device manager client with address: %s:%d", deviceManagerAddr, deviceManagerPort)
	deviceManagerClient, err := devicemanagerclient.NewClient(ctx, auth.AsCredentialsForwarder, deviceManagerAddr, deviceManagerPort, *flags.UseLocalDeviceManager)
	if err != nil {
		logging.Errorf(ctx, "encountered error while initializing device manager: %w", err)
		return nil, errors.Fmt("configuring device manager client: %w", err)
	}
	return deviceManagerClient, nil
}

func GetInventoryServiceAddress(ctx context.Context, isProd bool) (string, error) {
	ufsAddr := ufsclient.UfsDevURL
	if isProd {
		ufsAddr = ufsclient.UfsProdURL
	}
	if *flags.UfsAddr != "" {
		logging.Infof(ctx, "parsing ufs address from flag: %s", *flags.UfsAddr)
		res := strings.Split(*flags.UfsAddr, ":")
		ufsAddr = res[0]
	}
	return ufsAddr, nil
}

func GetUfsClient(ctx context.Context, isProd bool) (ufsclient.Client, error) {
	ufsAddr := ufsclient.UfsDevURL
	if isProd {
		ufsAddr = ufsclient.UfsProdURL
	}
	ufsPort := ufsclient.UfsPort
	if *flags.UseLocalUfs {
		ufsAddr = "localhost"
		ufsPort = 8800
	}
	if *flags.UfsAddr != "" {
		res := strings.Split(*flags.UfsAddr, ":")
		ufsAddr = res[0]
		port, err := strconv.Atoi(res[1])
		if err != nil {
			return nil, errors.Fmt("parsing ufs port from flag: %w", err)
		}
		ufsPort = port
	}

	// This stanza is copied from the fleet cost service.
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, errors.Fmt("setting up UFS client: %w", err)
	}
	logging.Infof(ctx, "current user: %s", auth.CurrentUser(ctx).Email)
	httpClient := &http.Client{
		Transport: t,
	}
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: ufsAddr,
	}
	ufsClient := ufsAPI.NewFleetPRPCClient(prpcClient)

	logging.Infof(ctx, "Initializing ufs client with address: %s:%d", ufsAddr, ufsPort)
	return ufsClient, nil
}

// GetAdminServiceAddress returns the Admin Service address.
func GetAdminServiceAddress(ctx context.Context) (string, error) {
	if *flags.AdminServiceAddr == "" {
		return "", errors.New("admin service address flag cannot be empty")
	}
	logging.Infof(ctx, "parsing admin service address from flag: %s", *flags.AdminServiceAddr)
	return *flags.AdminServiceAddr, nil
}

// GetInventoryNamespace returns the Inventory Namespace.
func GetInventoryNamespace(ctx context.Context) (string, error) {
	if *flags.InventoryNamespace == "" {
		return "", errors.New("inventory namespace flag cannot be empty")
	}
	logging.Infof(ctx, "parsing inventory namespace from flag: %s", *flags.InventoryNamespace)
	return *flags.InventoryNamespace, nil
}

// GetCIPDVersion returns the CIPD Version.
func GetCIPDVersion(ctx context.Context) (buildbucket.CIPDVersion, error) {
	logging.Infof(ctx, "parsing CIPD version from flag: %s", *flags.CIPDVersion)
	return buildbucket.CIPDVersion(*flags.CIPDVersion), nil
}

func GetSwarmingClient(ctx context.Context, isProd bool) (swarmingclient.Client, error) {
	swarmingAddr := swarmingclient.SwarmingDevURL
	if isProd {
		swarmingAddr = swarmingclient.SwarmingProdURL
	}
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport for swarming client").Err()
	}
	prpcClient := &prpc.Client{
		C:    &http.Client{Transport: t},
		Host: swarmingAddr,
		Options: &prpc.Options{
			Insecure:  false,
			UserAgent: "fleet-console",
		},
	}
	return swarminggrpcpb.NewBotsClient(prpcClient), nil
}

func handleErrors(ctx context.Context, fullMethod string, handler func(ctx context.Context) error) error {
	err := handler(ctx)
	if err != nil && errors.Is(err, context.Canceled) {
		return grpcutil.CanceledTag.Apply(err)
	}

	// Function responsible for properly tagging errors with the right error code and for logging internal (5xx) errors
	return grpcutil.GRPCifyAndLogErr(ctx, err)
}
