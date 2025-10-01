// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

// TestGetCPIRPMLoginBody tests the getCPIRPMLoginBody function.
func TestGetCPIRPMLoginBody(t *testing.T) {
	// Test case 1: Successful retrieval of login body
	t.Run("success", func(t *testing.T) {
		tmpFile, err := os.CreateTemp("", "rpm_password")
		assert.NoErr(t, err)
		defer os.Remove(tmpFile.Name())

		passwordData := map[string]string{
			"CPI_USER":     "testuser",
			"CPI_PASSWORD": "testpassword",
		}
		passwordJSON, err := json.Marshal(passwordData)
		assert.NoErr(t, err)
		_, err = tmpFile.Write(passwordJSON)
		assert.NoErr(t, err)
		tmpFile.Close()
		t.Setenv("DOCKER_RPM_PASSWORD", tmpFile.Name())

		expectedBody, err := json.Marshal(map[string]string{
			"user":     "testuser",
			"password": "testpassword",
		})
		assert.NoErr(t, err)

		body, err := getCPIRPMLoginBody()
		assert.NoErr(t, err)
		assert.Loosely(t, body, should.Resemble(expectedBody))
	})

	// Test case 2: Password file not found
	t.Run("file not found", func(t *testing.T) {
		t.Setenv("DOCKER_RPM_PASSWORD", "nonexistentfile")

		_, err := getCPIRPMLoginBody()
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 3: Missing CPI_USER
	t.Run("missing user", func(t *testing.T) {
		tmpFile, err := os.CreateTemp("", "rpm_password")
		assert.NoErr(t, err)
		defer os.Remove(tmpFile.Name())

		passwordData := map[string]string{
			"CPI_PASSWORD": "testpassword",
		}
		passwordJSON, err := json.Marshal(passwordData)
		assert.NoErr(t, err)
		_, err = tmpFile.Write(passwordJSON)
		assert.NoErr(t, err)
		tmpFile.Close()
		t.Setenv("DOCKER_RPM_PASSWORD", tmpFile.Name())

		_, err = getCPIRPMLoginBody()
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 4: Missing DOCKER_RPM_PASSWORD env var
	t.Run("missing env var", func(t *testing.T) {
		const envVar = "DOCKER_RPM_PASSWORD"
		oldEnvVar, found := os.LookupEnv(envVar)
		os.Unsetenv(envVar)
		defer func() {
			if found {
				os.Setenv(envVar, oldEnvVar)
			}
		}()

		_, err := getCPIRPMLoginBody()
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 5: Malformed JSON in password file
	t.Run("malformed json", func(t *testing.T) {
		tmpFile, err := os.CreateTemp("", "rpm_password")
		assert.NoErr(t, err)
		defer os.Remove(tmpFile.Name())

		_, err = tmpFile.Write([]byte("not json"))
		assert.NoErr(t, err)
		tmpFile.Close()
		t.Setenv("DOCKER_RPM_PASSWORD", tmpFile.Name())

		_, err = getCPIRPMLoginBody()
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 6: Missing CPI_PASSWORD
	t.Run("missing password", func(t *testing.T) {
		tmpFile, err := os.CreateTemp("", "rpm_password")
		assert.NoErr(t, err)
		defer os.Remove(tmpFile.Name())

		passwordData := map[string]string{
			"CPI_USER": "testuser",
		}
		passwordJSON, err := json.Marshal(passwordData)
		assert.NoErr(t, err)
		_, err = tmpFile.Write(passwordJSON)
		assert.NoErr(t, err)
		tmpFile.Close()
		t.Setenv("DOCKER_RPM_PASSWORD", tmpFile.Name())

		_, err = getCPIRPMLoginBody()
		assert.Loosely(t, err, should.NotBeNil)
	})
}

// TestLogin tests the login function.
func TestLogin(t *testing.T) {
	originalGetCPIRPMLoginBody := getCPIRPMLoginBody
	defer func() {
		getCPIRPMLoginBody = originalGetCPIRPMLoginBody
	}()
	getCPIRPMLoginBody = func() ([]byte, error) {
		return json.Marshal(map[string]string{
			"user":     "testuser",
			"password": "testpassword",
		})
	}

	// Test case 1: Successful login
	t.Run("success", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"ResultCode": 0,
				"SessionId":  "testsessionid",
			})
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: server.Listener.Addr().String(),
			},
			HttpClient: server.Client(),
		}

		err := req.login(context.Background())
		assert.NoErr(t, err)
		assert.Loosely(t, req.SessionId, should.Equal("testsessionid"))
	})

	// Test case 2: Failed login
	t.Run("failure", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: server.Listener.Addr().String(),
			},
			HttpClient: server.Client(),
		}

		err := req.login(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 3: Login failed with non-zero result code
	t.Run("non-zero result code", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"ResultCode": 1,
				"Message":    "Invalid credentials",
			})
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: server.Listener.Addr().String(),
			},
			HttpClient: server.Client(),
		}

		err := req.login(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 4: HTTP request fails
	t.Run("http request fails", func(t *testing.T) {
		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: "localhost:12345",
			},
			HttpClient: &http.Client{},
		}

		err := req.login(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})
}

