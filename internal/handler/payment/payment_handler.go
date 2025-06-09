package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	"github.com/gorilla/mux"
)

// PaymentHandler handles HTTP requests related to payments
type PaymentHandler struct {
	paymentUsecase *payment.PaymentUsecase
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentUsecase *payment.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{
		paymentUsecase: paymentUsecase,
	}
}

// CreatePayment handles request to create a new payment
func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BookingID      int     `json:"booking_id"`
		TenantID       int     `json:"tenant_id"`
		InvoiceID      int     `json:"invoice_id"`
		Amount         float64 `json:"amount"`
		PaymentMethod  string  `json:"payment_method"`
		PaymentChannel string  `json:"payment_channel"`
		Notes          string  `json:"notes"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if request.BookingID <= 0 || request.TenantID <= 0 {
		http.Error(w, "Missing required fields: booking_id and tenant_id", http.StatusBadRequest)
		return
	}

	if request.Amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	if request.PaymentMethod == "" {
		request.PaymentMethod = "manual" // Default to manual payment
	}

	// Create payment
	payment, err := h.paymentUsecase.CreatePayment(
		r.Context(),
		request.BookingID,
		request.TenantID,
		request.InvoiceID,
		request.Amount,
		request.PaymentMethod,
		request.PaymentChannel,
		request.Notes,
	)

	if err != nil {
		http.Error(w, "Failed to create payment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment created successfully",
		"data":    payment,
	})
}

// GetPayment handles request to get a payment by ID
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	// Get payment ID from URL
	vars := mux.Vars(r)
	paymentIDStr := vars["payment_id"]
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		return
	}

	// Get payment
	payment, err := h.paymentUsecase.GetPayment(r.Context(), paymentID)
	if err != nil {
		http.Error(w, "Failed to get payment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment retrieved successfully",
		"data":    payment,
	})
}

// GetPayments handles request to get a list of payments
func (h *PaymentHandler) GetPayments(w http.ResponseWriter, r *http.Request) {
	// Get query params
	query := r.URL.Query()
	status := query.Get("status")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	// Set defaults for page and limit
	page := 1
	limit := 10

	// Parse page and limit if provided
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get payments
	payments, total, err := h.paymentUsecase.GetPayments(r.Context(), status, page, limit)
	if err != nil {
		http.Error(w, "Failed to get payments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payments retrieved successfully",
		"data": map[string]interface{}{
			"payments":    payments,
			"total_count": total,
			"page":        page,
			"limit":       limit,
		},
	})
}

// GetTenantPayments handles request to get a list of payments for a specific tenant
func (h *PaymentHandler) GetTenantPayments(w http.ResponseWriter, r *http.Request) {
	// Get tenant ID from URL
	vars := mux.Vars(r)
	tenantIDStr := vars["tenant_id"]
	tenantID, err := strconv.Atoi(tenantIDStr)
	if err != nil {
		http.Error(w, "Invalid tenant ID", http.StatusBadRequest)
		return
	}

	// Get query params
	query := r.URL.Query()
	status := query.Get("status")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	// Set defaults for page and limit
	page := 1
	limit := 10

	// Parse page and limit if provided
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get tenant payments
	payments, total, err := h.paymentUsecase.GetTenantPayments(r.Context(), tenantID, status, page, limit)
	if err != nil {
		http.Error(w, "Failed to get tenant payments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Tenant payments retrieved successfully",
		"data": map[string]interface{}{
			"payments":    payments,
			"total_count": total,
			"page":        page,
			"limit":       limit,
		},
	})
}

// UpdatePaymentStatus handles request to update a payment status
func (h *PaymentHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	// Get payment ID from URL
	vars := mux.Vars(r)
	paymentIDStr := vars["payment_id"]
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		return
	}

	var request struct {
		Status     string `json:"status"`
		VerifiedBy int    `json:"verified_by"`
		Notes      string `json:"notes"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate status
	if request.Status == "" {
		http.Error(w, "Missing status", http.StatusBadRequest)
		return
	}

	// Update payment status
	payment, err := h.paymentUsecase.UpdatePaymentStatus(
		r.Context(),
		paymentID,
		request.Status,
		request.VerifiedBy,
		request.Notes,
	)

	if err != nil {
		http.Error(w, "Failed to update payment status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment status updated successfully",
		"data":    payment,
	})
}

