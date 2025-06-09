package main

import (
	"fmt"
	"log"
	"os"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

func main() {
	// Debug: Print raw environment variables first
	fmt.Println("DEBUG - Raw environment variables:")
	fmt.Printf("MIDTRANS_SERVER_KEY: %s\n", os.Getenv("MIDTRANS_SERVER_KEY"))
	fmt.Printf("MIDTRANS_CLIENT_KEY: %s\n", os.Getenv("MIDTRANS_CLIENT_KEY"))
	fmt.Printf("MIDTRANS_MERCHANT_ID: %s\n", os.Getenv("MIDTRANS_MERCHANT_ID"))
	fmt.Printf("MIDTRANS_ENVIRONMENT: %s\n", os.Getenv("MIDTRANS_ENVIRONMENT"))

	// Debug: Validate key formats directly
	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	clientKey := os.Getenv("MIDTRANS_CLIENT_KEY")
	fmt.Println("\nDEBUG - Validating key formats:")
	fmt.Printf("Server key prefix (first 12 chars): '%s'\n", serverKey[:min(len(serverKey), 12)])
	fmt.Printf("Expected prefix: 'SB-Mid-server'\n")
	fmt.Printf("Client key prefix (first 12 chars): '%s'\n", clientKey[:min(len(clientKey), 12)])
	fmt.Printf("Expected prefix: 'SB-Mid-client'\n")

	// Create Midtrans config
	midtransConfig := config.NewMidtransConfig()
	midtransConfig.LoadFromEnv()

	// Print current configuration
	fmt.Println("\nCurrent Midtrans Configuration:")
	fmt.Printf("Server Key   : %s\n", maskString(midtransConfig.ServerKey))
	fmt.Printf("Client Key   : %s\n", maskString(midtransConfig.ClientKey))
	fmt.Printf("Environment  : %s\n", midtransConfig.Environment)
	fmt.Printf("Merchant ID  : %s\n", midtransConfig.MerchantID)

	// Validate configuration
	if !midtransConfig.Validate() {
		fmt.Println("\n[ERROR] Midtrans configuration is invalid. Please check your environment variables.")
		os.Exit(1)
	}

	// Create Midtrans clients
	fmt.Println("\nInitializing Midtrans clients...")

	// Create SNAP client
	snapClient := snap.Client{}
	env := midtrans.Sandbox
	if midtransConfig.Environment == "production" {
		env = midtrans.Production
	}
	snapClient.New(midtransConfig.ServerKey, env)

	// Create Core API client
	coreAPIClient := coreapi.Client{}
	coreAPIClient.New(midtransConfig.ServerKey, env)

	// Test connection
	fmt.Println("\nTesting Midtrans connection...")
	testSnapToken(&snapClient)

	fmt.Println("\nMidtrans configuration is valid and connection test passed.")
}

// Helper function to get minimum of two values
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Test creating a SNAP token
func testSnapToken(client *snap.Client) {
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
	snapResp, err := client.CreateTransaction(req)
	if err != nil {
		log.Fatalf("Failed to create SNAP transaction: %v", err)
	}

	fmt.Println("SNAP Token Created Successfully!")
	fmt.Printf("Token       : %s\n", snapResp.Token)
	fmt.Printf("Redirect URL: %s\n", snapResp.RedirectURL)
}

// Helper function to mask sensitive information
func maskString(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
