package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	// Update this import path
	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/internal/dependency"
	"github.com/SangBejoo/Rusunawa/internal/middleware"
	"github.com/SangBejoo/Rusunawa/util"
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
	// Register obscured Scalar API docs (disabled unless SWAGGER_DOCS_TOKEN is set)
	dependency.RegisterSwaggerDocsRoutes(httpMux,
		util.GetEnv("SWAGGER_SPEC_PATH", "gen/swagger/api.swagger.json"),
		util.GetEnv("SWAGGER_DOCS_TOKEN", ""),
		"rusunawa",
	)

	// Create auth cookie middleware
	cookieMiddleware := middleware.NewAuthCookieMiddleware(
		"",       // domain - empty for localhost
		false,    // secure - false for development (should be true for HTTPS in production)
		24*60*60, // maxAge - 24 hours in seconds
	)

	// Apply middlewares in order: auth cookies -> CORS
	authHandler := cookieMiddleware.Handler(httpMux)
	corsHandler := CorsMiddleware(authHandler)

	// Start the server with CORS enabled; return server for graceful shutdown.
	address := fmt.Sprintf(":%d", cfg.RestServer.Port)
	slog.Info(fmt.Sprintf("REST Gateway server listening at %s", address))
	srv := &http.Server{Addr: address, Handler: corsHandler}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error(fmt.Sprintf("REST Gateway server error: %v", err))
		}
	}()
	// Block until SIGINT/SIGTERM, then drain in-flight requests.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
