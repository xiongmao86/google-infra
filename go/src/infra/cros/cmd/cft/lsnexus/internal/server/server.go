// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"

	"go.chromium.org/infra/cros/cmd/cft/common/portdiscovery"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

type LsNexus struct {
	lsnexus.UnimplementedLSNexusServiceServer
	api.UnimplementedGenericServiceServer

	// During initialization.
	logger      *log.Logger
	artifactDir string

	// Filled during call to Start.
	cl       bols.BolsServiceClient
	bolsConn *grpc.ClientConn
	// dutTopology     *api.Dut
	board              string
	model              string
	pools              []string
	servodSerial       string
	servodContainer    string
	servodPort         int32
	currentLogFileName string
}

func newServer(logger *log.Logger, artifactDir string) (*LsNexus, *grpc.Server) {
	s := &LsNexus{
		logger:      logger,
		artifactDir: artifactDir,
	}
	server := grpc.NewServer()
	lsnexus.RegisterLSNexusServiceServer(server, s)
	api.RegisterGenericServiceServer(server, s)
	reflection.Register(server)

	return s, server
}

func Start(ctx context.Context, name, defaultLogDir string) error {
	args := parseInputArgs(name, defaultLogDir)
	if err := args.validate(); err != nil {
		return err
	}

	logFile, err := common.CreateLogFile(args.logDir)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer logFile.Close()

	logger := common.NewLogger(logFile)
	log.SetOutput(logger.Writer())
	logger.Printf("User specified\n\tport: %d\n\tlog-dir: %s", args.port, args.logDir)

	l, err := startListener(name, logger, args)
	if err != nil {
		return err
	}
	logger.Println("Listener started!")

	ls, server := newServer(logger, args.logDir)
	logger.Println("Server created!")

	return startServer(ctx, server, ls, args, l)
}

func startListener(name string, logger *log.Logger, args *inputArgs) (net.Listener, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", args.port))
	if err != nil {
		return nil, fmt.Errorf("failed to create a net listener: %w", err)
	}

	// Get the actual port number.
	_, portStr, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		return nil, fmt.Errorf("failed to parse listener address: %w", err)
	}

	// Write the port to lsnexus_port file.
	portFilePath := filepath.Join(args.logDir, "lsnexus_port")
	err = os.WriteFile(portFilePath, []byte(portStr), 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to write port file: %w", err)
	}
	logger.Printf("Wrote port %s to %s", portStr, portFilePath)

	err = portdiscovery.WriteServiceMetadata(name, l.Addr().String(), logger)
	if err != nil {
		return nil, fmt.Errorf("failed to write metadata port: %w", err)
	}
	return l, nil
}

func startServer(ctx context.Context, server *grpc.Server, ls *LsNexus, args *inputArgs, l net.Listener) error {
	// initialize the service state from it.
	if args.useSelfInitializetion() {
		if err := ls.initializeByLabservice(ctx, args.labserviceAddr, args.dutName); err != nil {
			return fmt.Errorf("failed to initialize from labservice: %w", err)
		}
		ls.logger.Println("Service initialized from labservice")
	}

	// Start the gRPC server in a background goroutine. This allows the main
	// thread to handle shutdown logic without blocking on the server loop.
	go func() {
		if err := server.Serve(l); err != nil {
			// Log a fatal error if the server fails to start, as this is an
			// unrecoverable state.
			ls.logger.Fatalf("failed to serve: %v", err)
		}
		ls.logger.Printf("Started server on %s", l.Addr().String())
	}()

	// Set up a channel to listen for interrupt and termination signals.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Block execution until a signal is received.
	<-sigChan
	// Upon receiving a signal, initiate a graceful shutdown.
	ls.logger.Println("Received termination signal. Shutting down server...")

	// Service was not initialized withGenericService API so we need to shut it down manually.
	if args.useSelfInitializetion() {
		// Attempt to stop the LsNexus service, which includes cleanup tasks
		// like saving logs.
		if _, err := ls.Stop(ctx, &api.GenericStopRequest{}); err != nil {
			ls.logger.Printf("Error during LsNexus Stop: %v", err)
		}
		ls.logger.Println("Service stop finished!")
	}
	// Gracefully stop the gRPC server, allowing ongoing requests to complete.
	server.GracefulStop()
	ls.logger.Println("Server stopped gracefully.")
	return nil
}

