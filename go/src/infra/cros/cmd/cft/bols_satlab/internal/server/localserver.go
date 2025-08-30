// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	bols_service "go.chromium.org/chromiumos/config/go/test/api/bols"
)

// StartLocalServer initializes and starts a BOLS gRPC server for local testing or embedding.
// It sets up logging, creates the service in development mode, and listens on the specified port.
// It returns the server's address, a function to gracefully stop the server, and any setup error.
func StartLocalServer(logDir string, port int) (stopFunc func(), addr string, err error) {
	logFile, err := createLogFile(logDir)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create log file in %s: %w", logDir, err)
	}

	logger := newLogger(logFile)

	// Use true for devMode as this is for a local testing server.
	serviceImpl, err := New(context.Background(), logDir, port, true)
	if err != nil {
		logFile.Close()
		return nil, "", fmt.Errorf("failed to create new BOLS service: %w", err)
	}

	// The `New` function returns a `Server` interface. We need to assert it to the
	// concrete `*service` type to set the logger and register it as a gRPC server.
	s, ok := serviceImpl.(*service)
	if !ok {
		logFile.Close()
		return nil, "", fmt.Errorf("New() returned an unexpected type; expected *service")
	}
	s.logger = logger

	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		logFile.Close()
		return nil, "", fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	addr = lis.Addr().String()
	logger.Printf("BOLS local server listening on %s", addr)

	srv := grpc.NewServer()
	// Correctly register the concrete implementation `s`, not the interface `serviceImpl`.
	bols_service.RegisterBolsServiceServer(srv, s)

	// Start the server in a background goroutine so the function can return.
	go func() {
		if err := srv.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			logger.Printf("BOLS local server failed to serve: %v", err)
		}
	}()

	// The returned stop function will gracefully shut down the server and close the log file.
	stopFunc = func() {
		logger.Println("Stopping BOLS local server...")
		srv.GracefulStop()
		logFile.Close()
		logger.Println("BOLS local server stopped.")
	}

	return stopFunc, addr, nil
}
