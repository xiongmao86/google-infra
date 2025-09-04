// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server"

	api "go.chromium.org/infra/unifiedfleet/api/v1/cron"
)

// InstallCronServices installs ...
func InstallCronServices(apiServer *server.Server) {
	apiServer.ConfigurePRPC(func(p *prpc.Server) { p.AccessControl = prpc.AllowOriginAll })
	api.RegisterCronServer(apiServer, &CronServerImpl{})
}
