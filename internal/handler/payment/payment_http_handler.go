package payment

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentUC "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
)

// PaymentHTTPHandler handles HTTP requests for payment operations
type PaymentHTTPHandler struct {
	useCase paymentUC.PaymentUseCase
}

// NewPaymentHTTPHandler creates a new payment HTTP handler
func NewPaymentHTTPHandler(useCase paymentUC.PaymentUseCase) *PaymentHTTPHandler {
	return &PaymentHTTPHandler{
		useCase: useCase,
	}
}

// Simplified endpoints - image data will be included in payment/invoice responses

// CreateManualPayment handles POST /v1/payments/manual
func (h *PaymentHTTPHandler) CreateManualPayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookingID         int     `json:"booking_id"`
		TenantID          int     `json:"tenant_id"`
		InvoiceID         int     `json:"invoice_id"`
		Amount            float64 `json:"amount"`
		PaymentChannel    string  `json:"payment_channel"`
		Notes             string  `json:"notes"`
		BankName          string  `json:"bank_name"`
		AccountNumber     string  `json:"account_number"`
		AccountHolderName string  `json:"account_holder_name"`
		TransferDate      string  `json:"transfer_date"`
		FileName          string  `json:"file_name"`
		FileType          string  `json:"file_type"`
		ProofURL          string  `json:"proof_url"` // URL-only storage
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.BookingID <= 0 {
		http.Error(w, "Booking ID is required", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		http.Error(w, "Amount must be greater than 0", http.StatusBadRequest)
		return
	}
	if req.ProofURL == "" {
		http.Error(w, "Payment proof URL is required", http.StatusBadRequest)
		return
	}

	// Parse transfer date
	transferDate := time.Now()
	if req.TransferDate != "" {
		if parsedDate, err := time.Parse(time.RFC3339, req.TransferDate); err == nil {
			transferDate = parsedDate
		}
	}

	// Prepare manual payment parameters
	params := entity.ManualPaymentParams{
		BookingID:         req.BookingID,
		TenantID:          req.TenantID,
		InvoiceID:         req.InvoiceID,
		Amount:            req.Amount,
		PaymentChannel:    req.PaymentChannel,
		Notes:             req.Notes,
		FileName:          req.FileName,
		FileType:          req.FileType,
		ProofURL:          req.ProofURL,
		BankName:          req.BankName,
		AccountNumber:     req.AccountNumber,
		AccountHolderName: req.AccountHolderName,
		TransferDate:      transferDate,
	}

	// Create manual payment
	payment, proof, err := h.useCase.CreateManualPayment(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create manual payment: %v", err), http.StatusInternalServerError)
		return
	}

	// Prepare response
	response := map[string]interface{}{
		"payment": map[string]interface{}{
			"payment_id":      payment.ID,
			"booking_id":      payment.BookingID,
			"tenant_id":       payment.TenantID,
			"invoice_id":      payment.InvoiceID,
			"amount":          payment.Amount,
			"status":          payment.Status,
			"payment_method":  payment.PaymentMethod,
			"payment_channel": payment.PaymentChannel,
			"created_at":      payment.CreatedAt,
		},
		"status": map[string]string{
			"status":  "success",
			"message": "Manual payment created successfully",
		},
	}

	if proof != nil {
		response["proof"] = map[string]interface{}{
			"proof_id":    proof.ID,
			"file_name":   proof.FileName,
			"file_type":   proof.FileType,
			"proof_url":   proof.FileURL,
			"uploaded_at": proof.UploadedAt,
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
