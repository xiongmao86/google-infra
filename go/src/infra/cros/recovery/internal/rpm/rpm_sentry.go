// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/log"
)

const (
	// The username for Sentry CDU
	sentryUsername = "admn"
)

var sentryStateMap = map[PowerState]string{
	PowerStateOn:    "on",
	PowerStateOff:   "off",
	PowerStateCycle: "reboot",
}

// setPowerStateSentry sets power state for Sentry Switched CDU over HTTP based on RPMPowerRequest.
// http://www.servertech.com/products/switched-pdus/
// https://cdn10.servertech.com/assets/documents/documents/968/original/JSON_API_Web_Service_%28JAWS%29_V1.06.pdf?1641867726
func setPowerStateSentry(ctx context.Context, r *RPMPowerRequest) error {
	// TODO(echoyang): Reenable cert checks once RPM devices have proper certs
	httpTransport := http.DefaultTransport.(*http.Transport).Clone()
	httpTransport.TLSClientConfig = &tls.Config{
		InsecureSkipVerify: true,
		CipherSuites: []uint16{
			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
		},
	}
	httpClient := &http.Client{
		Transport: httpTransport,
		Timeout:   setPowerTimeout,
	}
	serverURL := fmt.Sprintf("https://%s/jaws/control/outlets/%s", r.PowerUnitHostname, r.PowerunitOutlet)
	body := map[string]string{
		"control_action": sentryStateMap[r.State],
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return errors.Fmt("Error constructing request JSON body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Fmt("setPowerStateSentry: Error creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if err := setSentryRPMAuthHeader(req); err != nil {
		return errors.Fmt("setPowerStateSentry: Error setting Authorization header: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return errors.Fmt("setPowerStateSentry: Error sending HTTP request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "setPowerStateSentry: error %s while closing response body", err)
		}
	}()
	switch resp.StatusCode {
	case http.StatusNoContent:
		// Success
	case http.StatusBadRequest:
		return errors.New("setPowerStateSentry: Malformed patch request body")
	case http.StatusNotFound:
		return errors.Fmt("setPowerStateSentry: Requested outlet %s not found for RPM %s", r.PowerunitOutlet, r.PowerUnitHostname)
	case http.StatusServiceUnavailable:
		return errors.New("setPowerStateSentry: Server is too busy")
	// The following cases should never be reached during normal operation
	case http.StatusMethodNotAllowed:
		return errors.Fmt("setPowerStateSentry: PATCH not allowed on %s", req.URL.Path)
	case http.StatusConflict:
		return errors.New("setPowerStateSentry: Malformed patch request body. Field does not exist.")
	default:
		return errors.Fmt("setPowerStateSentry: Got HTTP response %d", resp.StatusCode)
	}
	return nil
}

// setSentryRPMAuthHeader fetches the RPM password based on the file in the
// environment variable and sets the appropriate authorization header in the
// request.
func setSentryRPMAuthHeader(req *http.Request) error {
	passwordFile := os.Getenv("DOCKER_RPM_PASSWORD")
	if passwordFile == "" {
		return errors.New("setSentryRPMAuthHeader: Could not get Sentry RPM password file path")
	}
	passwordJSON, err := os.ReadFile(passwordFile)
	if err != nil {
		return errors.Fmt("setSentryRPMAuthHeader: Could not read Sentry RPM password file: %w", err)
	}
	var fileContents map[string]string
	err = json.Unmarshal(passwordJSON, &fileContents)
	if err != nil {
		return errors.Fmt("setSentryRPMAuthHeader: Error while parsing file contents from %s: %w", passwordFile, err)
	}
	password, ok := fileContents["SENTRY"]
	if !ok {
		return errors.Fmt("setSentryRPMAuthHeader: Could not find Sentry RPM password within %s", passwordFile)
	}
	auth := sentryUsername + ":" + password
	val := base64.StdEncoding.EncodeToString([]byte(auth))
	req.Header.Set("Authorization", "Basic "+val)
	return nil
}
