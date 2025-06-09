package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

// Config holds Midtrans configuration
type Config struct {
	ServerKey       string
	ClientKey       string
	MerchantID      string
	Environment     string
	NotificationURL string
	Debug           bool
}

func main() {
	// Read config directly from .env file
	config, err := readEnvFile(".env")
	if err != nil {
		log.Fatalf("Error reading .env file: %v", err)
	}

	// Print configuration
	fmt.Println("Midtrans Configuration:")
	fmt.Printf("Server Key   : %s\n", maskString(config.ServerKey))
	fmt.Printf("Client Key   : %s\n", maskString(config.ClientKey))
	fmt.Printf("Environment  : %s\n", config.Environment)
	fmt.Printf("Merchant ID  : %s\n", config.MerchantID)
	fmt.Printf("Notification URL: %s\n", config.NotificationURL)

	// Validate configuration
	if !validateMidtransConfig(config) {
		log.Fatal("Invalid Midtrans configuration")
	}

	fmt.Println("\nConfiguration is valid! Testing Midtrans connection...")

	// Initialize Midtrans client
	var env midtrans.EnvironmentType = midtrans.Sandbox
	if config.Environment == "production" {
		env = midtrans.Production
	}

	// Create SNAP client
	snapClient := snap.Client{}
	snapClient.New(config.ServerKey, env)

	// Create a test transaction
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  fmt.Sprintf("test-order-%d", 12345),
			GrossAmt: 10000,
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: "Test",
			LName: "User",
			Email: "test@example.com",
			Phone: "08111222333",
		},
	}

	// Create SNAP transaction
	fmt.Println("Creating test transaction with Midtrans SNAP...")
	snapResp, err := snapClient.CreateTransaction(req)
	if err != nil {
		log.Fatalf("Failed to create SNAP transaction: %v", err)
	} else {
		fmt.Println("\n✅ SUCCESS! Connection to Midtrans is working properly!")
		fmt.Printf("Token       : %s\n", snapResp.Token)
		fmt.Printf("Redirect URL: %s\n", snapResp.RedirectURL)
	}
}

// readEnvFile reads the .env file and returns a Config struct
func readEnvFile(filePath string) (Config, error) {
	config := Config{
		Environment: "sandbox", // Default value
		Debug:       true,
	}

	file, err := os.Open(filePath)
	if err != nil {
		return config, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Skip comments and empty lines
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove quotes if present
		value = strings.Trim(value, `'"`)

		switch key {
		case "MIDTRANS_SERVER_KEY":
			config.ServerKey = value
		case "MIDTRANS_CLIENT_KEY":
			config.ClientKey = value
		case "MIDTRANS_MERCHANT_ID":
			config.MerchantID = value
		case "MIDTRANS_ENVIRONMENT":
			config.Environment = value
		case "MIDTRANS_NOTIFICATION_URL":
			config.NotificationURL = value
		case "MIDTRANS_DEBUG":
			config.Debug = (value == "true")
		}
	}

	return config, scanner.Err()
}

// validateMidtransConfig validates the Midtrans configuration
func validateMidtransConfig(config Config) bool {
	isValid := true

	// Check server key
	if config.ServerKey == "" {
		fmt.Println("❌ ERROR: Midtrans ServerKey is not set")
		isValid = false
	} else {
		expectedPrefix := "SB-Mid-server-"
		if config.Environment == "production" {
			expectedPrefix = "Mid-server-"
		}

		if !strings.HasPrefix(config.ServerKey, expectedPrefix) {
			fmt.Printf("❌ ERROR: Invalid Midtrans %s ServerKey format. Should start with '%s'\n",
				config.Environment, expectedPrefix)
			isValid = false
		} else {
			fmt.Printf("✅ Server key format is valid for %s environment\n", config.Environment)
		}
	}

	// Check client key
	if config.ClientKey == "" {
		fmt.Println("❌ ERROR: Midtrans ClientKey is not set")
		isValid = false
	} else {
		expectedPrefix := "SB-Mid-client-"
		if config.Environment == "production" {
			expectedPrefix = "Mid-client-"
		}

		if !strings.HasPrefix(config.ClientKey, expectedPrefix) {
			fmt.Printf("❌ ERROR: Invalid Midtrans %s ClientKey format. Should start with '%s'\n",
				config.Environment, expectedPrefix)
			isValid = false
		} else {
			fmt.Printf("✅ Client key format is valid for %s environment\n", config.Environment)
		}
	}

	// Check merchant ID
	if config.MerchantID == "" {
		fmt.Println("⚠️ WARNING: Midtrans MerchantID is not set")
		// Not making this an error since it might work without it
	} else {
		fmt.Println("✅ Merchant ID is set")
	}

	return isValid
}

// Helper function to mask sensitive information
func maskString(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
