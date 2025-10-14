// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package rpm wraps xmlrpc communications to rpm service.
package rpm

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/log"
)

// ip9850RPMPowerRequest handles internal state for the IPPower 9850 RPM action
type ip9850RPMPowerRequest struct {
	// The base RPMPowerRequest
	BaseRequest *RPMPowerRequest
	// Currently active http client
	HttpClient *http.Client
}

var ip9850StateMap = map[PowerState]string{
	PowerStateOn:  "1",
	PowerStateOff: "0",
}

// setPowerStateIP9850 sets power state for IPPower 9850 RPM over HTTP based on RPMPowerRequest.
// https://www.aviosys.com/products/9850.php
func setPowerStateIP9850(ctx context.Context, req *RPMPowerRequest) error {
	// TODO(echoyang): Reenable cert checks once RPM devices have proper certs
	httpTransport := http.DefaultTransport.(*http.Transport).Clone()
	httpTransport.TLSClientConfig = &tls.Config{
		InsecureSkipVerify: true,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		},
	}
	ip9850Req := &ip9850RPMPowerRequest{
		BaseRequest: req,
		HttpClient: &http.Client{
			Transport: httpTransport,
			Timeout:   setPowerTimeout,
		},
	}

	switch req.State {
	case PowerStateOn, PowerStateOff:
		if err := ip9850Req.setPowerState(ctx); err != nil {
			return errors.Fmt("setPowerStateIP9850: Failed to set IP9850 RPM state: %w", err)
		}
	case PowerStateCycle:
		if err := ip9850Req.setPowerCycle(ctx); err != nil {
			return errors.Fmt("setPowerStateIP9850: Failed to power cycle via IP9850 RPM: %w", err)
		}
	default:
		return errors.Fmt("setPowerStateIP9850: Got unknown PowerState: %s. This should not happen!!", req.State)
	}
	return nil
}

// setPowerState sets the IP9850 RPM power state to 'on' or 'off'
//
// ie. $ curl -X GET --insecure \
// https://${powerUnitHostname}/set.cmd?user=${user}+pass=${password}+cmd=setpower\&p6${outlet}=1
func (r *ip9850RPMPowerRequest) setPowerState(ctx context.Context) error {
	authURLParams, err := getIP9850RPMAuthURLParams()
	if err != nil {
		return errors.Fmt("setPowerState: Error getting RPM credentials: %w", err)
	}
	serverURL := fmt.Sprintf("https://%s/set.cmd?%s+cmd=setpower&p6%s=%s",
		r.BaseRequest.PowerUnitHostname,
		authURLParams,
		r.BaseRequest.PowerunitOutlet,
		ip9850StateMap[r.BaseRequest.State],
	)
	if err := r.sendRequestAndParseResponse(ctx, serverURL); err != nil {
		return errors.Fmt("setPowerState: %w", err)
	}
	return nil
}

// setPowerCycle cycles the IP9850 RPM power with a 2 second delay
//
// ie. $ curl -X GET --insecure \
// https://${powerUnitHostname}/set.cmd?user=${user}+pass=${password}+cmd=setpowercycle\&p6${powerunitOutlet}=2
func (r *ip9850RPMPowerRequest) setPowerCycle(ctx context.Context) error {
	authURLParams, err := getIP9850RPMAuthURLParams()
	if err != nil {
		return errors.Fmt("setPowerCycle: Error getting RPM credentials: %w", err)
	}
	const delayTime = "2"
	serverURL := fmt.Sprintf("https://%s/set.cmd?%s+cmd=setpowercycle&p6%s=%s",
		r.BaseRequest.PowerUnitHostname,
		authURLParams,
		r.BaseRequest.PowerunitOutlet,
		delayTime,
	)
	if err := r.sendRequestAndParseResponse(ctx, serverURL); err != nil {
		return errors.Fmt("setPowerCycle: %w", err)
	}
	return nil
}

// sendRequestAndParseRequest performs the HTTP call and processes the response
func (r *ip9850RPMPowerRequest) sendRequestAndParseResponse(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return errors.Fmt("error creating HTTP request: %w", err)
	}
	resp, err := r.HttpClient.Do(req)
	if err != nil {
		return errors.Fmt("error sending HTTP request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Debugf(ctx, "error %s while closing response body", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return errors.Fmt("request failed. Got HTTP response %+v", resp)
	}
	respStr, err := parseIP9850ResponseBody(resp.Body)
	if err != nil {
		return errors.Fmt("error parsing response HTML: %w", err)
	}
	if err := parseIP9850ResponseString(respStr, r.BaseRequest.PowerunitOutlet, r.BaseRequest.State); err != nil {
		return errors.Fmt("error while reading response: %w", err)
	}
	return nil
}

