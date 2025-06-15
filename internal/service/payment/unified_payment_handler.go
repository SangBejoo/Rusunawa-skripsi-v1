package payment

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// UnifiedPaymentHandler handles HTTP requests for the unified payment service
type UnifiedPaymentHandler struct {
	paymentService *UnifiedPaymentService
	factory        *ServiceFactory
}

// NewUnifiedPaymentHandler creates a new unified payment handler
func NewUnifiedPaymentHandler(factory *ServiceFactory) *UnifiedPaymentHandler {
	return &UnifiedPaymentHandler{
		paymentService: factory.GetUnifiedPaymentService(),
		factory:        factory,
	}
}

// CreatePaymentFlowHandler handles payment flow creation
func (h *UnifiedPaymentHandler) CreatePaymentFlowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreatePaymentFlowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	flow, err := h.paymentService.CreatePaymentFlow(ctx, req)
	if err != nil {
		log.Printf("Failed to create payment flow: %v", err)
		http.Error(w, "Failed to create payment flow: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   flow,
	})
}

// GetPaymentMethodsHandler handles payment methods retrieval
func (h *UnifiedPaymentHandler) GetPaymentMethodsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bookingIDStr := r.URL.Query().Get("booking_id")
	if bookingIDStr == "" {
		http.Error(w, "booking_id parameter is required", http.StatusBadRequest)
		return
	}

	bookingID, err := strconv.Atoi(bookingIDStr)
	if err != nil {
		http.Error(w, "Invalid booking_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	// Extract tenant_id from query parameters or request body
	tenantIDStr := r.URL.Query().Get("tenant_id")
	if tenantIDStr == "" {
		http.Error(w, "tenant_id parameter is required", http.StatusBadRequest)
		return
	}

	tenantID, err := strconv.Atoi(tenantIDStr)
	if err != nil {
		http.Error(w, "Invalid tenant_id", http.StatusBadRequest)
		return
	}

	methods, err := h.paymentService.GetPaymentMethods(ctx, bookingID, tenantID)
	if err != nil {
		log.Printf("Failed to get payment methods: %v", err)
		http.Error(w, "Failed to get payment methods: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   methods,
	})
}

// ProcessVerificationHandler handles payment verification
func (h *UnifiedPaymentHandler) ProcessVerificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	err := h.paymentService.ProcessVerification(ctx, req)
	if err != nil {
		log.Printf("Failed to process verification: %v", err)
		http.Error(w, "Failed to process verification: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Verification processed successfully",
	})
}

// PayInstallmentHandler handles installment payment
func (h *UnifiedPaymentHandler) PayInstallmentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		InstallmentID int         `json:"installment_id"`
		PaymentData   PaymentData `json:"payment_data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	err := h.paymentService.PayInstallment(ctx, req.InstallmentID, req.PaymentData)
	if err != nil {
		log.Printf("Failed to pay installment: %v", err)
		http.Error(w, "Failed to pay installment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Installment payment processed successfully",
	})
}

// GetPaymentFlowHandler retrieves payment flow by ID
func (h *UnifiedPaymentHandler) GetPaymentFlowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	flowIDStr := r.URL.Query().Get("flow_id")
	if flowIDStr == "" {
		http.Error(w, "flow_id parameter is required", http.StatusBadRequest)
		return
	}

	flowID, err := strconv.Atoi(flowIDStr)
	if err != nil {
		http.Error(w, "Invalid flow_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	flow, err := h.paymentService.GetPaymentFlow(ctx, flowID)
	if err != nil {
		log.Printf("Failed to get payment flow: %v", err)
		http.Error(w, "Failed to get payment flow: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   flow,
	})
}

// GetInstallmentsHandler retrieves installments for a payment flow
func (h *UnifiedPaymentHandler) GetInstallmentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	flowIDStr := r.URL.Query().Get("flow_id")
	if flowIDStr == "" {
		http.Error(w, "flow_id parameter is required", http.StatusBadRequest)
		return
	}

	flowID, err := strconv.Atoi(flowIDStr)
	if err != nil {
		http.Error(w, "Invalid flow_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	installments, err := h.paymentService.GetInstallments(ctx, flowID)
	if err != nil {
		log.Printf("Failed to get installments: %v", err)
		http.Error(w, "Failed to get installments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   installments,
	})
}

// MidtransCallbackHandler handles Midtrans payment callbacks
func (h *UnifiedPaymentHandler) MidtransCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var callback entity.MidtransCallback
	if err := json.NewDecoder(r.Body).Decode(&callback); err != nil {
		log.Printf("Failed to decode Midtrans callback: %v", err)
		http.Error(w, "Invalid callback data", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Process callback through unified service
	err := h.paymentService.ProcessMidtransCallback(ctx, callback)
	if err != nil {
		log.Printf("Failed to process Midtrans callback: %v", err)
		http.Error(w, "Failed to process callback", http.StatusInternalServerError)
		return
	}

	// Return success response to Midtrans
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
	})
}

// RegisterRoutes registers all unified payment routes
func (h *UnifiedPaymentHandler) RegisterRoutes(mux *http.ServeMux) {
	// Payment flow management
	mux.HandleFunc("/api/v1/payment/flows", h.CreatePaymentFlowHandler)
	mux.HandleFunc("/api/v1/payment/flows/get", h.GetPaymentFlowHandler)
	mux.HandleFunc("/api/v1/payment/methods", h.GetPaymentMethodsHandler)

	// Payment processing
	mux.HandleFunc("/api/v1/payment/verify", h.ProcessVerificationHandler)
	mux.HandleFunc("/api/v1/payment/installment/pay", h.PayInstallmentHandler)
	mux.HandleFunc("/api/v1/payment/installments", h.GetInstallmentsHandler)

	// External callbacks
	mux.HandleFunc("/api/v1/payment/midtrans/callback", h.MidtransCallbackHandler)
}

// HealthCheckHandler provides health check endpoint
func (h *UnifiedPaymentHandler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"services": map[string]string{
			"unified_payment": "active",
			"midtrans":        "active",
			"notifications":   "active",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
