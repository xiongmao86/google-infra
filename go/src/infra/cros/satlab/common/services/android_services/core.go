// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"golang.org/x/oauth2/google"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/satlab/common/site"
)

// PartnerType extends RunType to implement the behavior for handling partner-specific operations in Android build systems.
type PartnerType struct {
	androidapi.RunType
}

// FetchCredentials retrieves Google Cloud service account credentials using a JSON key file specified by the environment.
func (run *PartnerType) FetchCredentials() (*google.Credentials, error) {
	// Read the service account JSON key file
	jsonData, err := os.ReadFile(site.GetServiceAccountPath())
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, androidapi.AndroidBuildInternalScope)
	if err != nil {
		return nil, err
	}
	return creds, nil
}

type HttpResponse struct {
	Err ErrorResponse `json:"error"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// String returns a string representation of the PartnerType, specifically "partner".
func (run *PartnerType) String() string {
	return "partner"
}

// makeRequest performs an HTTP GET request to the given URL using the provided client and context, and returns the response body.
func makeRequest(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	log.Infof(ctx, "request URL: %s", url)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		e := fmt.Errorf("error creating a GET request: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}
	resp, err := client.Do(req)
	if err != nil {
		e := fmt.Errorf("error making a request %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Infof(ctx, "Error closing response body: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		e := fmt.Errorf("error reading response body: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	contentType := resp.Header.Get("Content-Type")
	log.Infof(ctx, "response content type: %s", contentType)

	if strings.HasPrefix(contentType, "application/json") {
		// Decode the json when content type is json.
		log.Infof(ctx, "make android http request response: %s", body)
		var httpResp HttpResponse

		if err := json.Unmarshal(body, &httpResp); err != nil {
			return nil, fmt.Errorf("decoding json failed: %w", err)
		}

		if httpResp.Err.Code != 0 {
			return nil, fmt.Errorf("got an error: %s", httpResp.Err.Message)
		}

	}

	return body, nil
}

// PageableRequest is an interface for requests that support pagination
type PageableRequest interface {
	GetPageToken() string
	SetPageToken(token string) PageableRequest
}

// PageFetcher is a function type that fetches a single page of results
// It returns the next page token, the current page data, and any error
type pageFetcher[T any, R PageableRequest] func(ctx context.Context, client *http.Client, req R) (nextPageToken string, data []T, err error)

// FetchAll retrieves all pages of data using the provided page fetcher function
func fetchAll[T any, R PageableRequest](ctx context.Context, client *http.Client, initialReq R, fetcher pageFetcher[T, R]) ([]T, error) {
	var allResults []T
	// Create a copy to avoid modifying the original
	req := initialReq

	for {
		pageToken, pageData, err := fetcher(ctx, client, req)
		if err != nil {
			return nil, err
		}

		allResults = append(allResults, pageData...)

		if pageToken == "" {
			break
		}

		req = req.SetPageToken(pageToken).(R)

	}

	return allResults, nil

}