// StartServerForTesting initializes and starts an LSNexus gRPC server specifically for testing.
// It requires a BOLS address and will fail if the address is empty or connection fails.
// Returns the server's address, a function to stop the server (which also closes BOLS conn), and any error.
func StartServerForTesting(
	artifactDir string,
	board string,
	model string,
	pools []string,
	servodSerial string,
	servodContainer string,
	servodPort int32,
	bolsAddr string,
	port int) (addr string, stopFunc func(), err error) {

	logFile, err := common.CreateLogFile(artifactDir)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create log file: %w", err)
	}
	// stopFunc will be responsible for closing logFile

	logger := newLogger(logFile)
	log.SetOutput(logger.Writer())

	if bolsAddr == "" {
		logFile.Close() // Clean up log file on early exit
		return "", nil, fmt.Errorf("StartServerForTesting: BOLS address cannot be empty")
	}

	logger.Printf("StartServerForTesting: Attempting to connect to BOLS at %s", bolsAddr)
	bolsClient, bolsGrpcConn, connErr := connectToBOLS(bolsAddr)
	if connErr != nil {
		logFile.Close() // Clean up log file on early exit
		// Error is already descriptive from connectToBOLS
		return "", nil, fmt.Errorf("StartServerForTesting: %w", connErr)
	}
	logger.Printf("StartServerForTesting: Successfully connected to BOLS at %s", bolsAddr)

	lsNexusService := &LsNexus{
		logger:          logger,
		artifactDir:     artifactDir,
		board:           board,
		model:           model,
		pools:           pools,
		servodSerial:    servodSerial,
		servodContainer: servodContainer,
		servodPort:      servodPort,
		cl:              bolsClient,
		bolsConn:        bolsGrpcConn, // Store the connection
	}

	server := grpc.NewServer()
	lsnexus.RegisterLSNexusServiceServer(server, lsNexusService)
	api.RegisterGenericServiceServer(server, lsNexusService)
	reflection.Register(server)

	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		bolsGrpcConn.Close() // Clean up BOLS connection
		logFile.Close()      // Clean up log file
		return "", nil, fmt.Errorf("failed to listen: %w", err)
	}

	addr = lis.Addr().String()
	logger.Printf("LSNexus test server (via StartServerForTesting) listening on %s", addr)

	go func() {
		if errSrv := server.Serve(lis); errSrv != nil {
			if errSrv != grpc.ErrServerStopped {
				logger.Printf("LSNexus test server (via StartServerForTesting) failed to serve: %v", errSrv)
			}
		}
	}()

	stopFunc = func() {
		if lsNexusService.bolsConn != nil {
			logger.Printf("LSNexus test server: Closing BOLS client connection to %s", bolsAddr)
			if errClose := lsNexusService.bolsConn.Close(); errClose != nil {
				logger.Printf("LSNexus test server: Error closing BOLS connection: %v", errClose)
			}
		}
		server.Stop()
		logger.Printf("LSNexus test server (via StartServerForTesting) stopped on %s", addr)
		logFile.Close()
	}

	return addr, stopFunc, nil
}

// newLogger creates a logger. Using go default logger for now.
func newLogger(logFiles ...*os.File) *log.Logger {
	writers := []io.Writer{os.Stderr}
	for _, logFile := range logFiles {
		writers = append(writers, logFile)
	}
	mw := io.MultiWriter(writers...)
	return log.New(mw, "", log.LstdFlags|log.LUTC)
}
