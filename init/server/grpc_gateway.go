package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	// Update this import path
	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/internal/dependency"
)

func RunGatewayRestServer(ctx context.Context, cfg config.Main, repo infra.Repository) error {
	mux := runtime.NewServeMux()

	// Configure larger message size limits for gRPC client connections
	// Use the same max message size as the server configuration
	maxMsgSize := cfg.GrpcServer.MaxMessageSize

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(maxMsgSize),
			grpc.MaxCallSendMsgSize(maxMsgSize),
		),
	}

	// Register your services here
	dependency.InitRestGatewayDependency(mux, opts, ctx, cfg)

	// Create a new HTTP mux for additional routes
	httpMux := http.NewServeMux()

	// Register the gRPC gateway routes
	httpMux.Handle("/", mux)
	// Register custom Midtrans callback endpoint
	dependency.RegisterMidtransCallbackRoute(httpMux, cfg, repo)

	// Register WebSocket routes for streaming analytics
	dependency.RegisterWebSocketRoutes(httpMux, cfg, repo)

	// Apply CORS middleware
	corsHandler := CorsMiddleware(httpMux)

	// Start the server with CORS enabled
	address := fmt.Sprintf(":%d", cfg.RestServer.Port)
	slog.Info(fmt.Sprintf("REST Gateway server listening at %s", address))
	return http.ListenAndServe(address, corsHandler)
}