// TestSetState tests the setState function.
func TestSetState(t *testing.T) {
	t.Parallel()

	// Test case 1: Successful action
	t.Run("success", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":         "1",
					"message":    "OK",
					"resultCode": 200,
					"state":      "on",
				},
			})
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: server.Listener.Addr().String(),
				PowerunitOutlet:   "1",
				State:             "ON",
			},
			HttpClient: server.Client(),
			SessionId:  "testsessionid",
		}

		err := req.setState(context.Background())
		assert.NoErr(t, err)
	})

	// Test case 2: Failed action
	t.Run("failure", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":         "1",
					"resultCode": 500,
					"message":    "Internal Server Error",
				},
			})
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: server.Listener.Addr().String(),
				PowerunitOutlet:   "1",
				State:             "ON",
			},
			HttpClient: server.Client(),
			SessionId:  "testsessionid",
		}

		err := req.setState(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 3: Invalid outlet ID
	t.Run("invalid outlet id", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":         "9999",
					"message":    "Out-of-bounds or invalid 'outletID' specified",
					"resultCode": 400,
					"state":      "on",
				},
			})
		}))
		defer server.Close()

		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerunitOutlet: "9999",
			},
			HttpClient: server.Client(),
		}

		err := req.setState(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 4: HTTP request fails
	t.Run("http request fails", func(t *testing.T) {
		t.Parallel()
		req := &cpiRPMPowerRequest{
			BaseRequest: &RPMPowerRequest{
				PowerUnitHostname: "localhost:12345",
				PowerunitOutlet:   "1",
				State:             "ON",
			},
			HttpClient: &http.Client{},
			SessionId:  "testsessionid",
		}

		err := req.setState(context.Background())
		assert.Loosely(t, err, should.NotBeNil)
	})
}

// TestSetPowerStateCPI tests the setPowerStateCPI function.
func TestSetPowerStateCPI(t *testing.T) {
	originalGetCPIRPMLoginBody := getCPIRPMLoginBody
	defer func() {
		getCPIRPMLoginBody = originalGetCPIRPMLoginBody
	}()
	getCPIRPMLoginBody = func() ([]byte, error) {
		return json.Marshal(map[string]string{
			"user":     "testuser",
			"password": "testpassword",
		})
	}

	// Test case 1: Successful power state change
	t.Run("success", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/bulk/login" {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]any{
					"ResultCode": 0,
					"SessionId":  "testsessionid",
				})
			} else if r.URL.Path == "/bulk/outlet" {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode([]map[string]any{
					{
						"ResultCode": 200,
					},
				})
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()

		req := &RPMPowerRequest{
			PowerUnitHostname: server.Listener.Addr().String(),
			PowerunitOutlet:   "1",
			State:             "ON",
		}

		err := setPowerStateCPI(context.Background(), req)
		assert.NoErr(t, err)
	})

	// Test case 2: Login failure
	t.Run("login failure", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()

		req := &RPMPowerRequest{
			PowerUnitHostname: server.Listener.Addr().String(),
			PowerunitOutlet:   "1",
			State:             "ON",
		}

		err := setPowerStateCPI(context.Background(), req)
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 3: Action failure
	t.Run("action failure", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/bulk/login" {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]any{
					"ResultCode": 0,
					"SessionId":  "testsessionid",
				})
			} else if r.URL.Path == "/bulk/outlet" {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode([]map[string]any{
					{
						"ResultCode": 500,
						"Message":    "Internal Server Error",
					},
				})
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()

		req := &RPMPowerRequest{
			PowerUnitHostname: server.Listener.Addr().String(),
			PowerunitOutlet:   "1",
			State:             "ON",
		}

		err := setPowerStateCPI(context.Background(), req)
		assert.Loosely(t, err, should.NotBeNil)
	})

	// Test case 4: getCPIRPMLoginBody returns an error
	t.Run("get login body error", func(t *testing.T) {
		originalGetCPIRPMLoginBody := getCPIRPMLoginBody
		defer func() {
			getCPIRPMLoginBody = originalGetCPIRPMLoginBody
		}()
		getCPIRPMLoginBody = func() ([]byte, error) {
			return nil, fmt.Errorf("test error")
		}

		req := &RPMPowerRequest{
			PowerUnitHostname: "localhost:12345",
			PowerunitOutlet:   "1",
			State:             "ON",
		}

		err := setPowerStateCPI(context.Background(), req)
		assert.Loosely(t, err, should.NotBeNil)
	})
}
