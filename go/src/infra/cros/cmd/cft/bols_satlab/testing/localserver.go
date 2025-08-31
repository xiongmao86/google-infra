// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package testing provides a public wrapper for starting the BOLS Satlab service for testing purposes.
package testing

import (
	"go.chromium.org/infra/cros/cmd/cft/bols_satlab/internal/server"
)

// StartLocalServer initializes and starts a local BOLS Satlab gRPC server for testing.
// This function is a public wrapper around the internal server's start-up logic,
// providing a stable API for external consumers.
//
// It returns the server's address (e.g., "localhost:12345"), a function to gracefully
// stop the server, and any error encountered during setup.
func StartLocalServer(logDir string, port int) (stopFunc func(), addr string, err error) {
	return server.StartLocalServer(logDir, port)
}
