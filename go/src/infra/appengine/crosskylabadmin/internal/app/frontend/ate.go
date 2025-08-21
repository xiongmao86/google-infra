// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"
	"net/http"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"go.chromium.org/infra/appengine/crosskylabadmin/internal/app/config"
	"go.chromium.org/infra/appengine/crosskylabadmin/internal/ufs"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsapi "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsutil "go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	// ateHive is the hive for ATE DUTs.
	ateHive = "ATE_HOSTS_HIVE_NOT_APPLICABLE"
)

// ateRepairJobPusher holds the dependencies for submitting ATE repair jobs.
type ateRepairJobPusher struct {
	ufsClient ufs.Client
}

// SubmitATERepairJobsCronHandler is the cron handler for submitting repair jobs for ATE DUTs.
func SubmitATERepairJobsCronHandler(c *router.Context) error {
	ctx := c.Request.Context()
	logging.Infof(ctx, "Starting cron job to submit ATE repair jobs")

	cfg := config.Get(ctx)
	ufsHost := cfg.GetUFS().GetHost()
	if ufsHost == "" {
		err := fmt.Errorf("UFS host is not configured")
		logging.Errorf(ctx, err.Error())
		return err
	}

	httpClient, err := ufs.NewHTTPClient(ctx)
	if err != nil {
		logging.Errorf(ctx, "failed to create UFS HTTP client: %s", err)
		return err
	}

	ufsClient, err := ufs.NewClient(ctx, httpClient, ufsHost)
	if err != nil {
		logging.Errorf(ctx, "failed to create UFS client: %s", err)
		return err
	}

	pusher := &ateRepairJobPusher{ufsClient: ufsClient}
	return pusher.submitATERepairJobsImpl(ctx, c.Writer)
}

// submitATERepairJobsImpl contains the core logic for submitting ATE repair jobs.
func (p *ateRepairJobPusher) submitATERepairJobsImpl(ctx context.Context, w http.ResponseWriter) error {
	var duts []*ufspb.MachineLSE
	var pageToken string
	ctx = ufs.ContextWithNamespace(ctx, ufsutil.OSNamespace)
	filter := fmt.Sprintf("hive=%s", ateHive)

	for {
		res, err := p.ufsClient.ListMachineLSEs(ctx, &ufsapi.ListMachineLSEsRequest{
			Filter:    filter,
			PageToken: pageToken,
		})
		if err != nil {
			logging.Errorf(ctx, "failed to get DUTs from UFS: %s", err)
			return err
		}
		duts = append(duts, res.GetMachineLSEs()...)
		pageToken = res.GetNextPageToken()
		if pageToken == "" {
			break
		}
	}

	for _, dut := range duts {
		logging.Infof(ctx, "ATE repair found DUT: %s", dut.GetName())
	}

	logging.Infof(ctx, "Successfully completed cron job to submit ATE repair jobs")
	w.WriteHeader(http.StatusOK)
	return nil
}