// DeletePayment handles request to delete a payment
func (h *PaymentHandler) DeletePayment(w http.ResponseWriter, r *http.Request) {
	// This functionality would typically be restricted or not implemented
	http.Error(w, "Payment deletion is not supported", http.StatusMethodNotAllowed)
}

// UploadPaymentProof handles request to upload proof of payment
func (h *PaymentHandler) UploadPaymentProof(w http.ResponseWriter, r *http.Request) {
	// Get payment ID from URL
	vars := mux.Vars(r)
	paymentIDStr := vars["payment_id"]
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		return
	}

	// Parse the multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get file from form
	file, header, err := r.FormFile("proof_image")
	if err != nil {
		http.Error(w, "Failed to get file from form: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file content
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Get form fields
	bankName := r.FormValue("bank_name")
	accountNumber := r.FormValue("account_number")
	accountHolderName := r.FormValue("account_holder_name")
	transferDateStr := r.FormValue("transfer_date")
	notes := r.FormValue("notes")

	// Parse transfer date
	var transferDate *time.Time
	if transferDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", transferDateStr)
		if err != nil {
			http.Error(w, "Invalid transfer date format (use YYYY-MM-DD)", http.StatusBadRequest)
			return
		}
		transferDate = &parsedDate
	}

	// Upload payment proof
	proof, err := h.paymentUsecase.UploadPaymentProof(
		r.Context(),
		paymentID,
		header.Filename,
		header.Header.Get("Content-Type"),
		fileBytes,
		bankName,
		accountNumber,
		accountHolderName,
		transferDate,
		notes,
	)

	if err != nil {
		http.Error(w, "Failed to upload payment proof: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment proof uploaded successfully",
		"data":    proof,
	})
}

// GetPaymentProof handles request to get a payment proof
func (h *PaymentHandler) GetPaymentProof(w http.ResponseWriter, r *http.Request) {
	// Get payment ID from URL
	vars := mux.Vars(r)
	paymentIDStr := vars["payment_id"]
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		return
	}

	// Get payment proof
	proof, err := h.paymentUsecase.GetPaymentProof(r.Context(), paymentID)
	if err != nil {
		http.Error(w, "Failed to get payment proof: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment proof retrieved successfully",
		"data":    proof,
	})
}

