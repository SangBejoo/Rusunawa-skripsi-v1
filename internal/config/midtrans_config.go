package config

// MidtransConfig holds configuration details for Midtrans payment gateway
type MidtransConfig struct {
	ServerKey       string
	ClientKey       string
	Environment     string // sandbox or production
	MerchantID      string
	EnabledPayments []string
	WebhookURL      string
}

// NewMidtransConfig creates a new MidtransConfig with default values
func NewMidtransConfig() *MidtransConfig {
	return &MidtransConfig{
		ServerKey:   "",
		ClientKey:   "",
		Environment: "sandbox", // default to sandbox
		MerchantID:  "",
		EnabledPayments: []string{
			"credit_card",
			"bank_transfer",
			"gopay",
			"shopeepay",
		},
		WebhookURL: "",
	}
}

// LoadFromEnv loads Midtrans configuration from environment variables
func (c *MidtransConfig) LoadFromEnv() {
	// Load config from environment variables
	// This is just a placeholder - replace with actual implementation
	// c.ServerKey = os.Getenv("MIDTRANS_SERVER_KEY")
	// c.ClientKey = os.Getenv("MIDTRANS_CLIENT_KEY")
	// c.Environment = os.Getenv("MIDTRANS_ENVIRONMENT")
	// c.MerchantID = os.Getenv("MIDTRANS_MERCHANT_ID")
	// c.WebhookURL = os.Getenv("MIDTRANS_WEBHOOK_URL")
}

// IsProduction returns true if the environment is set to production
func (c *MidtransConfig) IsProduction() bool {
	return c.Environment == "production"
}
