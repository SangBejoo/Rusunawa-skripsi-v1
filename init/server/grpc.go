package server

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/internal/dependency"
	"github.com/SangBejoo/Rusunawa/internal/middleware"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.elastic.co/apm/module/apmgrpc/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func RunGRPCServer(ctx context.Context, cfg config.Main, repo infra.Repository) (*grpc.Server, error) {
	grpcPort := fmt.Sprintf(":%d", cfg.GrpcServer.Port)
	grpcConn, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("failed to listen port: %v", err)
	}

	authInterceptor := middleware.NewAuthInterceptor(jwt.NewJWTManager(jwt.Secret(), 24*time.Hour))

	// Multi-tenant optimized gRPC configuration
	// Reduced message size for concurrent tenant access (10MB vs 50MB)
	// This prevents memory exhaustion with 30+ concurrent tenants
	maxMsgSize := cfg.GrpcServer.MaxMessageSize
	if maxMsgSize > 10*1024*1024 && maxMsgSize <= 50*1024*1024 {
		// For multi-tenant environment, use smaller message size
		maxMsgSize = 10 * 1024 * 1024 // 10MB per message
		slog.Info("Multi-tenant mode: Reduced message size to 10MB for better concurrency")
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(maxMsgSize),
		grpc.MaxSendMsgSize(maxMsgSize),
		// Connection limits for multi-tenant environment
		grpc.MaxConcurrentStreams(100), // Limit concurrent streams
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     15 * time.Minute, // Close idle connections
			MaxConnectionAge:      30 * time.Minute, // Force connection refresh
			MaxConnectionAgeGrace: 5 * time.Minute,  // Grace period for active RPCs
			Time:                  5 * time.Minute,  // Ping interval
			Timeout:               1 * time.Minute,  // Ping timeout
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             30 * time.Second, // Minimum ping interval
			PermitWithoutStream: true,             // Allow pings without active streams
		}), grpc.ChainUnaryInterceptor(
			metadataInterceptor,
			apmgrpc.NewUnaryServerInterceptor(),
			authInterceptor.Unary(),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandlerContext(grpcRecoveryHandler)),
		),
		grpc.ChainStreamInterceptor(
			apmgrpc.NewStreamServerInterceptor(),
			recovery.StreamServerInterceptor(recovery.WithRecoveryHandlerContext(grpcRecoveryHandler)),
		),
	)

	dependency.InitGrpcDependency(grpcServer, repo)
	// Reflection intentionally disabled: it exposes full schema to anyone
	// who can reach the gRPC port. Use grpcurl with the bundled .proto instead.

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	for name := range grpcServer.GetServiceInfo() {
		healthServer.SetServingStatus(name, healthpb.HealthCheckResponse_SERVING)
	}
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	go grpcServer.Serve(grpcConn)
	slog.Info(fmt.Sprintf("server grpc listening at %v with RBAC enabled", grpcConn.Addr()))
	return grpcServer, nil
}

func grpcRecoveryHandler(ctx context.Context, panic interface{}) error {
	newLineRegex := regexp.MustCompile(`\r?\n`)
	stackTrace := newLineRegex.ReplaceAllString(string(debug.Stack()), " ")
	slog.Error("panic happened",
		"panic_message", panic,
		"panic_stacktrace", stackTrace)
	return status.Errorf(codes.Internal, "server error happened")
}

func metadataInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	newCtx := metadata.NewIncomingContext(ctx, md)
	return handler(newCtx, req)
}
