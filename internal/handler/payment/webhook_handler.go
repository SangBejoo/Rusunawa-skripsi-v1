package payment

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MidtransNotification represents the notification payload from Midtrans
type MidtransNotification struct {
	TransactionTime   string `json:"transaction_time"`
	TransactionStatus string `json:"transaction_status"`
	TransactionID     string `json:"transaction_id"`
	StatusCode        string `json:"status_code"`
	SignatureKey      string `json:"signature_key"`
	PaymentType       string `json:"payment_type"`
	OrderID           string `json:"order_id"`
	GrossAmount       string `json:"gross_amount"`
	FraudStatus       string `json:"fraud_status"`
	Currency          string `json:"currency"`
}

// HandleMidtransWebhook handles Midtrans webhook notifications
func (h *PaymentHandler) HandleMidtransWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	span, ctx := apm.StartSpan(ctx, "handler.HandleMidtransWebhook", "handler")
	defer span.End()

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read webhook body: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse notification
	var notification MidtransNotification
	if err := json.Unmarshal(body, &notification); err != nil {
		log.Printf("Failed to parse webhook notification: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Log the notification
	log.Printf("Received webhook: transaction_id=%s, status=%s",
		notification.TransactionID, notification.TransactionStatus)

	// Process notification
	paymentStatus := mapMidtransStatusToPaymentStatus(notification.TransactionStatus)
	if paymentStatus == "" {
		log.Printf("Unknown transaction status: %s", notification.TransactionStatus)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Check if payment exists by transaction ID without storing the unused variable
	_, err = h.webhookUsecase.GetPaymentByTransactionID(ctx, notification.OrderID)
	if err != nil {
		log.Printf("Payment not found for transaction ID %s: %v", notification.OrderID, err)
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	// Update payment status
	var paidAt *time.Time
	if paymentStatus == string(entity.PaymentStatusSuccess) {
		now := time.Now()
		paidAt = &now
	}

	err = h.webhookUsecase.UpdatePaymentStatusByTransaction(ctx, notification.OrderID, paymentStatus, paidAt)
	if err != nil {
		log.Printf("Failed to update payment status: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

// mapMidtransStatusToPaymentStatus maps Midtrans transaction status to our payment status
func mapMidtransStatusToPaymentStatus(midtransStatus string) string {
	switch midtransStatus {
	case "capture", "settlement":
		return string(entity.PaymentStatusSuccess)
	case "pending":
		return string(entity.PaymentStatusPending)
	case "deny", "cancel", "failure":
		return string(entity.PaymentStatusFailed)
	case "expire":
		return "expired" // Use string literal instead of entity.PaymentStatusExpired
	case "refund":
		return string(entity.PaymentStatusRefunded)
	default:
		return ""
	}
}

// MidtransWebhook handles incoming webhooks from Midtrans via gRPC
func (h *PaymentHandler) MidtransWebhook(ctx context.Context, req *base.PaymentCallbackRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.MidtransWebhook", "handler")
	defer span.End()

	// Process the webhook notification
	notification := map[string]interface{}{
		"transaction_id":     req.OrderId,
		"transaction_status": req.TransactionStatus,
		"gross_amount":       req.GrossAmount,
		// Add other fields as needed
	}

	// Call ProcessWebhook which accepts a map instead of trying to use ProcessMidtransWebhook
	err := h.webhookUsecase.ProcessWebhook(ctx, notification)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to process webhook: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Webhook processed successfully",
	}, nil
}

// HandleHTTPWebhook processes a raw webhook notification from Midtrans via HTTP
func (h *PaymentHandler) HandleHTTPWebhook(w http.ResponseWriter, r *http.Request) {
	// Create a span for APM tracing
	tx := apm.TransactionFromContext(r.Context())
	ctx := apm.ContextWithTransaction(r.Context(), tx)
	span, ctx := apm.StartSpan(ctx, "handler.HandleHTTPWebhook", "handler")
	defer span.End()

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		apm.CaptureError(ctx, err).Send()
		return
	}
	defer r.Body.Close()

	// Parse the JSON payload
	var notification map[string]interface{}
	if err := json.Unmarshal(body, &notification); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Process the webhook notification
	err = h.webhookUsecase.ProcessWebhook(ctx, notification)
	if err != nil {
		http.Error(w, "Failed to process webhook", http.StatusInternalServerError)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Return a success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]string{
		"status":  "success",
		"message": "Webhook processed successfully",
	}
	json.NewEncoder(w).Encode(response)
}
