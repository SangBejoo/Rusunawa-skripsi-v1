package midtrans

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/util"
)

// MidtransService handles integration with the Midtrans payment gateway
type MidtransService struct {
	ClientKey    string
	ServerKey    string
	IsProduction bool
	APIBaseURL   string
}

// MidtransTransactionResponse represents the response from Midtrans API
type MidtransTransactionResponse struct {
	StatusCode            string `json:"status_code"`
	StatusMessage         string `json:"status_message"`
	TransactionID         string `json:"transaction_id"`
	OrderID               string `json:"order_id"`
	GrossAmount           string `json:"gross_amount"`
	PaymentType           string `json:"payment_type"`
	TransactionTime       string `json:"transaction_time"`
	TransactionStatus     string `json:"transaction_status"`
	VirtualAccountNumbers []struct {
		Bank     string `json:"bank"`
		VANumber string `json:"va_number"`
	} `json:"va_numbers,omitempty"`
	BillKey     string `json:"bill_key,omitempty"`
	BillerCode  string `json:"biller_code,omitempty"`
	PaymentCode string `json:"payment_code,omitempty"`
	Actions     []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"actions,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
	QRString    string `json:"qr_string,omitempty"`
}

// NewMidtransService creates a new Midtrans service instance
func NewMidtransService() *MidtransService {
	clientKey := util.GetEnv("MIDTRANS_CLIENT_KEY", "")
	serverKey := util.GetEnv("MIDTRANS_SERVER_KEY", "")
	isProduction := util.GetEnv("MIDTRANS_PRODUCTION", "false") == "true"

	baseURL := "https://api.sandbox.midtrans.com"
	if isProduction {
		baseURL = "https://api.midtrans.com"
	}

	return &MidtransService{
		ClientKey:    clientKey,
		ServerKey:    serverKey,
		IsProduction: isProduction,
		APIBaseURL:   baseURL,
	}
}

// CreateTransaction creates a new payment transaction in Midtrans
func (s *MidtransService) CreateTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransTransactionResponse, error) {
	// Create the transaction based on payment method
	switch payment.PaymentMethod {
	case "bank_transfer":
		return s.createBankTransferTransaction(payment, invoice)
	case "e_wallet":
		return s.createEWalletTransaction(payment, invoice)
	case "credit_card":
		return s.createCardTransaction(payment, invoice)
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", payment.PaymentMethod)
	}
}

// createBankTransferTransaction creates a bank transfer transaction
func (s *MidtransService) createBankTransferTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransTransactionResponse, error) {
	// Determine bank code
	bankCode := "bca"
	if payment.PaymentChannel != "" {
		bankCode = strings.ToLower(payment.PaymentChannel)
	}

	// Prepare the request payload
	payload := map[string]interface{}{
		"payment_type": "bank_transfer",
		"transaction_details": map[string]interface{}{
			"order_id":     fmt.Sprintf("INV-%d", invoice.ID),
			"gross_amount": payment.Amount,
		},
		"bank_transfer": map[string]interface{}{
			"bank": bankCode,
		},
		"customer_details": map[string]interface{}{
			"email": invoice.Booking.Tenant.Email,
			"name":  invoice.Booking.Tenant.Name,
			"phone": invoice.Booking.Tenant.Phone,
		},
		"item_details": []map[string]interface{}{
			{
				"id":       fmt.Sprintf("ROOM-%d", invoice.Booking.RoomID),
				"price":    payment.Amount,
				"quantity": 1,
				"name":     fmt.Sprintf("Payment for %s", invoice.Booking.Room.Name),
			},
		},
	}

	return s.sendTransactionRequest(payload)
}

// createEWalletTransaction creates an e-wallet transaction
func (s *MidtransService) createEWalletTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransTransactionResponse, error) {
	// Determine e-wallet type
	walletType := "gopay"
	if payment.PaymentChannel != "" {
		walletType = strings.ToLower(payment.PaymentChannel)
	}

	// Prepare the request payload
	payload := map[string]interface{}{
		"payment_type": walletType,
		"transaction_details": map[string]interface{}{
			"order_id":     fmt.Sprintf("INV-%d", invoice.ID),
			"gross_amount": payment.Amount,
		},
		"customer_details": map[string]interface{}{
			"email": invoice.Booking.Tenant.Email,
			"name":  invoice.Booking.Tenant.Name,
			"phone": invoice.Booking.Tenant.Phone,
		},
		"item_details": []map[string]interface{}{
			{
				"id":       fmt.Sprintf("ROOM-%d", invoice.Booking.RoomID),
				"price":    payment.Amount,
				"quantity": 1,
				"name":     fmt.Sprintf("Payment for %s", invoice.Booking.Room.Name),
			},
		},
	}

	return s.sendTransactionRequest(payload)
}

// createCardTransaction creates a credit card transaction
func (s *MidtransService) createCardTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransTransactionResponse, error) {
	// Prepare the request payload
	payload := map[string]interface{}{
		"payment_type": "credit_card",
		"transaction_details": map[string]interface{}{
			"order_id":     fmt.Sprintf("INV-%d", invoice.ID),
			"gross_amount": payment.Amount,
		},
		"credit_card": map[string]interface{}{
			"secure": true,
		},
		"customer_details": map[string]interface{}{
			"email": invoice.Booking.Tenant.Email,
			"name":  invoice.Booking.Tenant.Name,
			"phone": invoice.Booking.Tenant.Phone,
		},
		"item_details": []map[string]interface{}{
			{
				"id":       fmt.Sprintf("ROOM-%d", invoice.Booking.RoomID),
				"price":    payment.Amount,
				"quantity": 1,
				"name":     fmt.Sprintf("Payment for %s", invoice.Booking.Room.Name),
			},
		},
	}

	return s.sendTransactionRequest(payload)
}

// sendTransactionRequest sends the transaction request to Midtrans API
func (s *MidtransService) sendTransactionRequest(payload map[string]interface{}) (*MidtransTransactionResponse, error) {
	// Marshal the payload to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshaling payload: %w", err)
	}

	// Create the HTTP request
	url := fmt.Sprintf("%s/v2/charge", s.APIBaseURL)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonPayload)))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(s.ServerKey, "")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// Parse the response
	var response MidtransTransactionResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	// Check for errors
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("midtrans API error: %s - %s", response.StatusCode, response.StatusMessage)
	}

	return &response, nil
}

// CheckTransactionStatus checks the status of a transaction in Midtrans
func (s *MidtransService) CheckTransactionStatus(transactionID string) (*MidtransTransactionResponse, error) {
	// Create the HTTP request
	url := fmt.Sprintf("%s/v2/%s/status", s.APIBaseURL, transactionID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add headers
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(s.ServerKey, "")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// Parse the response
	var response MidtransTransactionResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	// Check for errors
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("midtrans API error: %s - %s", response.StatusCode, response.StatusMessage)
	}

	return &response, nil
}
