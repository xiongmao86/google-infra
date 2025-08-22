// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/cmd/cft/common/portdiscovery"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/lib/labservice"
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

func NewServer(logger *log.Logger, artifactDir string) (*LsNexus, *grpc.Server) {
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

func StartServer(ctx context.Context, name, defaultLogDir string) error {
	var port int
	var logDir string
	var labserviceAddr string
	var dutName string

	flagSet := flag.NewFlagSet(name, flag.ContinueOnError)
	flagSet.IntVar(&port, "port", 0, "Specify the port for the server. Default value: 0")
	flagSet.StringVar(&logDir, "logs", defaultLogDir, "Directory used for logs. Default value: "+defaultLogDir)
	// The tool is expecting to be extended, so we skip the second parameter which is the tool name.
	// Example usage:
	// lsnexus server --port=12345 --logs=/tmp/logs
	flagSet.StringVar(&labserviceAddr, "labservice", "", "Address of the labservice")
	flagSet.StringVar(&dutName, "dut", "", "Name of the DUT")

	flagSet.Parse(os.Args[2:])

	if labserviceAddr != "" || dutName != "" {
		// potential request for self-prepartion which requires received both params.
		if labserviceAddr == "" || dutName == "" {
			return fmt.Errorf("both -labservice and -dut must be provided if one is provided")
		}
	}

	logFile, err := common.CreateLogFile(logDir)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer logFile.Close()

	logger := common.NewLogger(logFile)
	log.SetOutput(logger.Writer())
	logger.Printf("User specified\n\tport: %d\n\tlog-dir: %s", port, logDir)

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("failed to create a net listener: %w", err)
	}
	err = portdiscovery.WriteServiceMetadata(name, l.Addr().String(), logger)
	if err != nil {
		return fmt.Errorf("failed to write metadata port: %w", err)
	}
	ls, server := NewServer(logger, logDir)
	logger.Println("Server created!")
	if labserviceAddr != "" {
		if err := ls.initializeByLabservice(ctx, labserviceAddr, dutName); err != nil {
			return fmt.Errorf("failed to initialize from labservice: %w", err)
		}
		logger.Println("Service intialized from labservice")
	}
	err = server.Serve(l)
	if err != nil {
		return fmt.Errorf("failed to initialize server: %w", err)
	}
	logger.Printf("Started %s on %s", name, l.Addr().String())

	return nil
}

func (service *LsNexus) setCurrentLogFileNameIfEmpty(ctx context.Context) {
	// 1. If service.currentLogFileName is not empty, return
	if service.currentLogFileName != "" {
		return
	}
	if service.cl == nil {
		service.logger.Println("Cannot set current log file name: BOLS client is not available.")
		return
	}
	// 2. Use GetFileStat of BOLS service to get the file information of fmt.Sprintf("/var/log/servod_%d/latest.DEBUG", port)
	filePath := fmt.Sprintf("/var/log/servod_%d/latest.DEBUG", service.servodPort)
	bolsReq := &bols.GetFileStatRequest{
		StationId: &bols.StationIdentifier{
			ServodPort:    service.servodPort,
			ServoSerial:   service.servodSerial,
			ContainerName: service.servodContainer,
		},
		Filepath: filePath,
	}

	bolsRsp, err := service.cl.GetFileStat(ctx, bolsReq)
	// 4. Do not return an error if error occurs. Just log it.
	if err != nil {
		service.logger.Printf("Failed to get file stat for %s from BOLS: %v", filePath, err)
		return
	}
	if bolsRsp.GetFileStats() == nil {
		service.logger.Printf("BOLS GetFileStat response for %s did not contain file stats.", filePath)
		return
	}
	resolvedPath := bolsRsp.GetFileStats().GetPath()
	if resolvedPath == "" {
		service.logger.Printf("BOLS GetFileStat response for %s contained an empty resolved path.", filePath)
		return
	}
	// 3. Then use the base name of FileStats.Path to set service.currentLogFileName.
	service.currentLogFileName = filepath.Base(resolvedPath)
	service.logger.Printf("Set currentLogFileName to: %s", service.currentLogFileName)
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

	logFile, err := common.CreateLogFile(filepath.Join(artifactDir, "lsnexus_test_server_log.txt"))
	if err != nil {
		return "", nil, fmt.Errorf("failed to create log file: %w", err)
	}
	// stopFunc will be responsible for closing logFile

	logger := common.NewLogger(logFile)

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

func (service *LsNexus) initializeByLabservice(ctx context.Context, labserviceAddr, unit string) error {
	if unit == "" {
		return fmt.Errorf("initialize by labservice: unit is not provided")
	}
	if labserviceAddr == "" {
		return fmt.Errorf("initialize by labservice: labservice address is not provided")
	}
	topology, err := labservice.DutTopology(ctx, unit, labserviceAddr)
	if err != nil {
		return fmt.Errorf("initialize by labservice: failed to get topology for unit %s: %w", unit, err)
	}
	if len(topology.GetDuts()) == 0 {
		return fmt.Errorf("initialize by labservice: no dut found for unit %s", unit)
	}
	if len(topology.GetDuts()) > 1 {
		return fmt.Errorf("initialize by labservice: more than one dut found for unit %s", unit)
	}
	dut := topology.GetDuts()[0]
	req := make(map[string]*anypb.Any)
	service.parseAndInitService(req, dut)
	service.initBolsClient("", dut)
	service.printServiceInfo()
	return nil
}

func (service *LsNexus) initBolsClient(bolsAddr string, dut *labapi.Dut) {
	if bolsAddr == "" {
		// if not provided then try to read from service or DUT.
		if service.servodContainer != "" {
			// BOLS is in a satlab. The BOLS address should be bols:9100
			bolsAddr = "bols:9100"
		} else if dut.GetChromeos().GetServo().GetServodAddress().GetAddress() != "" {
			bolsAddr = fmt.Sprintf("%s:%d",
				dut.GetChromeos().GetServo().GetServodAddress().GetAddress(), 9100)
		}
	}
	if bolsAddr == "" {
		service.logger.Println("No BOLS address configured. LSNexus will operate without a BOLS client.")
		return
	}
	service.logger.Println("Connecting to BOLS at address: ", bolsAddr)
	bolsClient, conn, clientErr := connectToBOLS(bolsAddr) // Use updated connectToBOLS
	if clientErr != nil {
		service.logger.Printf("Failed to connect to BOLS at %s: %v\n", bolsAddr, clientErr)
		// Decide if this is a fatal error for Start. Currently, it logs and continues.
	} else {
		service.cl = bolsClient
		service.bolsConn = conn // Store the connection
		service.logger.Println("Connected to BOLS")
	}
}
