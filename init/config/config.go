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
	Port int
}

func Load() *Main {
	godotenv.Load()
	return &Main{
		Database: database{
			DriverName: util.GetEnv("DB_DRIVER", "mysql"),
			DSN:        util.GetEnv("DB_DSN", "root:password@tcp(localhost:3306)/testdb?parseTime=true"),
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