// VerifyPayment handles request to verify a payment
func (h *PaymentHandler) VerifyPayment(w http.ResponseWriter, r *http.Request) {
	// Get payment ID from URL
	vars := mux.Vars(r)
	paymentIDStr := vars["payment_id"]
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		return
	}

	var request struct {
		Approved   bool   `json:"approved"`
		VerifiedBy int    `json:"verified_by"`
		Notes      string `json:"notes"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Verify payment
	payment, err := h.paymentUsecase.VerifyPayment(
		r.Context(),
		paymentID,
		request.Approved,
		request.VerifiedBy,
		request.Notes,
	)

	if err != nil {
		http.Error(w, "Failed to verify payment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": fmt.Sprintf("Payment %s successfully", payment.Status),
		"data":    payment,
	})
}

// GetInvoice handles request to get an invoice by ID
func (h *PaymentHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	// Get invoice ID from URL
	vars := mux.Vars(r)
	invoiceIDStr := vars["invoice_id"]
	invoiceID, err := strconv.Atoi(invoiceIDStr)
	if err != nil {
		http.Error(w, "Invalid invoice ID", http.StatusBadRequest)
		return
	}

	// Get invoice
	invoice, err := h.paymentUsecase.GetInvoice(r.Context(), invoiceID)
	if err != nil {
		http.Error(w, "Failed to get invoice: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Invoice retrieved successfully",
		"data":    invoice,
	})
}

// GetInvoices handles request to get a list of invoices
func (h *PaymentHandler) GetInvoices(w http.ResponseWriter, r *http.Request) {
	// Get query params
	query := r.URL.Query()
	status := query.Get("status")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	// Set defaults for page and limit
	page := 1
	limit := 10

	// Parse page and limit if provided
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get invoices
	invoices, total, err := h.paymentUsecase.GetInvoices(r.Context(), status, page, limit)
	if err != nil {
		http.Error(w, "Failed to get invoices: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Invoices retrieved successfully",
		"data": map[string]interface{}{
			"invoices":    invoices,
			"total_count": total,
			"page":        page,
			"limit":       limit,
		},
	})
}

// GetTenantInvoices handles request to get a list of invoices for a specific tenant
func (h *PaymentHandler) GetTenantInvoices(w http.ResponseWriter, r *http.Request) {
	// Get tenant ID from URL
	vars := mux.Vars(r)
	tenantIDStr := vars["tenant_id"]
	tenantID, err := strconv.Atoi(tenantIDStr)
	if err != nil {
		http.Error(w, "Invalid tenant ID", http.StatusBadRequest)
		return
	}

	// Get query params
	query := r.URL.Query()
	status := query.Get("status")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	// Set defaults for page and limit
	page := 1
	limit := 10

	// Parse page and limit if provided
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get tenant invoices
	invoices, total, err := h.paymentUsecase.GetTenantInvoices(r.Context(), tenantID, status, page, limit)
	if err != nil {
		http.Error(w, "Failed to get tenant invoices: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Tenant invoices retrieved successfully",
		"data": map[string]interface{}{
			"invoices":    invoices,
			"total_count": total,
			"page":        page,
			"limit":       limit,
		},
	})
}

// GenerateInvoice handles request to generate a new invoice for a booking
func (h *PaymentHandler) GenerateInvoice(w http.ResponseWriter, r *http.Request) {
	// Get booking ID from URL
	vars := mux.Vars(r)
	bookingIDStr := vars["booking_id"]
	bookingID, err := strconv.Atoi(bookingIDStr)
	if err != nil {
		http.Error(w, "Invalid booking ID", http.StatusBadRequest)
		return
	}

	var request struct {
		DueDate string `json:"due_date"`
		Notes   string `json:"notes"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Parse due date
	dueDate := time.Now().Add(7 * 24 * time.Hour) // Default to 7 days from now
	if request.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02", request.DueDate)
		if err != nil {
			http.Error(w, "Invalid due date format (use YYYY-MM-DD)", http.StatusBadRequest)
			return
		}
		dueDate = parsedDate
	}

	// Generate invoice
	invoice, err := h.paymentUsecase.GenerateInvoice(
		r.Context(),
		bookingID,
		dueDate,
		request.Notes,
	)

	if err != nil {
		http.Error(w, "Failed to generate invoice: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Invoice generated successfully",
		"data":    invoice,
	})
}

// SendInvoiceReminder handles request to send a reminder for an invoice
func (h *PaymentHandler) SendInvoiceReminder(w http.ResponseWriter, r *http.Request) {
	// This is a stub method as actual implementation would depend on notification system
	http.Error(w, "Invoice reminder feature not implemented yet", http.StatusNotImplemented)
}

// RegisterRoutes registers the handler routes
func (h *PaymentHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/v1/payments", h.CreatePayment).Methods("POST")
	router.HandleFunc("/v1/payments", h.GetPayments).Methods("GET")
	router.HandleFunc("/v1/payments/{payment_id}", h.GetPayment).Methods("GET")
	router.HandleFunc("/v1/payments/{payment_id}/status", h.UpdatePaymentStatus).Methods("PUT")
	router.HandleFunc("/v1/payments/{payment_id}", h.DeletePayment).Methods("DELETE")
	router.HandleFunc("/v1/payments/{payment_id}/proof", h.UploadPaymentProof).Methods("POST")
	router.HandleFunc("/v1/payments/{payment_id}/proof", h.GetPaymentProof).Methods("GET")
	router.HandleFunc("/v1/payments/{payment_id}/verify", h.VerifyPayment).Methods("POST")

	router.HandleFunc("/v1/invoices", h.GetInvoices).Methods("GET")
	router.HandleFunc("/v1/invoices/{invoice_id}", h.GetInvoice).Methods("GET")
	router.HandleFunc("/v1/tenants/{tenant_id}/invoices", h.GetTenantInvoices).Methods("GET")
	router.HandleFunc("/v1/tenants/{tenant_id}/payments", h.GetTenantPayments).Methods("GET")
	router.HandleFunc("/v1/bookings/{booking_id}/generate-invoice", h.GenerateInvoice).Methods("POST")
	router.HandleFunc("/v1/invoices/{invoice_id}/send-reminder", h.SendInvoiceReminder).Methods("POST")
}
