// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package exec implements the lsnexus_testing for testing functionality of BOLS.
package exec

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"

	bolsSatlabTesting "go.chromium.org/infra/cros/cmd/cft/bols_satlab/testing"
	lsnexusTesting "go.chromium.org/infra/cros/cmd/cft/lsnexus/testing"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

// startServer starts the LSNexus test server, manages a local BOLS instance if requested,
// and waits for a shutdown signal to perform graceful cleanup.
func startServer(ctx context.Context, logger *log.Logger, a *args) error {
	logger.Println("lsnexus_testing server version ", Version)

	// stopBolsFunc will be nil if the local BOLS server is not started.
	var stopBolsFunc func()
	if a.localBolsPort != 0 {
		if a.bolsAddr != "" {
			return fmt.Errorf("-local_bols_port (%d) and -bols_addr (%s) cannot be used at the same time",
				a.localBolsPort, a.bolsAddr)
		}

		// Create a dedicated directory for the local BOLS server.
		bolsDir := filepath.Join(a.workingDir, "satlab")
		logger.Printf("Starting a local BOLS satlab server on port %d (logs in %s)...", a.localBolsPort, bolsDir)
		var bolsAddr string
		var err error
		stopBolsFunc, bolsAddr, err = bolsSatlabTesting.StartLocalServer(bolsDir, a.localBolsPort)
		if err != nil {
			return fmt.Errorf("Failed to start local BOLS server: %w", err)
		}
		a.bolsAddr = bolsAddr
		logger.Printf("Local BOLS server started successfully at %s", a.bolsAddr)
	}

	// Create a dedicated directory for the LSNexus server.
	lsnexusDir := filepath.Join(a.workingDir, "lsnexus")
	logFile, err := common.CreateLogFile(lsnexusDir)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer logFile.Close()

	// Use log.New and not common.NewLogger to avoid changing the default logger.
	testServerLogger := log.New(logFile, "", log.LstdFlags|log.Lshortfile)
	lsnexusTestServerAddr, stopLsNexusTestServer, err := lsnexusTesting.StartServer(
		testServerLogger,
		lsnexusDir,
		a.board,
		a.model,
		nil,
		a.servoSerial,
		a.servodContainer,
		int32(a.servodPort),
		a.bolsAddr,
		a.port,
	)
	if err != nil {
		// If the LSNexus server fails to start, we should stop the BOLS server if we started it.
		if stopBolsFunc != nil {
			stopBolsFunc()
		}
		return fmt.Errorf("failed to start LSNexus test server: %w", err)
	}

	logger.Printf("LSNexus test server started at: %s (logs in %s)", lsnexusTestServerAddr, lsnexusDir)
	logger.Println("Server is running. Press Ctrl-C to stop.")

	// Wait for the context to be cancelled (e.g., by an interrupt signal).
	<-ctx.Done()

	logger.Println("Shutdown signal received, downloading servo logs before stopping...")

	// Create a client to connect to the server we are about to shut down.
	// We do this to perform a final action (downloading logs).
	conn, err := grpc.NewClient(lsnexusTestServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// Log the error but continue with shutdown.
		logger.Printf("Failed to create LSNexus client to %s for log download: %v", lsnexusTestServerAddr, err)
	} else {
		defer conn.Close()
		cl := lsnexus.NewLSNexusServiceClient(conn)

		// Use a background context because the parent context `ctx` is already canceled.
		if _, err := cl.DownloadServoLogs(context.Background(), &lsnexus.DownloadServoLogsRequest{}); err != nil {
			logger.Printf("Failed to download servo logs via LSNexus: %v", err)
		} else {
			logger.Println("Successfully downloaded servo logs.")
		}
	}

	logger.Println("Stopping the LSNexus server...")
	stopLsNexusTestServer()
	logger.Println("LSNexus Server stopped.")

	if stopBolsFunc != nil {
		logger.Println("Stopping the BOLS server...")
		stopBolsFunc()
		logger.Println("BOLS Server stopped.")
	}
	return nil
}
