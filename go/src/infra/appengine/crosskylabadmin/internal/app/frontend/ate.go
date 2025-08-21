// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"net/http"

	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"go.chromium.org/infra/appengine/crosskylabadmin/internal/app/config"
	"go.chromium.org/infra/appengine/crosskylabadmin/internal/ufs"
)

const (
	// ateHive is the hive for ATE DUTs.
	ateHive = "ATE_HOSTS_HIVE_NOT_APPLICABLE"
)

// InstallHandlers installs the handlers for the ATE cron jobs.
func (h *Handlers) InstallHandlers(r *router.Router, mw router.MiddlewareChain) {
	r.GET("/internal/cron/submit-ate-repair-jobs", mw.Extend(gaemiddleware.RequireCron), h.submitATERepairJobs)
}

// submitATERepairJobs is the cron handler for submitting repair jobs for ATE DUTs.
func (h *Handlers) submitATERepairJobs(c *router.Context) {
	ctx := c.Request.Context()
	logging.Infof(ctx, "Starting cron job to submit ATE repair jobs")

	cfg := config.Get(ctx)
	ufsHost := cfg.GetUFS().GetHost()
	if ufsHost == "" {
		logging.Errorf(ctx, "UFS host is not configured")
		http.Error(c.Writer, "UFS host is not configured", http.StatusInternalServerError)
		return
	}

	httpClient, err := ufs.NewHTTPClient(ctx)
	if err != nil {
		logging.Errorf(ctx, "failed to create UFS HTTP client: %s", err)
		http.Error(c.Writer, "failed to create UFS HTTP client", http.StatusInternalServerError)
		return
	}

	ufsClient, err := ufs.NewClient(ctx, httpClient, ufsHost)
	if err != nil {
		logging.Errorf(ctx, "failed to create UFS client: %s", err)
		http.Error(c.Writer, "failed to create UFS client", http.StatusInternalServerError)
		return
	}

	duts, err := ufs.GetDutsByHive(ctx, ufsClient, ateHive)
	if err != nil {
		logging.Errorf(ctx, "failed to get DUTs from UFS: %s", err)
		http.Error(c.Writer, "failed to get DUTs from UFS", http.StatusInternalServerError)
		return
	}

	for _, dut := range duts {
		logging.Infof(ctx, "ATE repair found DUT: %s", dut.GetName())
	}

	logging.Infof(ctx, "Successfully completed cron job to submit ATE repair jobs")
	c.Writer.WriteHeader(http.StatusOK)
}
