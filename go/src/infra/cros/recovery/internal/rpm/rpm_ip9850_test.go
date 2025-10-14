// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// newTestIP9850Server creates a new httptest.Server that mimics an IP9850 RPM device.
// It allows configuring expected URL paths and the response to send.
func newTestIP9850Server(t *testing.T, expectedPath, response string) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.String() != expectedPath {
			t.Errorf("unexpected request path: got %q, want %q", r.URL.String(), expectedPath)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintln(w, response)
	}))
}

// setupTestEnvironment sets up the necessary environment for IP9850 tests,
// including mock credentials.
func setupTestEnvironment(t *testing.T) (cleanup func()) {
	t.Helper()
	// Create a temporary file for mock credentials.
	tmpfile, err := os.CreateTemp("", "rpm_password")
	if err != nil {
		t.Fatalf("failed to create temp file for credentials: %v", err)
	}
	// Write mock credentials to the temp file.
	if _, err := tmpfile.Write([]byte(`{"IP9850_USER": "testuser", "IP9850_PASSWORD": "testpassword"}`)); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}
	// Set the environment variable to point to the temp file.
	os.Setenv("DOCKER_RPM_PASSWORD", tmpfile.Name())

	// Return a cleanup function to remove the temp file and unset the env var.
	return func() {
		os.Remove(tmpfile.Name())
		os.Unsetenv("DOCKER_RPM_PASSWORD")
	}
}

func TestSetPowerStateIP9850(t *testing.T) {
	cleanup := setupTestEnvironment(t)
	defer cleanup()

	testCases := []struct {
		name           string
		state          PowerState
		outlet         string
		expectedPath   string
		response       string
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:         "Set Power ON",
			state:        PowerStateOn,
			outlet:       "1",
			expectedPath: "/set.cmd?user=testuser+pass=testpassword++cmd=setpower&p61=1",
			response:     "<!--CGI-DATABEG--><p>p61=1</p><!--CGI-DATAEND-->",
			expectErr:    false,
		},
		{
			name:         "Set Power OFF",
			state:        PowerStateOff,
			outlet:       "2",
			expectedPath: "/set.cmd?user=testuser+pass=testpassword++cmd=setpower&p62=0",
			response:     "<!--CGI-DATABEG--><p>p62=0</p><!--CGI-DATAEND-->",
			expectErr:    false,
		},
		{
			name:         "Power Cycle",
			state:        PowerStateCycle,
			outlet:       "3",
			expectedPath: "/set.cmd?user=testuser+pass=testpassword++cmd=setpowercycle&p63=2",
			response:     "<!--CGI-DATABEG--><p>p63 cycle ok,</p><!--CGI-DATAEND-->",
			expectErr:    false,
		},
		{
			name:           "Bad response - wrong outlet",
			state:          PowerStateOn,
			outlet:         "4",
			expectedPath:   "/set.cmd?user=testuser+pass=testpassword++cmd=setpower&p64=1",
			response:       "<!--CGI-DATABEG--><p>p61=1</p><!--CGI-DATAEND-->",
			expectErr:      true,
			expectedErrMsg: "expected outlet 4. Got: p61=1",
		},
		{
			name:           "Bad response - wrong state",
			state:          PowerStateOn,
			outlet:         "1",
			expectedPath:   "/set.cmd?user=testuser+pass=testpassword++cmd=setpower&p61=1",
			response:       "<!--CGI-DATABEG--><p>p61=0</p><!--CGI-DATAEND-->",
			expectErr:      true,
			expectedErrMsg: "expected new outlet state ON. Got: p61=0",
		},
		{
			name:           "Bad response - cycle failed",
			state:          PowerStateCycle,
			outlet:         "2",
			expectedPath:   "/set.cmd?user=testuser+pass=testpassword++cmd=setpowercycle&p62=2",
			response:       "<!--CGI-DATABEG--><p>p62 cycle failed,</p><!--CGI-DATAEND-->",
			expectErr:      true,
			expectedErrMsg: "expected 'cycle ok' for outlet. Got: p62 cycle failed",
		},
		{
			name:           "Bad response - malformed html",
			state:          PowerStateOn,
			outlet:         "3",
			expectedPath:   "/set.cmd?user=testuser+pass=testpassword++cmd=setpower&p63=1",
			response:       "<!--CGI-DATABEG--><div>p63=1</div><!--CGI-DATAEND-->",
			expectErr:      true,
			expectedErrMsg: "unexpected error while parsing response",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestIP9850Server(t, tc.expectedPath, tc.response)
			defer server.Close()

			req := &RPMPowerRequest{
				PowerUnitHostname: strings.TrimPrefix(server.URL, "https://"),
				PowerunitOutlet:   tc.outlet,
				State:             tc.state,
				Hostname:          "test-dut",
				Type:              RPMTypeIP9850,
			}

			err := SetPowerStateHTTP(context.Background(), req)

			if tc.expectErr {
				if err == nil {
					t.Errorf("expected an error, but got nil")
				} else if !strings.Contains(err.Error(), tc.expectedErrMsg) {
					t.Errorf("expected error message to contain %q, but got %q", tc.expectedErrMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, but got: %v", err)
				}
			}
		})
	}
}

