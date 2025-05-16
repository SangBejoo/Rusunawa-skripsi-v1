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

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// Register your services here
	dependency.InitRestGatewayDependency(mux, opts, ctx, cfg)

	// Apply CORS middleware
	corsHandler := CorsMiddleware(mux)

	// Start the server with CORS enabled
	address := fmt.Sprintf(":%d", cfg.RestServer.Port)
	slog.Info(fmt.Sprintf("REST Gateway server listening at %s", address))
	return http.ListenAndServe(address, corsHandler)
}
