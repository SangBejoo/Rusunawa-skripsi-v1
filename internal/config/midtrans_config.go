package config

import (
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
}

// NewMidtransConfig creates a new MidtransConfig with default values
func NewMidtransConfig() *MidtransConfig {
	return &MidtransConfig{
		ServerKey:   "Mid-server-qEoiIqokK2OiNz-Zf7eQh1dh",
		ClientKey:   "Mid-client-gPh2UPNhF5M5ZPNh",
		Environment: "sandbox", // Change to "production" when going live
		MerchantID:  "G793700637",
		EnabledPayments: []string{
			"credit_card",
			"bank_transfer",
			"gopay",
			"shopeepay",
			"qris",
		},
		WebhookURL: "",                                 // This should be your public webhook URL
		BaseURL:    "https://api.sandbox.midtrans.com", // Changes to api.midtrans.com in production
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

	// Set base URL based on environment
	if c.Environment == "production" {
		c.BaseURL = "https://api.midtrans.com"
	} else {
		c.BaseURL = "https://api.sandbox.midtrans.com"
	}
}

// IsProduction returns true if the environment is set to production
func (c *MidtransConfig) IsProduction() bool {
	return c.Environment == "production"
}
