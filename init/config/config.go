package config

import (
	"github.com/joho/godotenv"

	"github.com/SangBejoo/Rusunawa/util"
)

type Main struct {
	Database   database
	Log        log
	RestServer restServer
	GrpcServer grpcServer
}

type database struct {
	DriverName string
	Host       string
	Port       int
	Username   string
	Password   string
	DbName     string
	SslMode    string
}

type log struct {
	Level     int
	Directory string
}

type restServer struct {
	Port int
}

type grpcServer struct {
	Port int
}

func Load() *Main {
	godotenv.Load()
	return &Main{
		Database: database{
			DriverName: util.GetEnv("DB_DRIVER", "postgres"),
			Host:       util.GetEnv("DB_HOST", "localhost"),
			Port:       util.GetEnv("DB_PORT", 5432),
			Username:   util.GetEnv("DB_USERNAME", "postgres"),
			Password:   util.GetEnv("DB_PASSWORD", "postgres"),
			DbName:     util.GetEnv("DB_NAME", "postgres"),
			SslMode:    util.GetEnv("DB_SSL_MODE", "disable"),
		},
		Log: log{
			Level:     util.GetEnv("LOG_LEVEL", -1),
			Directory: util.GetEnv("LOG_DIRECTORY", ""),
		},
		RestServer: restServer{
			Port: util.GetEnv("REST_PORT", 8000),
		},
		GrpcServer: grpcServer{
			Port: util.GetEnv("GRPC_PORT", 6000),
		},
	}
}