// parseIP9850ResponseBody tokenizes and reads the HTML response doc
func parseIP9850ResponseBody(body io.ReadCloser) (string, error) {
	t := html.NewTokenizer(body)
	var tt html.TokenType
	// Traverse HTML doc until we reach <p> start tag
	for {
		tt = t.Next()
		if tt == html.ErrorToken {
			return "", errors.Fmt("unexpected error while parsing response: %w", t.Err())
		}
		if tt == html.StartTagToken {
			tagName, _ := t.TagName()
			if string(tagName) == "p" {
				break
			}
		}
	}
	// Parse content between <p> start and </p> end tags
	tt = t.Next()
	if tt != html.TextToken {
		return "", errors.Fmt("expected text token following <p> tag. Got: %s", tt.String())
	}
	contents := string(t.Text())
	tt = t.Next()
	tagName, _ := t.TagName()
	if tt != html.EndTagToken || string(tagName) != "p" {
		return "", errors.Fmt("expected end </p> token following text content. Got: %s of type %s", tagName, tt.String())
	}
	return contents, nil
}

// parseIP9850ResponseString verifies the new power state matches the expected state
// For setting on/off, the string should look like 'p6x=1' or 'p6x=0',
// where 'x' is the outlet, '=1' indicates 'on', and '=0' indicates 'off'
// For power cycling, the string should look like "p6x cycle ok," for outlet 'x'
func parseIP9850ResponseString(s, expectedOutlet string, expectedState PowerState) error {
	s = strings.TrimSuffix(strings.TrimSpace(s), ",")
	outlets := strings.Split(s, ",")
	if len(outlets) != 1 {
		return errors.Fmt("expected exactly one outlet response. Got %d: %v", len(outlets), outlets)
	}
	outletResp := outlets[0]
	result, ok := strings.CutPrefix(outletResp, "p6")
	if !ok {
		return errors.Fmt("expected 'p6x' for outlet status. Got: %s", outletResp)
	}
	if string(result[0]) != expectedOutlet {
		return errors.Fmt("expected outlet %s. Got: %s", expectedOutlet, outletResp)
	}
	// Verify new power state
	switch expectedState {
	case PowerStateOn, PowerStateOff:
		outlet := string(result[1])
		newState := string(result[2])
		if outlet != "=" {
			return errors.Fmt("expected new outlet state response. Got: %s", outletResp)
		}
		if newState != ip9850StateMap[expectedState] {
			return errors.Fmt("expected new outlet state %s. Got: %s", expectedState, outletResp)
		}
		return nil
	case PowerStateCycle:
		if !strings.Contains(result, "cycle ok") {
			return errors.Fmt("expected 'cycle ok' for outlet. Got: %s", outletResp)
		}
		return nil
	default:
		return errors.Fmt("expectedState %s is unknown! This should not happen!!", expectedState)
	}
}

func getIP9850RPMAuthURLParams() (string, error) {
	passwordFile := os.Getenv("DOCKER_RPM_PASSWORD")
	if passwordFile == "" {
		return "", errors.New("getIP9850RPMAuthURLParams: Could not get IP9850 RPM password file path")
	}
	passwordJSON, err := os.ReadFile(passwordFile)
	if err != nil {
		return "", errors.Fmt("getIP9850RPMAuthURLParams: Could not read IP9850 RPM password file: %w", err)
	}
	var fileContents map[string]string
	if err = json.Unmarshal(passwordJSON, &fileContents); err != nil {
		return "", errors.Fmt("getIP9850RPMAuthURLParams: Error while parsing file contents from %s: %w", passwordFile, err)
	}
	user, ok := fileContents["IP9850_USER"]
	if !ok {
		return "", errors.Fmt("getIP9850RPMAuthURLParams: Could not find IP9850 RPM user within %s", passwordFile)
	}
	password, ok := fileContents["IP9850_PASSWORD"]
	if !ok {
		return "", errors.Fmt("getIP9850RPMAuthURLParams: Could not find IP9850 RPM password within %s", passwordFile)
	}
	return fmt.Sprintf("user=%s+pass=%s+", user, password), nil
}
