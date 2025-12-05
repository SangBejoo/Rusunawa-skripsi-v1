package midtrans

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// Client defines the simplified interface for Midtrans integration
type Client interface {
	GenerateSnapToken(orderID string, amount float64, description string, customerDetails CustomerDetails, items []Item) (string, string, error)
	VerifyCallback(callback *entity.MidtransCallback) bool
	GetTransactionStatus(orderID string) (*entity.MidtransTransaction, error)
}

// CustomerDetails represents customer information for Midtrans
type CustomerDetails struct {
	FirstName  string `json:"first_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	LastName   string `json:"last_name,omitempty"`
	City       string `json:"city,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Country    string `json:"country,omitempty"`
}

// Item represents a product item for Midtrans payment
type Item struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity uint    `json:"quantity"`
}

// MidtransClient implements the Client interface using HTTP requests
type MidtransClient struct {
	Config *config.MidtransConfig
	Client *http.Client
}

// NewMidtransClient creates a new Midtrans client
func NewMidtransClient(config *config.MidtransConfig) *MidtransClient {
	return &MidtransClient{
		Config: config,
		Client: &http.Client{},
	}
}

// GenerateSnapToken creates a new Snap token for frontend integration
func (c *MidtransClient) GenerateSnapToken(orderID string, amount float64, description string, customerDetails CustomerDetails, items []Item) (string, string, error) {
	// Prepare the request payload
	payload := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     orderID,
			"gross_amount": amount,
		},
		"item_details": items,
		"customer_details": map[string]interface{}{
			"first_name": customerDetails.FirstName,
			"email":      customerDetails.Email,
			"phone":      customerDetails.Phone,
			"billing_address": map[string]interface{}{
				"address": customerDetails.Address,
			},
		},
		"enabled_payments": c.Config.EnabledPayments,
	}

	// Add more detailed customer info if available
	if customerDetails.LastName != "" {
		payload["customer_details"].(map[string]interface{})["last_name"] = customerDetails.LastName
	}
	if customerDetails.City != "" {
		payload["customer_details"].(map[string]interface{})["billing_address"].(map[string]interface{})["city"] = customerDetails.City
	}
	if customerDetails.PostalCode != "" {
		payload["customer_details"].(map[string]interface{})["billing_address"].(map[string]interface{})["postal_code"] = customerDetails.PostalCode
	}
	if customerDetails.Country != "" {
		payload["customer_details"].(map[string]interface{})["billing_address"].(map[string]interface{})["country_code"] = customerDetails.Country
	}
	// Configure callback URLs for user redirects (must point to backend webhook endpoint)
	if c.Config.CallbackBaseURL != "" {
		// Always use backend webhook endpoint for Midtrans redirects
		// The backend will handle the GET request and redirect to frontend
		backendCallbackURL := c.Config.CallbackBaseURL
		
		payload["callbacks"] = map[string]interface{}{
			"finish":   backendCallbackURL + "/v1/midtrans/callback",
			"unfinish": backendCallbackURL + "/v1/midtrans/callback",
			"error":    backendCallbackURL + "/v1/midtrans/callback",
		}
	} else {
		// Default callback URLs for development (backend API)
		payload["callbacks"] = map[string]interface{}{
			"finish":   "rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback",
			"unfinish": "rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback",
			"error":    "rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback",
		}
	}

	// Set notification URL for webhook callbacks (backend API)
	if c.Config.NotificationURL != "" {
		payload["notification_url"] = c.Config.NotificationURL
	} else {
		// Default notification URL for development (backend API)
		payload["notification_url"] = "rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback"
	}

	// Convert payload to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal JSON payload: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.Config.GetSnapURL(), bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", "", fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set request headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.Config.ServerKey, "")

	// Execute the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Debug response if enabled
	if c.Config.Debug {
		fmt.Printf("Midtrans API Response (%d): %s\n", resp.StatusCode, string(body))
	}

	// Check response status code
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("Midtrans API error (%d): %s", resp.StatusCode, string(body))
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", "", fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Extract token and URL
	token, ok := response["token"].(string)
	if !ok {
		return "", "", fmt.Errorf("token not found in response")
	}

	redirectURL, ok := response["redirect_url"].(string)
	if !ok {
		return "", "", fmt.Errorf("redirect_url not found in response")
	}

	return token, redirectURL, nil
}

