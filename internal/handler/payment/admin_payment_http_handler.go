package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// StorageProvider defines file operations interface
type StorageProvider interface {
	GetFile(ctx context.Context, path string) ([]byte, error)
	SaveFile(ctx context.Context, content []byte, path string) (string, error)
	DeleteFile(ctx context.Context, path string) error
}

// AdminPaymentHTTPHandler handles HTTP requests for admin payment management
type AdminPaymentHTTPHandler struct {
	useCase         PaymentUseCase
	storageProvider StorageProvider
}

// NewAdminPaymentHTTPHandler creates a new admin payment HTTP handler
func NewAdminPaymentHTTPHandler(useCase PaymentUseCase, storageProvider StorageProvider) *AdminPaymentHTTPHandler {
	return &AdminPaymentHTTPHandler{
		useCase:         useCase,
		storageProvider: storageProvider,
	}
}

// GetPendingManualPayments handles GET /v1/admin/payments/pending
func (h *AdminPaymentHTTPHandler) GetPendingManualPayments(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Get pending payments using corrected method signature
	payments, total, err := h.useCase.GetPendingManualPayments(r.Context(), page, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get pending payments: %v", err), http.StatusInternalServerError)
		return
	}

	// Prepare response
	response := map[string]interface{}{
		"payments":    payments,
		"total_count": total,
		"page":        page,
		"limit":       limit,
		"status": map[string]string{
			"status":  "success",
			"message": "Pending manual payments retrieved successfully",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// VerifyManualPayment handles POST /v1/admin/payments/{payment_id}/verify
func (h *AdminPaymentHTTPHandler) VerifyManualPayment(w http.ResponseWriter, r *http.Request) {
	// Parse payment ID from URL path manually since we can't use mux
	pathParts := r.URL.Path
	// Extract payment_id from path like /v1/admin/payments/{payment_id}/verify
	// This is a simplified extraction - in real usage, you'd want proper routing
	var paymentID int
	if n, err := fmt.Sscanf(pathParts, "/v1/admin/payments/%d/verify", &paymentID); n != 1 || err != nil {
		http.Error(w, "Invalid payment ID in URL", http.StatusBadRequest)
		return
	}

	// Parse request body
	var req struct {
		Approved          bool   `json:"approved"`
		VerifierID        int    `json:"verifier_id"`
		VerificationNotes string `json:"verification_notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.VerifierID <= 0 {
		http.Error(w, "Verifier ID is required", http.StatusBadRequest)
		return
	}

	// Verify the payment
	payment, invoice, err := h.useCase.VerifyManualPayment(
		r.Context(),
		paymentID,
		req.Approved,
		req.VerifierID,
		req.VerificationNotes,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to verify payment: %v", err), http.StatusInternalServerError)
		return
	}

	// Prepare response
	statusMsg := "rejected"
	if req.Approved {
		statusMsg = "verified and approved"
	}

	response := map[string]interface{}{
		"payment": payment,
		"invoice": invoice,
		"status": map[string]string{
			"status":  "success",
			"message": fmt.Sprintf("Payment %s successfully", statusMsg),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetManualPaymentStats handles GET /v1/admin/payments/stats
func (h *AdminPaymentHTTPHandler) GetManualPaymentStats(w http.ResponseWriter, r *http.Request) {
	// Get pending count using corrected method signature
	_, pendingCount, err := h.useCase.GetPayments(r.Context(), "pending", nil, nil, 1, 1)
	if err != nil {
		pendingCount = 0
	}

	// Get verified count using corrected method signature
	_, verifiedCount, err := h.useCase.GetPayments(r.Context(), "verified", nil, nil, 1, 1)
	if err != nil {
		verifiedCount = 0
	}

	// Get rejected count using corrected method signature
	_, rejectedCount, err := h.useCase.GetPayments(r.Context(), "failed", nil, nil, 1, 1)
	if err != nil {
		rejectedCount = 0
	}

	response := map[string]interface{}{
		"pending_count":  pendingCount,
		"verified_count": verifiedCount,
		"rejected_count": rejectedCount,
		"status": map[string]string{
			"status":  "success",
			"message": "Manual payment statistics retrieved successfully",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetPaymentProofDetails handles GET /v1/admin/payments/{payment_id}/proof
func (h *AdminPaymentHTTPHandler) GetPaymentProofDetails(w http.ResponseWriter, r *http.Request) {
	// Parse payment ID from URL path manually since we can't use mux
	pathParts := r.URL.Path
	// Extract payment_id from path like /v1/admin/payments/{payment_id}/proof
	var paymentID int
	if n, err := fmt.Sscanf(pathParts, "/v1/admin/payments/%d/proof", &paymentID); n != 1 || err != nil {
		http.Error(w, "Invalid payment ID in URL", http.StatusBadRequest)
		return
	}

	// Get payment details
	payment, err := h.useCase.GetPayment(r.Context(), paymentID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get payment: %v", err), http.StatusInternalServerError)
		return
	}

	// Check if include_image_data parameter is set
	includeImageData := r.URL.Query().Get("include_image_data") == "true"

	response := map[string]interface{}{
		"payment": payment,
		"status": map[string]string{
			"status":  "success",
			"message": "Payment proof details retrieved successfully",
		},
	}

	// Include proof data if requested and available
	if includeImageData && payment.Proof != nil && payment.Proof.FileURL != "" {
		proofData, err := h.storageProvider.GetFile(r.Context(), payment.Proof.FileURL)
		if err == nil {
			// Get proof metadata
			proofMetadata, err := h.useCase.GetPaymentProofMetadata(r.Context(), paymentID)
			if err == nil {
				response["proof_data"] = proofData
				response["proof_metadata"] = proofMetadata
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// BulkVerifyPayments handles POST /v1/admin/payments/bulk-verify
func (h *AdminPaymentHTTPHandler) BulkVerifyPayments(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		PaymentIDs        []int  `json:"payment_ids"`
		Approved          bool   `json:"approved"`
		VerifierID        int    `json:"verifier_id"`
		VerificationNotes string `json:"verification_notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if len(req.PaymentIDs) == 0 {
		http.Error(w, "No payment IDs provided", http.StatusBadRequest)
		return
	}

	if len(req.PaymentIDs) > 50 {
		http.Error(w, "Too many payments (max 50 at once)", http.StatusBadRequest)
		return
	}

	if req.VerifierID <= 0 {
		http.Error(w, "Verifier ID is required", http.StatusBadRequest)
		return
	}

	// Process each payment
	var results []map[string]interface{}
	successCount := 0
	failureCount := 0

	for _, paymentID := range req.PaymentIDs {
		payment, invoice, err := h.useCase.VerifyManualPayment(
			r.Context(),
			paymentID,
			req.Approved,
			req.VerifierID,
			req.VerificationNotes,
		)

		result := map[string]interface{}{
			"payment_id": paymentID,
		}

		if err != nil {
			result["success"] = false
			result["error_message"] = err.Error()
			failureCount++
		} else {
			result["success"] = true
			result["payment"] = payment
			if invoice != nil {
				result["invoice"] = invoice
			}
			successCount++
		}

		results = append(results, result)
	}

	response := map[string]interface{}{
		"results":       results,
		"success_count": successCount,
		"failure_count": failureCount,
		"status": map[string]string{
			"status":  "success",
			"message": fmt.Sprintf("Bulk verification completed: %d success, %d failed", successCount, failureCount),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// RegisterAdminPaymentRoutes registers all admin payment HTTP routes
func RegisterAdminPaymentRoutes(router *mux.Router, handler *AdminPaymentHTTPHandler) {
	adminRoutes := router.PathPrefix("/v1/admin/payments").Subrouter()

	adminRoutes.HandleFunc("/pending", handler.GetPendingManualPayments).Methods("GET")
	adminRoutes.HandleFunc("/{payment_id}/verify", handler.VerifyManualPayment).Methods("POST")
	adminRoutes.HandleFunc("/{payment_id}/proof", handler.GetPaymentProofDetails).Methods("GET")
	adminRoutes.HandleFunc("/stats", handler.GetManualPaymentStats).Methods("GET")
	adminRoutes.HandleFunc("/bulk-verify", handler.BulkVerifyPayments).Methods("POST")
}
