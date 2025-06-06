package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// AppConfig holds the main application configuration
type AppConfig struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Auth       AuthConfig // Using the AuthConfig from auth_config.go
	Midtrans   MidtransConfig
	Storage    StorageConfig
	Log        LogConfig
	Monitoring MonitoringConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host            string
	Port            int
	GRPCPort        int
	HTTPPort        int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AllowedOrigins  []string
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Driver          string
	Host            string
	Port            int
	Username        string
	Password        string
	Database        string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	SSLMode         string
}

// StorageConfig holds file storage configuration
type StorageConfig struct {
	Provider      string // local, s3, gcs
	BasePath      string
	S3Bucket      string
	S3Region      string
	S3AccessKey   string
	S3SecretKey   string
	GCSBucket     string
	GCSProjectID  string
	GCSCredential string
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level       string
	Format      string
	Output      string
	EnableColor bool
}

// MonitoringConfig holds monitoring and observability configuration
type MonitoringConfig struct {
	Enabled    bool
	APMEnabled bool
	APMServer  string
	APMToken   string
	APMEnv     string
}

// NewAppConfig creates a new AppConfig with default values
func NewAppConfig() *AppConfig {
	return &AppConfig{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			GRPCPort:        9000,
			HTTPPort:        8080,
			ReadTimeout:     15 * time.Second,
			WriteTimeout:    15 * time.Second,
			ShutdownTimeout: 30 * time.Second,
			AllowedOrigins:  []string{"*"},
		},
		Database: DatabaseConfig{
			Driver:          "postgres",
			Host:            "localhost",
			Port:            5432,
			MaxIdleConns:    10,
			MaxOpenConns:    100,
			ConnMaxLifetime: 5 * time.Minute,
			SSLMode:         "disable",
		},
		Auth: AuthConfig{
			JWTSecret:           "default-dev-secret-change-in-production",
			JWTExpirationHours:  24,
			RefreshTokenSecret:  "default-refresh-secret-change-in-production",
			RefreshTokenExpiry:  7 * 24 * time.Hour,
			PasswordResetExpiry: 1 * time.Hour,
			AccessibleRoles:     map[string][]string{}, // Add this field to match auth_config.go
		},
		Storage: StorageConfig{
			Provider: "local",
			BasePath: "./uploads",
		},
		Log: LogConfig{
			Level:       "info",
			Format:      "json",
			Output:      "stdout",
			EnableColor: true,
		},
		Monitoring: MonitoringConfig{
			Enabled:    true,
			APMEnabled: false,
			APMEnv:     "development",
		},
	}
}

// LoadFromEnv loads configuration from environment variables
func (c *AppConfig) LoadFromEnv() {
	// Server config
	if host := os.Getenv("SERVER_HOST"); host != "" {
		c.Server.Host = host
	}
	if port := os.Getenv("SERVER_PORT"); port != "" {
		if portNum, err := strconv.Atoi(port); err == nil {
			c.Server.Port = portNum
		}
	}
	if grpcPort := os.Getenv("GRPC_PORT"); grpcPort != "" {
		if portNum, err := strconv.Atoi(grpcPort); err == nil {
			c.Server.GRPCPort = portNum
		}
	}
	if httpPort := os.Getenv("HTTP_PORT"); httpPort != "" {
		if portNum, err := strconv.Atoi(httpPort); err == nil {
			c.Server.HTTPPort = portNum
		}
	}
	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		c.Server.AllowedOrigins = strings.Split(origins, ",")
	}

	// Database config
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		c.Database.Host = dbHost
	}
	if dbPort := os.Getenv("DB_PORT"); dbPort != "" {
		if portNum, err := strconv.Atoi(dbPort); err == nil {
			c.Database.Port = portNum
		}
	}
	if dbUser := os.Getenv("DB_USER"); dbUser != "" {
		c.Database.Username = dbUser
	}
	if dbPass := os.Getenv("DB_PASSWORD"); dbPass != "" {
		c.Database.Password = dbPass
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		c.Database.Database = dbName
	}
	if sslMode := os.Getenv("DB_SSL_MODE"); sslMode != "" {
		c.Database.SSLMode = sslMode
	}

	// Auth config
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		c.Auth.JWTSecret = jwtSecret
	}

	// Midtrans config
	c.Midtrans.LoadFromEnv()
}
