package config

import (
	"fmt"
	"log"
	"strings"

	"github.com/SangBejoo/Rusunawa/util"
)

// MidtransConfig holds configuration details for Midtrans payment gateway
type MidtransConfig struct {
	ServerKey       string
	ClientKey       string
	Environment     string // sandbox or production
	MerchantID      string
	EnabledPayments []string
	WebhookURL      string
	BaseURL         string // API base URL determined by environment
	CallbackBaseURL string // Base URL for callbacks
	NotificationURL string // URL for Midtrans to send notifications to
	Debug           bool   // Enable debug mode for more verbose logging
}

// NewMidtransConfig creates a new MidtransConfig with default values
func NewMidtransConfig() *MidtransConfig {
	return &MidtransConfig{
		ServerKey:   "",
		ClientKey:   "",
		Environment: "sandbox",
		MerchantID:  "",
		EnabledPayments: []string{
			"credit_card",
			"bank_transfer",
			"gopay",
			"shopeepay",
			"qris",
		},
		WebhookURL:      "",
		BaseURL:         "https://app.sandbox.midtrans.com",
		NotificationURL: "",
		Debug:           true, // Enable debug mode by default for development
	}
}

// LoadFromEnv loads Midtrans configuration from environment variables
func (c *MidtransConfig) LoadFromEnv() {
	// Load config from environment variables
	c.ServerKey = util.GetEnv("MIDTRANS_SERVER_KEY", c.ServerKey)
	c.ClientKey = util.GetEnv("MIDTRANS_CLIENT_KEY", c.ClientKey)
	c.Environment = util.GetEnv("MIDTRANS_ENVIRONMENT", c.Environment)
	c.MerchantID = util.GetEnv("MIDTRANS_MERCHANT_ID", c.MerchantID)
	c.WebhookURL = util.GetEnv("MIDTRANS_WEBHOOK_URL", c.WebhookURL)
	c.CallbackBaseURL = util.GetEnv("MIDTRANS_CALLBACK_BASE_URL", c.CallbackBaseURL)
	c.NotificationURL = util.GetEnv("MIDTRANS_NOTIFICATION_URL", c.NotificationURL)

	// Check for debug flag
	debugStr := util.GetEnv("MIDTRANS_DEBUG", "true")
	c.Debug = strings.ToLower(debugStr) == "true"

	// Set base URL based on environment
	if c.Environment == "production" {
		c.BaseURL = "https://app.midtrans.com"
	} else {
		c.BaseURL = "https://app.sandbox.midtrans.com"
	}

	// Validate required fields with detailed messages
	if c.ServerKey == "" {
		log.Println("WARNING: MIDTRANS_SERVER_KEY is not set. Payment integration will not work!")
	} else {
		expectedPrefix := "SB-Mid-server-"
		if c.Environment == "production" {
			expectedPrefix = "Mid-server-"
		}

		if !strings.HasPrefix(c.ServerKey, expectedPrefix) {
			log.Printf("WARNING: MIDTRANS_SERVER_KEY format is incorrect for %s environment. Expected prefix: %s\n",
				c.Environment, expectedPrefix)
			// Extra: Warn if using production key in sandbox or vice versa
			if c.Environment == "sandbox" && strings.HasPrefix(c.ServerKey, "Mid-server-") {
				log.Println("WARNING: You are using a PRODUCTION server key in SANDBOX mode. This will NOT work. Get your SB-Mid-server- key from the Midtrans dashboard (Settings > Access Keys > Sandbox tab).")
			}
			if c.Environment == "production" && strings.HasPrefix(c.ServerKey, "SB-Mid-server-") {
				log.Println("WARNING: You are using a SANDBOX server key in PRODUCTION mode. This will NOT work. Use your production key (without SB- prefix).")
			}
		}
	}

	if c.ClientKey == "" {
		log.Println("WARNING: MIDTRANS_CLIENT_KEY is not set. Payment integration will not work!")
	} else {
		expectedPrefix := "SB-Mid-client-"
		if c.Environment == "production" {
			expectedPrefix = "Mid-client-"
		}

		if !strings.HasPrefix(c.ClientKey, expectedPrefix) {
			log.Printf("WARNING: MIDTRANS_CLIENT_KEY format is incorrect for %s environment. Expected prefix: %s\n",
				c.Environment, expectedPrefix)
			// Extra: Warn if using production key in sandbox or vice versa
			if c.Environment == "sandbox" && strings.HasPrefix(c.ClientKey, "Mid-client-") {
				log.Println("WARNING: You are using a PRODUCTION client key in SANDBOX mode. This will NOT work. Get your SB-Mid-client- key from the Midtrans dashboard (Settings > Access Keys > Sandbox tab).")
			}
			if c.Environment == "production" && strings.HasPrefix(c.ClientKey, "SB-Mid-client-") {
				log.Println("WARNING: You are using a SANDBOX client key in PRODUCTION mode. This will NOT work. Use your production key (without SB- prefix).")
			}
		}
	}

	if c.MerchantID == "" {
		log.Println("WARNING: MIDTRANS_MERCHANT_ID is not set. This may cause issues with payment verification.")
	}

	// Log configuration summary
	fmt.Printf("Midtrans configuration loaded: Environment=%s, MerchantID=%s, Debug=%v\n",
		c.Environment, c.MerchantID, c.Debug)
}