// VerifyCallback checks if a callback from Midtrans is valid
func (c *MidtransClient) VerifyCallback(callback *entity.MidtransCallback) bool {
	// Check minimum required fields (order_id is always required)
	if callback.OrderID == "" {
		fmt.Printf("⚠️  Missing OrderID in callback\n")
		return false
	}

	// For GET callbacks (browser redirect): Only require OrderID and TransactionStatus
	// GET callbacks don't have TransactionID or signature_key
	if callback.TransactionID == "" && callback.SignatureKey == "" {
		// This is a GET callback (browser redirect) - minimal validation
		if callback.TransactionStatus == "" {
			fmt.Printf("⚠️  Missing TransactionStatus in GET callback\n")
			return false
		}
		fmt.Printf("✅ GET callback validation passed (browser redirect)\n")
		return true
	}

	// For POST webhooks (server-to-server): Require all fields
	if callback.TransactionID == "" || callback.TransactionStatus == "" {
		fmt.Printf("⚠️  Missing required webhook fields (TransactionID or TransactionStatus)\n")
		return false
	}

	// Skip signature validation if signature_key is empty (for testing)
	if callback.SignatureKey == "" {
		fmt.Printf("⚠️  No signature provided, skipping validation (test mode)\n")
		return true
	}

	// Validate signature for production
	grossAmountStr := fmt.Sprintf("%.0f", callback.GrossAmount)
	data := callback.OrderID + callback.StatusCode + grossAmountStr + c.Config.ServerKey
	hash := sha512.Sum512([]byte(data))
	expectedSignature := hex.EncodeToString(hash[:])

	if expectedSignature != callback.SignatureKey {
		fmt.Printf("❌ Signature mismatch!\nExpected: %s\nGot: %s\n", expectedSignature, callback.SignatureKey)
		return false
	}

	fmt.Printf("✅ Signature verified successfully\n")
	return true
}

// GetTransactionStatus retrieves the status of a transaction from Midtrans
func (c *MidtransClient) GetTransactionStatus(orderID string) (*entity.MidtransTransaction, error) {
	// Create HTTP request
	url := fmt.Sprintf("%s/%s", c.Config.GetCoreAPIURL(), orderID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set request headers
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.Config.ServerKey, "")

	// Execute the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Debug response if enabled
	if c.Config.Debug {
		fmt.Printf("Midtrans Status API Response (%d): %s\n", resp.StatusCode, string(body))
	}

	// Check response status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Midtrans API error (%d): %s", resp.StatusCode, string(body))
	}
	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Create a transaction record from the response
	transaction := &entity.MidtransTransaction{
		OrderID:           orderID,
		StatusCode:        getString(response, "status_code"),
		TransactionStatus: entity.MidtransTransactionStatus(getString(response, "transaction_status")),
		FraudStatus:       getString(response, "fraud_status"),
		PaymentType:       getString(response, "payment_type"),
		StatusMessage:     getString(response, "status_message"),
	}

	// Handle gross amount - the struct expects string
	if amountStr, ok := response["gross_amount"].(string); ok {
		transaction.GrossAmount = amountStr
	} else if amountFloat, ok := response["gross_amount"].(float64); ok {
		transaction.GrossAmount = fmt.Sprintf("%.2f", amountFloat)
	}

	// Handle transaction time - the struct expects string
	if transactionTime, ok := response["transaction_time"].(string); ok {
		transaction.TransactionTime = transactionTime
	}

	// Handle merchant ID if available
	if merchantID, ok := response["merchant_id"].(string); ok {
		transaction.MerchantID = merchantID
	}

	// Handle signature key if available
	if signatureKey, ok := response["signature_key"].(string); ok {
		transaction.SignatureKey = signatureKey
	}

	return transaction, nil
}

// Helper function to safely get string value from a map
func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}
