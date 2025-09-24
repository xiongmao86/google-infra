// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"cloud.google.com/go/compute/metadata"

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
	// mobileHarnessGateway is the endpoint for the Mobile Harness Gateway API.
	mobileHarnessGateway = "https://mobileharnessgateway-pa.googleapis.com/v1/sessions:run"
	// mobileHarnessProject is the GCP project for the Mobile Harness Gateway.
	mobileHarnessProject = "mobile-harness-gateway"
	// repairJobName is the name of the repair job to submit.
	repairJobName = "csa_triggered_aluminium_recovery"
	// dynamicATEHost is the value of the ate_host field for dynamic ATE DUTs.
	dynamicATEHost = "DYNAMIC_ATE_HOST"
)

var (
	// submitMobileHarnessJobFunc makes it possible to mock submitMobileHarnessJob in tests.
	submitMobileHarnessJobFunc = submitMobileHarnessJob
)

// ateRepairJobPusher holds the dependencies for submitting ATE repair jobs.
type ateRepairJobPusher struct {
	ufsClient ufs.Client
}

// mobileHarnessJobConfig defines the structure for the Mobile Harness job configuration.
type mobileHarnessJobConfig struct {
	Name      string                      `json:"name"`
	User      string                      `json:"user"`
	Type      mobileHarnessJobType        `json:"type"`
	Dimension []mobileHarnessJobDimension `json:"dimension"`
	Param     []mobileHarnessJobParam     `json:"param"`
}

// mobileHarnessJobType defines the type of the Mobile Harness job.
type mobileHarnessJobType struct {
	Device string `json:"device"`
	Driver string `json:"driver"`
}

// mobileHarnessJobDimension defines a dimension for the Mobile Harness job.
type mobileHarnessJobDimension struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// mobileHarnessJobParam defines a parameter for the Mobile Harness job.
type mobileHarnessJobParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// mobileHarnessRequest defines the structure for the request to the Mobile Harness Gateway.
type mobileHarnessRequest struct {
	User      string                 `json:"user"`
	JobConfig mobileHarnessJobConfig `json:"job_config"`
}

// accessTokenResponse defines the structure of the JSON response from the metadata server.
type accessTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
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
	filter := fmt.Sprintf("hive=%s & state=%s", ateHive, "needs_repair")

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
		dutName := dut.GetName()
		ateHost := dut.GetChromeosMachineLse().GetDeviceLse().GetDut().GetAteHost()
		dutState := dut.GetResourceState()
		logging.Infof(ctx, "ATE repair found DUT: %s, ATE host: %s", dutName, ateHost)
		if ateHost == dynamicATEHost {
			logging.Infof(ctx, "Submitting repair job for ATE dynamic host dut not in swarming: %s, %s", dutName, ateHost)
			if err := submitMobileHarnessJobFunc(ctx, dutName, ateHost); err != nil {
				logging.Errorf(ctx, "failed to submit Mobile Harness job for %s: %s", dutName, err)
				// Continue to the next DUT even if one fails.
			}
		} else {
			logging.Infof(ctx, "Not Submitting repair for dut: %s on host: %s, state: %s", dutName, ateHost, dutState)
		}
	}

	logging.Infof(ctx, "Successfully completed cron job to submit ATE repair jobs")
	w.WriteHeader(http.StatusOK)
	return nil
}

// submitMobileHarnessJob submits a repair job to the Mobile Harness Gateway.
func submitMobileHarnessJob(ctx context.Context, dutName, ateHost string) error {
	tokenJSON, err := metadata.GetWithContext(ctx, "instance/service-accounts/default/token")
	if err != nil {
		return fmt.Errorf("failed to get access token from metadata server: %w", err)
	}
	email, err := metadata.GetWithContext(ctx, "instance/service-accounts/default/email")
	if err != nil {
		return fmt.Errorf("failed to get email from metadata server: %w", err)
	}

	var tokenResp accessTokenResponse
	if err := json.Unmarshal([]byte(tokenJSON), &tokenResp); err != nil {
		return fmt.Errorf("failed to unmarshal access token response: %w", err)
	}
	token := tokenResp.AccessToken
	logging.Infof(ctx, "Token obtained expires in %d seconds", tokenResp.ExpiresIn)
	logging.Infof(ctx, "Token type obtained %s", tokenResp.TokenType)
	logging.Infof(ctx, "Token email %s", email)

	reqBody := mobileHarnessRequest{
		User: "crosskylabadmin",
		JobConfig: mobileHarnessJobConfig{
			Name: repairJobName,
			User: "al-ate",
			Type: mobileHarnessJobType{
				Device: "AluminiumExecutorDevice",
				Driver: "AluminiumRecoveringDriver",
			},
			Param: []mobileHarnessJobParam{
				{
					Name:  "dut_name",
					Value: dutName,
				},
				{
					Name:  "ate_host",
					Value: ateHost,
				},
			},
		},
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", mobileHarnessGateway, bytes.NewBuffer(reqBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-goog-user-project", mobileHarnessProject)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("received non-OK status code: %d, but failed to read response body: %w", resp.StatusCode, err)
		}
		return fmt.Errorf("received non-OK status code: %d, body: %s", resp.StatusCode, string(body))
	}

	logging.Infof(ctx, "Successfully submitted repair job for %s", dutName)
	return nil
}
