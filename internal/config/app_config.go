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
	Auth       AuthConfig  // Using the AuthConfig from auth_config.go
	Email      EmailConfig // Email configuration
	Midtrans   MidtransConfig
	Storage    StorageConfig
	Log        LogConfig
	Monitoring MonitoringConfig
	Gemini     GeminiConfig // AI service configuration
}

// EmailConfig holds email service configuration
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SenderName   string
	SenderEmail  string
	BaseURL      string // Base URL for verification links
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

// GeminiConfig holds configuration for the Google Gemini AI service
type GeminiConfig struct {
	Enabled bool
	APIKey  string
	Model   string // Default model to use
	URL     string // Base URL for Gemini API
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
		Email: EmailConfig{
			SMTPHost:     "smtp.example.com",
			SMTPPort:     587,
			SMTPUsername: "user@example.com",
			SMTPPassword: "password",
			SenderName:   "Example App",
			SenderEmail:  "noreply@example.com", BaseURL: "http://localhost:8080",
		},
		Gemini: GeminiConfig{
			Enabled: false,
			Model:   "gemini-2.0-flash",
			URL:     "https://generativelanguage.googleapis.com/v1beta/models",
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
	if driver := os.Getenv("DB_DRIVER"); driver != "" {
		c.Database.Driver = driver
	}
	if host := os.Getenv("DB_HOST"); host != "" {
		c.Database.Host = host
	}
	if port := os.Getenv("DB_PORT"); port != "" {
		if portNum, err := strconv.Atoi(port); err == nil {
			c.Database.Port = portNum
		}
	}
	if username := os.Getenv("DB_USERNAME"); username != "" {
		c.Database.Username = username
	}
	if password := os.Getenv("DB_PASSWORD"); password != "" {
		c.Database.Password = password
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		c.Database.Database = dbName
	}
	if sslMode := os.Getenv("DB_SSL_MODE"); sslMode != "" {
		c.Database.SSLMode = sslMode
	}

	// Email config
	if host := os.Getenv("SMTP_HOST"); host != "" {
		c.Email.SMTPHost = host
	}
	if port := os.Getenv("SMTP_PORT"); port != "" {
		if portNum, err := strconv.Atoi(port); err == nil {
			c.Email.SMTPPort = portNum
		}
	}
	if username := os.Getenv("SMTP_USERNAME"); username != "" {
		c.Email.SMTPUsername = username
	}
	if password := os.Getenv("SMTP_PASSWORD"); password != "" {
		c.Email.SMTPPassword = password
	}
	if senderName := os.Getenv("EMAIL_SENDER_NAME"); senderName != "" {
		c.Email.SenderName = senderName
	}
	if senderEmail := os.Getenv("EMAIL_SENDER_ADDRESS"); senderEmail != "" {
		c.Email.SenderEmail = senderEmail
	}
	if baseURL := os.Getenv("APP_BASE_URL"); baseURL != "" {
		c.Email.BaseURL = baseURL
	}

	// Auth config
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		c.Auth.JWTSecret = jwtSecret
	}

	// Midtrans config
	c.Midtrans.LoadFromEnv()
	// Gemini config
	if enabled := os.Getenv("GEMINI_ENABLED"); enabled != "" {
		c.Gemini.Enabled = enabled == "true"
	}
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		c.Gemini.APIKey = apiKey
	}
	if model := os.Getenv("GEMINI_MODEL"); model != "" {
		c.Gemini.Model = model
	}
	if url := os.Getenv("GEMINI_URL"); url != "" {
		c.Gemini.URL = url
	}
}
