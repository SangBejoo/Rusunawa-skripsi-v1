package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
)

// MidtransWebhookMiddleware processes HTTP webhooks from Midtrans
type MidtransWebhookMiddleware struct {
	paymentUseCase PaymentUseCase
	midtransClient midtrans.Client
	logEnabled     bool
}

// NewMidtransWebhookMiddleware creates a new midtrans webhook middleware
func NewMidtransWebhookMiddleware(useCase PaymentUseCase, midtransClient midtrans.Client, logEnabled bool) *MidtransWebhookMiddleware {
	return &MidtransWebhookMiddleware{
		paymentUseCase: useCase,
		midtransClient: midtransClient,
		logEnabled:     logEnabled,
	}
}

// HandleMidtransWebhook handles HTTP webhooks from Midtrans
func (m *MidtransWebhookMiddleware) HandleMidtransWebhook(w http.ResponseWriter, r *http.Request) {

	// Add timeout to prevent hanging requests on Railway
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Create new request with timeout context
	r = r.WithContext(ctx)

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "invalid request"})
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(body)) // Replace the body for future use

	// Log the raw request if enabled
	if m.logEnabled {
		log.Printf("📥 Raw Midtrans webhook received (%d bytes):\n%s", len(body), string(body))
	}

	// Parse the JSON notification
	var notification map[string]interface{}
	if err := json.Unmarshal(body, &notification); err != nil {
		log.Printf("Error parsing notification: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "invalid JSON"})
		return
	}

	// Extract necessary fields
	orderID, _ := notification["order_id"].(string)
	transactionID, _ := notification["transaction_id"].(string)
	transactionStatus, _ := notification["transaction_status"].(string)
	statusCode, _ := notification["status_code"].(string)
	paymentType, _ := notification["payment_type"].(string)
	signatureKey, _ := notification["signature_key"].(string)

	// Extract gross amount
	var grossAmount float64
	if amount, ok := notification["gross_amount"].(string); ok {
		if _, err := fmt.Sscanf(amount, "%f", &grossAmount); err != nil {
			grossAmount = 0
		}
	} else if amount, ok := notification["gross_amount"].(float64); ok {
		grossAmount = amount
	}

	// Parse transaction time
	var transactionTime time.Time
	if timeStr, ok := notification["transaction_time"].(string); ok {
		if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
			transactionTime = t
		} else {
			transactionTime = time.Now()
		}
	} else {
		transactionTime = time.Now()
	}

	// Convert the notification to JSON string for logging
	rawNotification, _ := json.Marshal(notification)

	// Create the callback entity
	callback := entity.MidtransCallback{
		OrderID:           orderID,
		TransactionID:     transactionID,
		StatusCode:        statusCode,
		TransactionStatus: transactionStatus,
		PaymentType:       paymentType,
		GrossAmount:       grossAmount,
		TransactionTime:   transactionTime,
		SignatureKey:      signatureKey,
		RawNotification:   string(rawNotification),
	}

	// Process the callback
	log.Printf("🔍 Processing Midtrans callback - Order: %s, Status: %s, Amount: %.2f, TxID: %s",
		orderID, transactionStatus, grossAmount, transactionID)

	payment, invoice, err := m.paymentUseCase.HandleMidtransCallback(r.Context(), callback)
	if err != nil {
		log.Printf("❌ Error processing callback: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		errorResp := map[string]string{
			"status":  "error",
			"message": "internal server error",
			"details": fmt.Sprintf("%v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(errorResp)
		return
	}

	if payment == nil {
		log.Printf("⚠️  Callback processed but payment is nil - Order: %s", orderID)
	}

	// Prepare response
	response := map[string]interface{}{
		"status":   "success",
		"message":  "Callback processed successfully",
		"order_id": orderID,
	}

	// Add payment status if available
	if payment != nil {
		response["payment_status"] = string(payment.Status)
		response["payment_id"] = payment.ID
	}

	// Add invoice status if available
	if invoice != nil {
		response["invoice_status"] = string(invoice.Status)
		response["invoice_id"] = invoice.ID
	}

	// Log processing time
	if m.logEnabled {
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleMidtransCallback handles browser GET redirects. Read-only: an
// unsigned redirect must never mutate payment state. Authoritative status
// comes from the server-to-server POST webhook + GetTransactionStatus.
func (m *MidtransWebhookMiddleware) HandleMidtransCallback(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("order_id")
	status := ""
	if orderID != "" {
		if polled, err := m.midtransClient.GetTransactionStatus(orderID); err == nil {
			status = string(polled.TransactionStatus)
		}
	}
	statusMessage := "Payment is being processed"
	switch status {
	case "settlement", "capture":
		statusMessage = "Payment completed successfully"
	case "pending":
		statusMessage = "Payment is being processed"
	case "deny", "cancel", "expire", "failure":
		statusMessage = "Payment failed or was cancelled"
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<!doctype html><html><head><title>Payment Status</title></head><body><h1>%s</h1><p>Order: %s</p></body></html>`, statusMessage, orderID)
}

// Helper functions
func getStatusClass(status string) string {
	switch status {
	case "settlement", "capture":
		return "success"
	case "pending":
		return "pending"
	default:
		return "failed"
	}
}

func getPaymentID(payment *entity.Payment) int {
	if payment != nil {
		return payment.ID
	}
	return 0
}
