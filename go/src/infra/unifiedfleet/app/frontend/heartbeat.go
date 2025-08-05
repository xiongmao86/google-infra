// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	"go.chromium.org/infra/experimental/dynamicvar"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

// SendHeartbeat forces a heartbeat to be sent to pubsub.
func (fs *FleetServerImpl) SendHeartbeat(ctx context.Context, req *ufsAPI.SendHeartbeatRequest) (*ufspb.Heartbeat, error) {
	project, err := dynamicvar.Get[string](ctx, "cloud-project")
	if err != nil {
		return nil, err
	}
	// TODO(gregorynisbet): Change this to either use the dev or prod project depending on the context.
	return util.PublishHeartbeat(ctx, project, "fleet-console-dev")
}
