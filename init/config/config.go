package config

import (
	"github.com/SangBejoo/Rusunawa/util"
	"github.com/joho/godotenv"
)

type Main struct {
	Database   database
	Log        log
	RestServer restServer
	GrpcServer grpcServer
}

type database struct {
	DriverName string
	DSN        string
}

type log struct {
	Level     int
	Directory string
}

type restServer struct {
	Port int
}

type grpcServer struct {
	Port               int
	MaxMessageSize     int // Maximum message size in bytes (default: 10MB for multi-tenant)
	MaxConcurrentUsers int // Maximum concurrent tenant connections (default: 50)
	ConnectionPoolSize int // Database connection pool size (default: 20)
}

func Load() *Main {
	godotenv.Load()
	return &Main{
		Database: database{
			DriverName: util.GetEnv("DB_DRIVER", "postgres"),
			DSN:        util.GetEnv("DATABASE_URL", util.GetEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable")),
		},
		Log: log{
			Level:     util.GetEnv("LOG_LEVEL", -1),
			Directory: util.GetEnv("LOG_DIRECTORY", ""),
		},
		RestServer: restServer{
			Port: util.GetEnv("REST_PORT", 8001),
		}, GrpcServer: grpcServer{
			Port:               util.GetEnv("GRPC_PORT", 6000),
			MaxMessageSize:     util.GetEnv("GRPC_MAX_MESSAGE_SIZE", 10*1024*1024), // Default 10MB for multi-tenant
			MaxConcurrentUsers: util.GetEnv("GRPC_MAX_CONCURRENT_USERS", 50),
			ConnectionPoolSize: util.GetEnv("DB_CONNECTION_POOL_SIZE", 20),
		},
	}
}
