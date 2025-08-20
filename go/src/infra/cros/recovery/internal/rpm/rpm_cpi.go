// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/log"
)

// cpiRPMPowerRequest handles internal state for the CPI RPM action
type cpiRPMPowerRequest struct {
	// The base RPMPowerRequest
	BaseRequest *RPMPowerRequest
	// Currently active http client
	HttpClient *http.Client
	// Session ID from login
	SessionId string
}

// setPowerStateCPI sets power state for CPI RPM over HTTP based on RPMPowerRequest.
// The session id times out after 10 minutes, so we should login for every action.
// https://www.chatsworth.com/en-us/documents/installation-instructions/econnect_pdu_api_user_manaul
// https://www.chatsworth.com/en-us/documents/installation-instructions/ztp_user_manual
func setPowerStateCPI(ctx context.Context, req *RPMPowerRequest) error {
	// TODO(echoyang): Reenable cert checks once RPM devices have proper certs
	httpTransport := http.DefaultTransport.(*http.Transport).Clone()
	httpTransport.TLSClientConfig = &tls.Config{
		InsecureSkipVerify: true,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		},
	}
	cpiReq := &cpiRPMPowerRequest{
		BaseRequest: req,
		HttpClient: &http.Client{
			Transport: httpTransport,
			Timeout:   setPowerTimeout,
		},
	}
	// Login
	err := cpiReq.cpiRPMLogin(ctx)
	if err != nil {
		return errors.Annotate(err, "setPowerStateCPI: Failed to login").Err()
	}
	// Perform the RPM action
	if err = cpiReq.cpiRPMAction(ctx); err != nil {
		return errors.Annotate(err, "setPowerStateCPI: Failed to set CPI RPM state").Err()
	}
	return nil
}

// cpiRPMLogin performs a login and sets the sessionId
//
//	ie. $ curl -X POST --insecure -H "Content-Type:application/json" \
//		-d "{\"user\": \"${user}\", \"passwordj\": \"${password}\"}" \
//		https://${r.PowerUnitHostname}/bulk/login
func (r *cpiRPMPowerRequest) cpiRPMLogin(ctx context.Context) error {
	serverURL := fmt.Sprintf("https://%s/bulk/login", r.BaseRequest.PowerUnitHostname)
	jsonBody, err := getCPIRPMLoginBody()
	if err != nil {
		return errors.Annotate(err, "cpiRPMLogin: Error constructing login body").Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Annotate(err, "cpiRPMLogin: Error creating HTTP request").Err()
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.HttpClient.Do(req)
	if err != nil {
		return errors.Annotate(err, "cpiRPMLogin: Error sending HTTP request").Err()
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "cpiRPMLogin: error %s while closing response body", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return errors.Reason("cpiRPMLogin: Failed login. Got HTTP response %d", resp.StatusCode).Err()
	}

	type responseBody struct {
		ResultCode int
		Message    string
		SessionId  string
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Annotate(err, "cpiRPMLogin: Error while reading login response body").Err()
	}
	var loginRespBody responseBody
	if err = json.Unmarshal(body, &loginRespBody); err != nil {
		return errors.Annotate(err, "cpiRPMLogin: Error while parsing login response body").Err()
	}
	if loginRespBody.ResultCode != 0 {
		return errors.Reason("cpiRPMLogin: Login failed with message %s", loginRespBody.Message).Err()
	}
	r.SessionId = loginRespBody.SessionId
	return nil
}

// cpiRPMAction sets the actual RPM action
//
//	ie. $ curl -X POST --insecure -H "SessionID:${r.SessionId}" \
//		-H "Content-Type:application/json" \
//		-d "{\"id\": \"${r.PowerunitOutlet}\", \"state\": \"${r.State}\"}" \
//		https://${PowerUnitHostname}/bulk/config
func (r *cpiRPMPowerRequest) cpiRPMAction(ctx context.Context) error {
	serverURL := fmt.Sprintf("https://%s/bulk/outlet", r.BaseRequest.PowerUnitHostname)
	outletId, err := strconv.Atoi(r.BaseRequest.PowerunitOutlet)
	if err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error parsing CPI RPM outlet id").Err()
	}
	reqBody := map[string]any{
		"id":    outletId,
		"state": cpiStateMap[r.BaseRequest.State],
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error constructing request JSON body").Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error creating HTTP request").Err()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("SessionID", r.SessionId)

	resp, err := r.HttpClient.Do(req)
	if err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error sending HTTP request").Err()
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "cpiRPMAction: error %s while closing response body", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return errors.Reason("cpiRPMAction: Failed login. Got HTTP response %d", resp.StatusCode).Err()
	}

	type responseBody struct {
		Id         int
		Name       string
		State      string
		ResultCode int
		Message    string
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error while reading response body").Err()
	}
	var respBody []responseBody
	if err = json.Unmarshal(body, &respBody); err != nil {
		return errors.Annotate(err, "cpiRPMAction: Error while parsing response body").Err()
	}
	if respBody[0].ResultCode != 200 {
		return errors.Reason("cpiRPMAction: RPM action failed %s", respBody[0].Message).Err()
	}
	return nil
}

// getCPIRPMAuthBody fetches the RPM credentials based on the file in the
// environment variable and constructs the appropriate request body in the
// request.
var getCPIRPMLoginBody = getCPIRPMLoginBodyImpl

func getCPIRPMLoginBodyImpl() ([]byte, error) {
	passwordFile := os.Getenv("DOCKER_RPM_PASSWORD")
	if passwordFile == "" {
		return nil, errors.Reason("getCPIRPMLoginBody: Could not get CPI RPM password file path").Err()
	}
	passwordJSON, err := os.ReadFile(passwordFile)
	if err != nil {
		return nil, errors.Annotate(err, "getCPIRPMLoginBody: Could not read CPI RPM password file").Err()
	}
	var fileContents map[string]string
	if err = json.Unmarshal(passwordJSON, &fileContents); err != nil {
		return nil, errors.Annotate(err, "getCPIRPMLoginBody: Error while parsing file contents from %s", passwordFile).Err()
	}
	user, ok := fileContents["CPI_USER"]
	if !ok {
		return nil, errors.Reason("getCPIRPMLoginBody: Could not find CPI RPM user within %s", passwordFile).Err()
	}
	password, ok := fileContents["CPI_PASSWORD"]
	if !ok {
		return nil, errors.Reason("getCPIRPMLoginBody: Could not find CPI RPM password within %s", passwordFile).Err()
	}
	body := map[string]string{
		"user":     user,
		"password": password,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, errors.Annotate(err, "Error constructing request JSON body").Err()
	}
	return jsonBody, nil
}