func TestParseIP9850ResponseBody(t *testing.T) {
	testCases := []struct {
		name          string
		body          string
		expected      string
		expectErr     bool
		expectedError string
	}{
		{
			name:      "Valid HTML",
			body:      "<!--CGI-DATABEG--><p>p61=1</p><!--CGI-DATAEND-->",
			expected:  "p61=1",
			expectErr: false,
		},
		{
			name:          "No p tag",
			body:          "<!--CGI-DATABEG--><div>p61=1</div><!--CGI-DATAEND-->",
			expectErr:     true,
			expectedError: "unexpected error while parsing response",
		},
		{
			name:          "No text token",
			body:          "<!--CGI-DATABEG--><p><b>p61=1</b></p><!--CGI-DATAEND-->",
			expectErr:     true,
			expectedError: "expected text token following <p> tag",
		},
		{
			name:          "No end p tag",
			body:          "<!--CGI-DATABEG--><p>p61=1<!--CGI-DATAEND-->",
			expectErr:     true,
			expectedError: "expected end </p> token following text content",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := io.NopCloser(strings.NewReader(tc.body))
			result, err := parseIP9850ResponseBody(r)

			if tc.expectErr {
				if err == nil {
					t.Errorf("expected an error, but got nil")
				} else if !strings.Contains(err.Error(), tc.expectedError) {
					t.Errorf("expected error message to contain %q, but got %q", tc.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, but got: %v", err)
				}
				if result != tc.expected {
					t.Errorf("expected result %q, but got %q", tc.expected, result)
				}
			}
		})
	}
}

func TestParseIP9850ResponseString(t *testing.T) {
	testCases := []struct {
		name           string
		response       string
		expectedOutlet string
		expectedState  PowerState
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:           "Valid ON response",
			response:       "p61=1",
			expectedOutlet: "1",
			expectedState:  PowerStateOn,
			expectErr:      false,
		},
		{
			name:           "Valid OFF response",
			response:       "p62=0",
			expectedOutlet: "2",
			expectedState:  PowerStateOff,
			expectErr:      false,
		},
		{
			name:           "Valid CYCLE response",
			response:       "p63 cycle ok,",
			expectedOutlet: "3",
			expectedState:  PowerStateCycle,
			expectErr:      false,
		},
		{
			name:           "Invalid prefix",
			response:       "p54=1",
			expectedOutlet: "4",
			expectedState:  PowerStateOn,
			expectErr:      true,
			expectedErrMsg: "expected 'p6x' for outlet status",
		},
		{
			name:           "Wrong outlet",
			response:       "p62=1",
			expectedOutlet: "1",
			expectedState:  PowerStateOn,
			expectErr:      true,
			expectedErrMsg: "expected outlet 1. Got: p62=1",
		},
		{
			name:           "Wrong state",
			response:       "p61=0",
			expectedOutlet: "1",
			expectedState:  PowerStateOn,
			expectErr:      true,
			expectedErrMsg: "expected new outlet state ON. Got: p61=0",
		},
		{
			name:           "Cycle failed",
			response:       "p63 cycle failed,",
			expectedOutlet: "3",
			expectedState:  PowerStateCycle,
			expectErr:      true,
			expectedErrMsg: "expected 'cycle ok' for outlet. Got: p63 cycle failed",
		},
		{
			name:           "Multiple outlets",
			response:       "p6A=1, p62=0",
			expectedOutlet: "1",
			expectedState:  PowerStateOn,
			expectErr:      true,
			expectedErrMsg: "expected exactly one outlet response",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := parseIP9850ResponseString(tc.response, tc.expectedOutlet, tc.expectedState)
			if tc.expectErr {
				if err == nil {
					t.Errorf("expected an error, but got nil")
				} else if !strings.Contains(err.Error(), tc.expectedErrMsg) {
					t.Errorf("expected error message to contain %q, but got %q", tc.expectedErrMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, but got: %v", err)
				}
			}
		})
	}
}
