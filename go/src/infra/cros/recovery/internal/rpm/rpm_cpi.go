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

var cpiStateMap = map[PowerState]string{
	PowerStateOn:    "on",
	PowerStateOff:   "off",
	PowerStateCycle: "reset",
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
	err := cpiReq.login(ctx)
	if err != nil {
		return errors.Fmt("setPowerStateCPI: Failed to login: %w", err)
	}
	// Perform the RPM action
	if err = cpiReq.setState(ctx); err != nil {
		return errors.Fmt("setPowerStateCPI: Failed to set CPI RPM state: %w", err)
	}
	return nil
}

// login performs a login for the CPI PDU and sets the sessionId
//
//	ie. $ curl -X POST --insecure -H "Content-Type:application/json" \
//		-d "{\"user\": \"${user}\", \"passwordj\": \"${password}\"}" \
//		https://${r.PowerUnitHostname}/bulk/login
func (r *cpiRPMPowerRequest) login(ctx context.Context) error {
	serverURL := fmt.Sprintf("https://%s/bulk/login", r.BaseRequest.PowerUnitHostname)
	jsonBody, err := getCPIRPMLoginBody()
	if err != nil {
		return errors.Fmt("login: Error constructing login body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Fmt("login: Error creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.HttpClient.Do(req)
	if err != nil {
		return errors.Fmt("login: Error sending HTTP request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "login: error %s while closing response body", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return errors.Fmt("login: Failed login. Got HTTP response %d", resp.StatusCode)
	}

	type responseBody struct {
		ResultCode int
		Message    string
		SessionId  string
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Fmt("login: Error while reading login response body: %w", err)
	}
	var loginRespBody responseBody
	if err = json.Unmarshal(body, &loginRespBody); err != nil {
		return errors.Fmt("login: Error while parsing login response body: %w", err)
	}
	if loginRespBody.ResultCode != 0 {
		return errors.Fmt("login: Login failed with message %s", loginRespBody.Message)
	}
	r.SessionId = loginRespBody.SessionId
	return nil
}

// setState sets the new RPM state (ie. on, off, reset)
//
//	ie. $ curl -X POST --insecure -H "SessionID:${r.SessionId}" \
//		-H "Content-Type:application/json" \
//		-d "{\"id\": \"${r.PowerunitOutlet}\", \"state\": \"${r.State}\"}" \
//		https://${PowerUnitHostname}/bulk/outlet
func (r *cpiRPMPowerRequest) setState(ctx context.Context) error {
	serverURL := fmt.Sprintf("https://%s/bulk/outlet", r.BaseRequest.PowerUnitHostname)
	outletId, err := strconv.Atoi(r.BaseRequest.PowerunitOutlet)
	if err != nil {
		return errors.Fmt("setState: Error parsing CPI RPM outlet id: %w", err)
	}
	reqBody := []map[string]any{
		{
			"id":    outletId,
			"state": cpiStateMap[r.BaseRequest.State],
		},
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return errors.Fmt("setState: Error constructing request JSON body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Fmt("setState: Error creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("SessionID", r.SessionId)

	resp, err := r.HttpClient.Do(req)
	if err != nil {
		return errors.Fmt("setState: Error sending HTTP request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "setState: error %s while closing response body", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return errors.Fmt("setState: Failed login. Got HTTP response %d", resp.StatusCode)
	}

	type responseBody struct {
		Id         string
		Name       string
		State      string
		ResultCode int
		Message    string
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Fmt("setState: Error while reading response body: %w", err)
	}
	var respBody []responseBody
	if err = json.Unmarshal(body, &respBody); err != nil {
		return errors.Fmt("setState: Error while parsing response body: %w", err)
	}
	if len(respBody) == 0 {
		return errors.New("setState: Error while parsing response body. Response was empty")
	}
	if respBody[0].ResultCode != 200 {
		return errors.Fmt("setState: RPM action failed %s", respBody[0].Message)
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
		return nil, errors.New("getCPIRPMLoginBody: Could not get CPI RPM password file path")
	}
	passwordJSON, err := os.ReadFile(passwordFile)
	if err != nil {
		return nil, errors.Fmt("getCPIRPMLoginBody: Could not read CPI RPM password file: %w", err)
	}
	var fileContents map[string]string
	if err = json.Unmarshal(passwordJSON, &fileContents); err != nil {
		return nil, errors.Fmt("getCPIRPMLoginBody: Error while parsing file contents from %s: %w", passwordFile, err)
	}
	user, ok := fileContents["CPI_USER"]
	if !ok {
		return nil, errors.Fmt("getCPIRPMLoginBody: Could not find CPI RPM user within %s", passwordFile)
	}
	password, ok := fileContents["CPI_PASSWORD"]
	if !ok {
		return nil, errors.Fmt("getCPIRPMLoginBody: Could not find CPI RPM password within %s", passwordFile)
	}
	body := map[string]string{
		"user":     user,
		"password": password,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, errors.Fmt("Error constructing request JSON body: %w", err)
	}
	return jsonBody, nil
}
