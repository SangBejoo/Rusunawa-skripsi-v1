package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentRepository defines the methods required for payment data access
type PaymentRepository interface {
	GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	UpdatePaymentStatusByTransaction(ctx context.Context, transactionID, status string, paidAt *time.Time) error
	GetByID(ctx context.Context, paymentID string) (*entity.Payment, error)
}

// InvoiceRepository defines the methods required for invoice data access
type InvoiceRepository interface {
	UpdateStatus(ctx context.Context, invoiceID, status, transactionID string, paidAt *time.Time) error
}

// WebhookUsecase handles webhook business logic (struct, not interface)
type WebhookUsecase struct {
	paymentRepo PaymentRepository
	invoiceRepo InvoiceRepository
}

// NewWebhookUsecase creates a new webhook usecase
func NewWebhookUsecase(
	paymentRepo PaymentRepository,
	invoiceRepo InvoiceRepository,
) *WebhookUsecase {
	return &WebhookUsecase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
	}
}

// HandleMidtransWebhook processes webhooks from Midtrans
func (u *WebhookUsecase) HandleMidtransWebhook(ctx context.Context, transactionID, status string, amount float64) (*entity.Payment, error) {
	// Validate status from Midtrans
	validStatuses := map[string]bool{
		string(entity.PaymentStatusPending):  true,
		"waiting_approval":                   true, // Using string literal instead of enum constant
		string(entity.PaymentStatusSuccess):  true,
		string(entity.PaymentStatusFailed):   true,
		"expired":                            true, // Using string literal instead of enum constant
		string(entity.PaymentStatusRefunded): true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid payment status")
	}

	// Find payment by transaction ID
	payment, err := u.paymentRepo.GetPaymentByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, err
	}

	// Don't update if payment is already successful, unless refunding
	if payment.Status == string(entity.PaymentStatusSuccess) && status != string(entity.PaymentStatusRefunded) {
		return payment, nil
	}

	// Update payment status in the database
	var paidAt *time.Time
	if status == string(entity.PaymentStatusSuccess) {
		now := time.Now()
		paidAt = &now
	}

	if err := u.paymentRepo.UpdatePaymentStatusByTransaction(ctx, transactionID, status, paidAt); err != nil {
		return nil, err
	}

	// If payment is successful, also update the invoice
	if status == string(entity.PaymentStatusSuccess) {
		paidAtValue := *paidAt
		invoiceIDStr := fmt.Sprintf("%d", payment.InvoiceID)
		if err := u.invoiceRepo.UpdateStatus(ctx, invoiceIDStr, string(entity.InvoiceStatusPaid), transactionID, &paidAtValue); err != nil {
			return nil, err
		}
	} else if status == string(entity.PaymentStatusFailed) || status == "expired" {
		// Reset invoice status to pending if payment fails or expires
		emptyTime := time.Time{}
		invoiceIDStr := fmt.Sprintf("%d", payment.InvoiceID)
		if err := u.invoiceRepo.UpdateStatus(ctx, invoiceIDStr, string(entity.InvoiceStatusPending), "", &emptyTime); err != nil {
			return nil, err
		}
	}

	// Get the updated payment
	paymentIDStr := fmt.Sprintf("%d", payment.PaymentID)
	return u.paymentRepo.GetByID(ctx, paymentIDStr)
}

// HandleMidtransNotification processes transaction notifications from Midtrans
func (u *WebhookUsecase) HandleMidtransNotification(ctx context.Context, orderID, transactionStatus, fraudStatus string, grossAmount float64) (*entity.Payment, error) {
	// Convert Midtrans status to our internal status
	var status string
	switch transactionStatus {
	case "capture", "settlement":
		status = string(entity.PaymentStatusSuccess)

		// Check fraud status for card payments
		if fraudStatus != "" && fraudStatus != "accept" {
			status = string(entity.PaymentStatusPending)
		}

	case "pending":
		status = string(entity.PaymentStatusPending)

	case "deny", "cancel", "failure":
		status = string(entity.PaymentStatusFailed)

	case "expire":
		status = "expired" // Using string literal instead of enum constant

	case "refund":
		status = string(entity.PaymentStatusRefunded)

	default:
		return nil, errors.New("unknown transaction status")
	}

	// Now handle the webhook with the converted status
	return u.HandleMidtransWebhook(ctx, orderID, status, grossAmount)
}

// ProcessWebhook processes a webhook notification from any provider
func (u *WebhookUsecase) ProcessWebhook(ctx context.Context, webhookData map[string]interface{}) error {
	// Extract values from the webhook data
	var orderID, transactionStatus, fraudStatus string
	var grossAmount float64

	// Try to extract orderID
	if val, ok := webhookData["order_id"]; ok {
		if str, ok := val.(string); ok {
			orderID = str
		}
	}

	// Try to extract transactionStatus
	if val, ok := webhookData["transaction_status"]; ok {
		if str, ok := val.(string); ok {
			transactionStatus = str
		}
	}

	// Try to extract fraudStatus
	if val, ok := webhookData["fraud_status"]; ok {
		if str, ok := val.(string); ok {
			fraudStatus = str
		}
	}

	// Try to extract grossAmount
	if val, ok := webhookData["gross_amount"]; ok {
		switch v := val.(type) {
		case float64:
			grossAmount = v
		case string:
			// Try to parse string to float64
			var err error
			if grossAmount, err = parseStringToFloat64(v); err != nil {
				return fmt.Errorf("invalid gross_amount: %v", err)
			}
		}
	}

	if orderID == "" {
		return errors.New("order_id is required in webhook data")
	}

	// Process the webhook with the extracted values
	_, err := u.HandleMidtransNotification(ctx, orderID, transactionStatus, fraudStatus, grossAmount)
	return err
}

// ProcessMidtransWebhook processes a webhook from Midtrans via HTTP
func (u *WebhookUsecase) ProcessMidtransWebhook(w http.ResponseWriter, r *http.Request) {
	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse the JSON payload
	var notification map[string]interface{}
	if err := json.Unmarshal(body, &notification); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Process the webhook with the notification data
	if err := u.ProcessWebhook(r.Context(), notification); err != nil {
		http.Error(w, fmt.Sprintf("Failed to process webhook: %v", err), http.StatusInternalServerError)
		return
	}

	// Return a success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"success","message":"Webhook processed successfully"}`))
}

// GetPaymentByTransactionID gets a payment by its transaction ID
func (u *WebhookUsecase) GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	return u.paymentRepo.GetPaymentByTransactionID(ctx, transactionID)
}

// UpdatePaymentStatusByTransaction updates a payment's status by its transaction ID
func (u *WebhookUsecase) UpdatePaymentStatusByTransaction(ctx context.Context, transactionID, status string, paidAt *time.Time) error {
	return u.paymentRepo.UpdatePaymentStatusByTransaction(ctx, transactionID, status, paidAt)
}

// ProcessMidtransWebhookData processes a map of webhook data from Midtrans
// Renamed from ProcessMidtransWebhook to avoid duplication with HTTP handler version
func (u *WebhookUsecase) ProcessMidtransWebhookData(ctx context.Context, webhookData map[string]interface{}) error {
	// This is just a specialized version of ProcessWebhook that might have Midtrans-specific logic
	// For now, we'll just call the general ProcessWebhook method
	return u.ProcessWebhook(ctx, webhookData)
}

// Helper to parse string to float64
func parseStringToFloat64(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}
