package main

import (
	"context"
	"fmt"
	"log/slog"
	_ "net/http/pprof"
	"time"

	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/init/logger"
	"github.com/SangBejoo/Rusunawa/init/server"
	"github.com/SangBejoo/Rusunawa/util"
)

var cfg *config.Main

func init() {
	cfg = config.Load()
	logger.Load(*cfg)
}

func main() {
	// TODO: complete usecase implementation in usecase folder
	repo := infra.LoadRepository(*cfg)
	defer func() {
		if errClose := repo.Close(); errClose != nil {
			slog.Error(fmt.Sprintf("failed to close repositories: %v", errClose))
		}
	}()

	ctx := context.Background()
	grpcServer, err := server.RunGRPCServer(ctx, *cfg, *repo)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to run grpc server: %v", err))
		return // Exit if GRPC server fails to start
	}

	err = server.RunGatewayRestServer(ctx, *cfg, *repo)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to run gateway rest server: %v", err))
		// Don't exit here as we still want GRPC to work even if REST fails
	}

	wait := util.GracefulShutdown(ctx, 5*time.Second, map[string]util.Operation{
		"grpc": func(ctx context.Context) error {
			grpcServer.GracefulStop()
			return nil
		},
	})
	<-wait
}
