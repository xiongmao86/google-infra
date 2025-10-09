// Command call-api just hits some Turbo CI API gRPC endpoint.
//
// To verify the API is setup correctly.
package main

import (
	"context"
	"flag"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/system/signals"
	"go.chromium.org/luci/hardcoded/chromeinfra"

	orchestratorpb "go.chromium.org/turboci/proto/go/graph/orchestrator/v1"
	orchestratorgrpcpb "go.chromium.org/turboci/proto/go/graph/orchestrator/v1/grpcpb"

	// To enable decoding of google.protobuf.Any with this type inside google.rpc.Status.details.
	_ "google.golang.org/genproto/googleapis/rpc/errdetails"
)

var apiEndpoint = flag.String("api-endpoint", "qual-staging-turboci.sandbox.googleapis.com", "API endpoint to hit")

func main() {
	flag.Parse()

	ctx := gologger.StdConfig.Use(context.Background())
	ctx, cancel := context.WithCancel(ctx)
	signals.HandleInterrupt(cancel)

	if err := connectAndRun(ctx, run); err != nil {
		errors.Log(ctx, err)
		os.Exit(1)
	}
}

func connectAndRun(ctx context.Context, run func(ctx context.Context, conn grpc.ClientConnInterface) error) error {
	scopes := []string{
		"https://www.googleapis.com/auth/androidbuild.internal",
		"https://www.googleapis.com/auth/userinfo.email",
	}

	creds, err := auth.NewAuthenticator(ctx, auth.SilentLogin, chromeinfra.SetDefaultAuthOptions(auth.Options{
		Scopes: scopes,
	})).PerRPCCredentials()
	switch {
	case err == auth.ErrLoginRequired:
		return errors.Fmt("Need to login. Run `luci-auth login -scopes \"%s\"`", strings.Join(scopes, " "))
	case err != nil:
		return errors.Fmt("failed to get per RPC credentials: %w", err)
	}

	conn, err := grpc.NewClient(*apiEndpoint,
		grpc.WithPerRPCCredentials(creds),
		grpc.WithTransportCredentials(credentials.NewTLS(nil)),
	)
	if err != nil {
		return errors.Fmt("failed to instantiate gRPC client: %w", err)
	}
	defer func() { _ = conn.Close() }()

	return run(ctx, conn)
}

func run(ctx context.Context, conn grpc.ClientConnInterface) error {
	orchestrator := orchestratorgrpcpb.NewTurboCIOrchestratorClient(conn)
	for range 10 {
		start := time.Now()
		_, err := orchestrator.WriteNodes(ctx, &orchestratorpb.WriteNodesRequest{})
		if err != nil {
			st, _ := status.FromError(err)
			if details := st.Details(); len(details) != 0 {
				logging.Errorf(ctx, "%s. Status details: %v", err, details[0])
			} else {
				logging.Errorf(ctx, "%s", err)
			}
		}
		logging.Infof(ctx, "OK: %d", time.Since(start).Milliseconds())
	}
	return nil
}
