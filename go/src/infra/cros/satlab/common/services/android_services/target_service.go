// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
)

type TargetGetRequest struct {
	Branch     string
	MaxResults string

	pageToken string
}

func (r TargetGetRequest) GetPageToken() string {
	return r.pageToken
}

func (r TargetGetRequest) SetPageToken(token string) PageableRequest {
	r.pageToken = token
	return r
}

const (
	targetsEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/branches/%s/targets"
)

// formTargetAPIURL generates the fully qualified API URL for fetching targets of a specified branch.
func formTargetAPIURL(req TargetGetRequest) (string, error) {
	link := fmt.Sprintf(targetsEndpoint, req.Branch)
	parsedURL, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	if req.pageToken != "" {
		query.Set("pageToken", req.pageToken)
	}
	if req.MaxResults != "" {
		query.Set("maxResults", req.MaxResults)
	}

	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}

// listTargets retrieves a list of target names for the specified branch using the provided HTTP client and context.
func listTargets(ctx context.Context, client *http.Client, targetReq TargetGetRequest) (string, []string, error) {
	requestURL, err := formTargetAPIURL(targetReq)
	if err != nil {
		e := fmt.Errorf("error forming URL: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return "", nil, e
	}
	resp, err := makeRequest(ctx, client, requestURL)
	if err != nil {
		return "", nil, err
	}

	var jsonResp targetsGetResponse

	if err := json.Unmarshal(resp, &jsonResp); err != nil {
		e := fmt.Errorf("decoding json failed: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return "", nil, e
	}

	var res []string

	for _, item := range jsonResp.Targets {
		res = append(res, item.Name)
	}

	return jsonResp.NextPageToken, res, nil
}

type targetsGetResponse struct {
	NextPageToken string   `json:"nextPageToken"`
	Targets       []target `json:"targets"`
}

type target struct {
	Name string `json:"name"`
}

// ListTargets retrieves a list of target names for a specific branch using the specified TargetGetRequest.
func ListTargets(ctx context.Context, req TargetGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	return fetchAll(ctx, httpClient, req, listTargets)
}