// IsProduction returns true if the environment is set to production
func (c *MidtransConfig) IsProduction() bool {
	return c.Environment == "production"
}

// Validate checks if the configuration is valid
func (c *MidtransConfig) Validate() bool {
	isValid := true

	if c.ServerKey == "" {
		log.Println("ERROR: Midtrans ServerKey is not set")
		isValid = false
	}

	if c.ClientKey == "" {
		log.Println("ERROR: Midtrans ClientKey is not set")
		isValid = false
	}

	// The environment and key prefixes must match
	if c.Environment == "sandbox" {
		// In sandbox mode, keys must have SB- prefix
		if !strings.HasPrefix(c.ServerKey, "SB-Mid-server-") {
			log.Println("ERROR: Invalid Midtrans sandbox ServerKey format. Keys should start with 'SB-Mid-server-'")
			isValid = false
		}
		if !strings.HasPrefix(c.ClientKey, "SB-Mid-client-") {
			log.Println("ERROR: Invalid Midtrans sandbox ClientKey format. Keys should start with 'SB-Mid-client-'")
			isValid = false
		}
	} else if c.Environment == "production" {
		// In production mode, keys must NOT have SB- prefix
		if strings.HasPrefix(c.ServerKey, "SB-") {
			log.Println("ERROR: Using sandbox keys with production environment. Remove 'SB-' prefix for production")
			isValid = false
		}
		if strings.HasPrefix(c.ClientKey, "SB-") {
			log.Println("ERROR: Using sandbox keys with production environment. Remove 'SB-' prefix for production")
			isValid = false
		}
		if !strings.HasPrefix(c.ServerKey, "Mid-server-") {
			log.Println("ERROR: Invalid Midtrans production ServerKey format. Keys should start with 'Mid-server-'")
			isValid = false
		}
		if !strings.HasPrefix(c.ClientKey, "Mid-client-") {
			log.Println("ERROR: Invalid Midtrans production ClientKey format. Keys should start with 'Mid-client-'")
			isValid = false
		}
	} else {
		log.Printf("ERROR: Invalid environment '%s'. Must be either 'sandbox' or 'production'", c.Environment)
		isValid = false
	}

	if isValid && c.Debug {
		log.Println("Midtrans configuration is valid")
	}

	return isValid
}

// GetBaseURL returns the base URL for API calls based on the environment
func (c *MidtransConfig) GetBaseURL() string {
	if c.IsProduction() {
		return "https://app.midtrans.com"
	}
	return "https://app.sandbox.midtrans.com"
}

// GetSnapURL returns the SNAP API URL
func (c *MidtransConfig) GetSnapURL() string {
	return c.GetBaseURL() + "/snap/v1/transactions"
}

// GetCoreAPIURL returns the Core API URL
func (c *MidtransConfig) GetCoreAPIURL() string {
	return c.GetBaseURL() + "/v2"
}
