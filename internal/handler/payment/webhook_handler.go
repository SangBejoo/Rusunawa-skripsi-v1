package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
)

// WebhookHandler handles Midtrans payment webhook callbacks
type WebhookHandler struct {
	paymentUsecase *paymentUsecase.PaymentUsecase
	midtransConfig *config.MidtransConfig
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(paymentUsecase *paymentUsecase.PaymentUsecase, midtransConfig *config.MidtransConfig) *WebhookHandler {
	return &WebhookHandler{
		paymentUsecase: paymentUsecase,
		midtransConfig: midtransConfig,
	}
}

// validateMidtransSignature validates the signature key from Midtrans
func (h *WebhookHandler) validateMidtransSignature(signatureKey string) bool {
	return signatureKey == h.midtransConfig.ServerKey
}

// MidtransCallbackRequest represents the data structure of a Midtrans callback
type MidtransCallbackRequest struct {
	TransactionTime   string `json:"transaction_time"`
	TransactionStatus string `json:"transaction_status"`
	TransactionID     string `json:"transaction_id"`
	StatusMessage     string `json:"status_message"`
	StatusCode        string `json:"status_code"`
	SignatureKey      string `json:"signature_key"`
	PaymentType       string `json:"payment_type"`
	OrderID           string `json:"order_id"`
	MerchantID        string `json:"merchant_id"`
	GrossAmount       string `json:"gross_amount"`
	FraudStatus       string `json:"fraud_status"`
	Currency          string `json:"currency"`
}

// HandleMidtransCallback processes webhook callbacks from Midtrans
func (h *WebhookHandler) HandleMidtransCallback(w http.ResponseWriter, r *http.Request) {
	// Read request body
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Parse the request body into MidtransCallbackRequest struct
	var callbackReq MidtransCallbackRequest
	err = json.Unmarshal(body, &callbackReq)
	if err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	} // Validate merchant ID
	if callbackReq.MerchantID != h.midtransConfig.MerchantID {
		http.Error(w, "Invalid merchant ID", http.StatusUnauthorized)
		return
	}

	// Validate signature key - compare with server key from config
	if !h.validateMidtransSignature(callbackReq.SignatureKey) {
		http.Error(w, "Invalid signature key", http.StatusUnauthorized)
		return
	}

	// Process the payment based on transaction status
	switch callbackReq.TransactionStatus {
	case "capture", "settlement":
		// Payment success
		err = h.processSuccessfulPayment(callbackReq)
	case "deny", "cancel", "expire", "failure":
		// Payment failed
		err = h.processFailedPayment(callbackReq)
	case "pending":
		// Payment pending
		err = h.processPendingPayment(callbackReq)
	default:
		err = fmt.Errorf("unknown transaction status: %s", callbackReq.TransactionStatus)
	}

	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to process payment: %v", err), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Callback processed successfully",
	})
}

// processSuccessfulPayment handles successful payment transactions
func (h *WebhookHandler) processSuccessfulPayment(callback MidtransCallbackRequest) error {
	// Extract payment information from the callback
	// The OrderID should follow a format like "PAY-{payment_id}"
	var paymentID int
	fmt.Sscanf(callback.OrderID, "PAY-%d", &paymentID)

	if paymentID == 0 {
		return fmt.Errorf("invalid order ID format: %s", callback.OrderID)
	}

	// Parse amount
	amount, err := strconv.ParseFloat(callback.GrossAmount, 64)
	if err != nil {
		return fmt.Errorf("invalid gross amount: %s", err)
	}

	// Get existing payment
	ctx := context.Background()
	payment, err := h.paymentUsecase.GetPayment(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}

	// Verify payment amount
	if payment.Amount != amount {
		return fmt.Errorf("payment amount mismatch: expected %.2f, got %.2f", payment.Amount, amount)
	}

	// Update payment status to verified
	// The system admin ID (1 is the default system admin)
	systemAdminID := 1
	err = h.paymentUsecase.VerifyPayment(ctx, paymentID, systemAdminID)
	if err != nil {
		return fmt.Errorf("failed to verify payment: %w", err)
	}

	// Update payment status to successful (verified)
	err = h.paymentUsecase.UpdatePaymentStatus(ctx, paymentID, entity.PaymentStatusVerified, "Payment successful via Midtrans", nil)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}

// processFailedPayment handles failed payment transactions
func (h *WebhookHandler) processFailedPayment(callback MidtransCallbackRequest) error {
	// Extract payment information from the callback
	var paymentID int
	fmt.Sscanf(callback.OrderID, "PAY-%d", &paymentID)

	if paymentID == 0 {
		return fmt.Errorf("invalid order ID format: %s", callback.OrderID)
	}

	// Get status based on transaction status
	var status entity.PaymentStatus
	switch callback.TransactionStatus {
	case "deny", "cancel", "failure":
		status = entity.PaymentStatusFailed
	case "expire":
		status = entity.PaymentStatusExpired
	default:
		status = entity.PaymentStatusFailed // Default to failed for unknown failure types
	}

	// Update payment status
	ctx := context.Background()
	notes := fmt.Sprintf("Payment %s via Midtrans: %s", callback.TransactionStatus, callback.StatusMessage)
	err := h.paymentUsecase.UpdatePaymentStatus(ctx, paymentID, status, notes, nil)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}

// processPendingPayment handles pending payment transactions
func (h *WebhookHandler) processPendingPayment(callback MidtransCallbackRequest) error {
	// Extract payment information from the callback
	var paymentID int
	fmt.Sscanf(callback.OrderID, "PAY-%d", &paymentID)

	if paymentID == 0 {
		return fmt.Errorf("invalid order ID format: %s", callback.OrderID)
	}

	// Update payment with transaction information
	ctx := context.Background()
	notes := fmt.Sprintf("Payment pending via Midtrans: %s", callback.StatusMessage)
	err := h.paymentUsecase.UpdatePaymentStatus(ctx, paymentID, entity.PaymentStatusPending, notes, nil)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}
