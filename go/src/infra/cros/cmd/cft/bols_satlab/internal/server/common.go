// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package server implement bols-service API.
package server

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"

	"google.golang.org/grpc"

	bols_service "go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/cmd/cft/bols_satlab/internal/version"
	"go.chromium.org/infra/cros/cmd/cft/common/portdiscovery"
	"go.chromium.org/infra/cros/lib/bols"
)

// Server to run service.
type Server interface {
	Run(ctx context.Context) error
}

// service holds info for server.
type service struct {
	bols.Service
	logPath string
	port    int
	devMode bool

	// Thread-safe in-memory cache for IP addresses
	ipCache      map[string]string
	ipCacheMutex sync.RWMutex

	// Initialized later.
	logger    *log.Logger
	executors map[string]bols.CommandExecutor
	mu        sync.Mutex
}

// New creates new server to perform.
func New(ctx context.Context, logPath string, port int, devMode bool) (Server, error) {
	a := &service{
		logPath:   logPath,
		port:      port,
		devMode:   devMode,
		executors: make(map[string]bols.CommandExecutor),
		ipCache:   make(map[string]string),
	}

	return a, nil
}

// startServer starts service on requested port.
func (s *service) Run(ctx context.Context) error {
	logFile, err := createLogFile(s.logPath)
	if err != nil {
		log.Fatalln("Failed to create log file: ", err)
	}
	defer func() {
		if err := logFile.Close(); err != nil {
			log.Fatalln("Failed to close log file: ", err)
		}
	}()
	logger := newLogger(logFile)
	s.logger = logger
	logger.Println("Starting bols version ", version.Version)
	logger.Println("Starting bols on port ", s.port)
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return errors.Fmt("start server: create listener at %d: %w", s.port, err)
	}
	// Log the port _after_ the conn is established server.
	logger.Println("Started server on address ", l.Addr().String())
	// Write port number to ~/.cftmeta for go/cft-port-discovery
	if err := portdiscovery.WriteServiceMetadata("bols", l.Addr().String(), logger); err != nil {
		logger.Println("Warning: error when writing to metadata file: ", err)
	}
	srv := grpc.NewServer()
	bols_service.RegisterBolsServiceServer(srv, s)

	logger.Println("service listen to request at ", l.Addr().String())
	if err := srv.Serve(l); err != nil {
		return err
	}
	logger.Println("Server stopped!")
	return err
}

// createLogFile creates a file and its parent directory for logging purpose.
func createLogFile(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	logFilePath := filepath.Join(dir, bols.DefaultLogFileName)
	// Log the full output of the command to disk.
	logFile, err := os.Create(logFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file %s: %w", logFilePath, err)
	}
	return logFile, nil
}

// newLogger creates a logger. Using go default logger for now.
func newLogger(logFile *os.File) *log.Logger {
	mw := io.MultiWriter(logFile, os.Stderr)
	return log.New(mw, "", log.LstdFlags|log.LUTC)
}
