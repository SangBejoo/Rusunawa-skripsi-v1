package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/usecase/midtrans"
	"github.com/gorilla/mux"
)

// MidtransHandler handles HTTP requests related to Midtrans integration
type MidtransHandler struct {
	midtransUsecase *midtrans.MidtransUsecase
}

// NewMidtransHandler creates a new midtrans handler
func NewMidtransHandler(midtransUsecase *midtrans.MidtransUsecase) *MidtransHandler {
	return &MidtransHandler{
		midtransUsecase: midtransUsecase,
	}
}

// InitiatePayment handles request to initiate a payment using Midtrans
func (h *MidtransHandler) InitiatePayment(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BookingID       int                    `json:"booking_id"`
		InvoiceID       int                    `json:"invoice_id"`
		Amount          float64                `json:"amount"`
		PaymentType     string                 `json:"payment_type"`
		CustomerDetails entity.CustomerDetails `json:"customer_details"`
		OrderID         string                 `json:"order_id"`
		Items           []entity.PaymentItem   `json:"items"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if request.BookingID <= 0 {
		http.Error(w, "Missing booking ID", http.StatusBadRequest)
		return
	}

	if request.Amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	// Initiate payment through Midtrans
	payment, err := h.midtransUsecase.InitiatePayment(
		r.Context(),
		request.BookingID,
		request.InvoiceID,
		request.Amount,
		request.PaymentType,
		&request.CustomerDetails,
		request.OrderID,
		request.Items,
	)

	if err != nil {
		http.Error(w, "Failed to initiate payment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	response := map[string]interface{}{
		"transaction_id": payment.TransactionID,
		"payment_url":    payment.PaymentURL,
		"status":         payment.Status,
		"created_at":     payment.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":    response,
		"message": "Payment initiated successfully",
		"status":  "success",
	})
}

// HandleCallback processes the callback from Midtrans payment notification
func (h *MidtransHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var notification struct {
		TransactionID     string `json:"transaction_id"`
		OrderID           string `json:"order_id"`
		StatusCode        string `json:"status_code"`
		TransactionStatus string `json:"transaction_status"`
		PaymentType       string `json:"payment_type"`
		GrossAmount       string `json:"gross_amount"`
		TransactionTime   string `json:"transaction_time"`
		SignatureKey      string `json:"signature_key"`
	}

	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		http.Error(w, "Invalid notification data", http.StatusBadRequest)
		return
	}

	// Convert gross amount to float
	grossAmount, err := strconv.ParseFloat(notification.GrossAmount, 64)
	if err != nil {
		http.Error(w, "Invalid gross amount", http.StatusBadRequest)
		return
	}

	// Parse transaction time
	transactionTime, err := time.Parse("2006-01-02 15:04:05", notification.TransactionTime)
	if err != nil {
		// Try alternative format
		transactionTime, err = time.Parse(time.RFC3339, notification.TransactionTime)
		if err != nil {
			transactionTime = time.Now() // Default to current time if parsing fails
		}
	}

	// Process callback
	payment, err := h.midtransUsecase.HandleCallback(
		r.Context(),
		notification.TransactionID,
		notification.OrderID,
		notification.StatusCode,
		notification.TransactionStatus,
		notification.PaymentType,
		grossAmount,
		transactionTime,
		notification.SignatureKey,
	)

	if err != nil {
		// Log the error but still return OK to Midtrans
		fmt.Printf("Error processing Midtrans callback: %v\n", err)
		// Still send 200 OK to prevent Midtrans from retrying
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"message": "Callback received with errors",
		})
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Callback processed successfully",
		"data": map[string]interface{}{
			"order_id":       notification.OrderID,
			"payment_status": payment.Status,
		},
	})
}

// CheckPaymentStatus checks the status of a payment using Midtrans
func (h *MidtransHandler) CheckPaymentStatus(w http.ResponseWriter, r *http.Request) {
	// Get order ID from URL
	vars := mux.Vars(r)
	orderID := vars["order_id"]

	if orderID == "" {
		http.Error(w, "Missing order ID", http.StatusBadRequest)
		return
	}

	// Check payment status
	transaction, err := h.midtransUsecase.CheckPaymentStatus(r.Context(), orderID)
	if err != nil {
		http.Error(w, "Failed to check payment status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment status retrieved successfully",
		"data": map[string]interface{}{
			"transaction_status": transaction.TransactionStatus,
			"fraud_status":       transaction.FraudStatus,
			"amount":             transaction.GrossAmount,
			"payment_type":       transaction.PaymentType,
			"transaction_time":   transaction.TransactionTime,
			"raw_response":       transaction.RawResponse,
		},
	})
}

// GenerateSnapToken generates a SNAP token for frontend integration
func (h *MidtransHandler) GenerateSnapToken(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BookingID       int `json:"bookingId"`
		InvoiceID       int `json:"invoiceId"`
		CustomerDetails struct {
			FirstName  string `json:"firstName"`
			LastName   string `json:"lastName"`
			Email      string `json:"email"`
			Phone      string `json:"phone"`
			Address    string `json:"address"`
			City       string `json:"city"`
			PostalCode string `json:"postalCode"`
			Country    string `json:"country"`
		} `json:"customerDetails"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if request.InvoiceID <= 0 && request.BookingID <= 0 {
		http.Error(w, "Missing invoiceId or bookingId", http.StatusBadRequest)
		return
	}

	customerDetails := &entity.CustomerDetails{
		FirstName:  request.CustomerDetails.FirstName,
		LastName:   request.CustomerDetails.LastName,
		Email:      request.CustomerDetails.Email,
		Phone:      request.CustomerDetails.Phone,
		Address:    request.CustomerDetails.Address,
		City:       request.CustomerDetails.City,
		PostalCode: request.CustomerDetails.PostalCode,
		Country:    request.CustomerDetails.Country,
	}

	tokenResult, err := h.midtransUsecase.GenerateSnapToken(
		r.Context(),
		request.BookingID,
		request.InvoiceID,
		customerDetails,
	)
	if err != nil {
		http.Error(w, "Failed to generate SNAP token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"token":       tokenResult.Token,
		"redirectUrl": tokenResult.RedirectURL,
		"status": map[string]interface{}{
			"message": "SNAP token generated successfully",
			"status":  "OK",
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetPaymentLinks retrieves payment links for a specific tenant type and rental type
func (h *MidtransHandler) GetPaymentLinks(w http.ResponseWriter, r *http.Request) {
	// Get query params
	query := r.URL.Query()
	tenantType := query.Get("tenant_type")
	rentalType := query.Get("rental_type")

	// Get payment links
	links, err := h.midtransUsecase.GetPaymentLinks(r.Context(), tenantType, rentalType)
	if err != nil {
		http.Error(w, "Failed to get payment links: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment links retrieved successfully",
		"data":    links,
	})
}

// CreatePaymentLink creates a new payment link
func (h *MidtransHandler) CreatePaymentLink(w http.ResponseWriter, r *http.Request) {
	var request struct {
		TenantType  string `json:"tenant_type"`
		RentalType  string `json:"rental_type"`
		PaymentLink string `json:"payment_link"`
		LinkCode    string `json:"link_code"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if request.TenantType == "" || request.RentalType == "" || request.PaymentLink == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Create payment link
	link, err := h.midtransUsecase.CreatePaymentLink(
		r.Context(),
		request.TenantType,
		request.RentalType,
		request.PaymentLink,
		request.LinkCode,
	)

	if err != nil {
		http.Error(w, "Failed to create payment link: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment link created successfully",
		"data":    link,
	})
}

// UpdatePaymentLink updates an existing payment link
func (h *MidtransHandler) UpdatePaymentLink(w http.ResponseWriter, r *http.Request) {
	// Get link ID from URL
	vars := mux.Vars(r)
	linkIDStr := vars["link_id"]
	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		http.Error(w, "Invalid link ID", http.StatusBadRequest)
		return
	}

	var request struct {
		TenantType  string `json:"tenant_type"`
		RentalType  string `json:"rental_type"`
		PaymentLink string `json:"payment_link"`
		LinkCode    string `json:"link_code"`
	}

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if request.TenantType == "" || request.RentalType == "" || request.PaymentLink == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Update payment link
	link, err := h.midtransUsecase.UpdatePaymentLink(
		r.Context(),
		linkID,
		request.TenantType,
		request.RentalType,
		request.PaymentLink,
		request.LinkCode,
	)

	if err != nil {
		http.Error(w, "Failed to update payment link: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Payment link updated successfully",
		"data":    link,
	})
}

// RegisterRoutes registers the handler routes
func (h *MidtransHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/v1/midtrans/initiate", h.InitiatePayment).Methods("POST")
	router.HandleFunc("/v1/midtrans/callback", h.HandleCallback).Methods("POST")
	router.HandleFunc("/v1/midtrans/status/{order_id}", h.CheckPaymentStatus).Methods("GET")
	router.HandleFunc("/v1/midtrans/snap-token", h.GenerateSnapToken).Methods("POST")
	router.HandleFunc("/v1/midtrans/payment-links", h.GetPaymentLinks).Methods("GET")
	router.HandleFunc("/v1/midtrans/payment-links", h.CreatePaymentLink).Methods("POST")
	router.HandleFunc("/v1/midtrans/payment-links/{link_id}", h.UpdatePaymentLink).Methods("PUT")
}
