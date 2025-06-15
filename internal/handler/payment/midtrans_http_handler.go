package payment

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
)

// MidtransHTTPHandler handles HTTP requests for Midtrans operations
type MidtransHTTPHandler struct {
	paymentUseCase PaymentUseCase
	midtransClient midtrans.Client
}

// NewMidtransHTTPHandler creates a new Midtrans HTTP handler
func NewMidtransHTTPHandler(useCase PaymentUseCase, midtransClient midtrans.Client) *MidtransHTTPHandler {
	return &MidtransHTTPHandler{
		paymentUseCase: useCase,
		midtransClient: midtransClient,
	}
}

// SnapTokenRequest represents the request for generating a snap token
type SnapTokenRequest struct {
	BookingID       int `json:"bookingId,omitempty"`
	InvoiceID       int `json:"invoiceId,omitempty"`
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

// SnapTokenResponse represents the response for snap token generation
type SnapTokenResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirectUrl"`
	Status      struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	} `json:"status"`
}

// HandleSnapTokenGeneration handles HTTP requests for generating Midtrans snap tokens
func (h *MidtransHTTPHandler) HandleSnapTokenGeneration(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req SnapTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.BookingID <= 0 && req.InvoiceID <= 0 {
		http.Error(w, "Either bookingId or invoiceId must be provided", http.StatusBadRequest)
		return
	}

	if req.CustomerDetails.Email == "" || req.CustomerDetails.FirstName == "" {
		http.Error(w, "Customer details (email and firstName) are required", http.StatusBadRequest)
		return
	}

	// Convert customer details to midtrans format
	customerDetails := midtrans.CustomerDetails{
		FirstName:  req.CustomerDetails.FirstName,
		LastName:   req.CustomerDetails.LastName,
		Email:      req.CustomerDetails.Email,
		Phone:      req.CustomerDetails.Phone,
		Address:    req.CustomerDetails.Address,
		City:       req.CustomerDetails.City,
		PostalCode: req.CustomerDetails.PostalCode,
		Country:    req.CustomerDetails.Country,
	}

	// Generate order ID
	var orderID string
	var amount float64
	var description string
	var items []midtrans.Item

	if req.InvoiceID > 0 {
		// Get invoice details
		invoice, err := h.paymentUseCase.GetInvoice(r.Context(), req.InvoiceID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to get invoice: %v", err), http.StatusInternalServerError)
			return
		}
		orderID = fmt.Sprintf("INV-%d-%d", req.InvoiceID, invoice.CreatedAt.Unix())
		amount = invoice.TotalAmount
		description = fmt.Sprintf("Payment for invoice %s", invoice.InvoiceNumber)

		// Create items from invoice
		if len(invoice.Items) > 0 {
			for _, item := range invoice.Items {
				items = append(items, midtrans.Item{
					ID:       fmt.Sprintf("ITEM-%d", item.ID),
					Name:     item.Description,
					Price:    item.UnitPrice,
					Quantity: uint(item.Quantity),
				})
			}
		} else {
			items = append(items, midtrans.Item{
				ID:       fmt.Sprintf("INV-%d", req.InvoiceID),
				Name:     description,
				Price:    amount,
				Quantity: 1,
			})
		}
	} else if req.BookingID > 0 {
		// For booking, we'll need to get booking details
		// This is a simplified version - in a real implementation, you'd fetch booking details
		orderID = fmt.Sprintf("BOOK-%d-%d", req.BookingID, r.Context().Value("timestamp"))

		// Try to get booking amount from payment usecase or database
		// This is a placeholder - you should implement GetBooking method in your usecase
		amount = 50000 // This should be replaced with actual booking amount
		description = fmt.Sprintf("Payment for booking %d", req.BookingID)

		items = append(items, midtrans.Item{
			ID:       fmt.Sprintf("BOOK-%d", req.BookingID),
			Name:     description,
			Price:    amount,
			Quantity: 1,
		})
	}

	// Generate snap token using Midtrans client
	token, redirectURL, err := h.midtransClient.GenerateSnapToken(
		orderID,
		amount,
		description,
		customerDetails,
		items,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate snap token: %v", err), http.StatusInternalServerError)
		return
	}

	// Create response
	response := SnapTokenResponse{
		Token:       token,
		RedirectURL: redirectURL,
		Status: struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		}{
			Status:  "success",
			Message: "Snap token generated successfully",
		},
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode response: %v", err), http.StatusInternalServerError)
		return
	}
}

// HandlePaymentStatus handles HTTP requests for checking payment status
func (h *MidtransHTTPHandler) HandlePaymentStatus(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get transaction ID from URL path or query parameter
	transactionID := r.URL.Query().Get("transaction_id")
	if transactionID == "" {
		// Try to get from path
		pathParts := r.URL.Path
		if len(pathParts) > 0 {
			// Extract transaction ID from path like /v1/midtrans/status/TXN123
			// This is a simple implementation
			transactionID = r.URL.Query().Get("id")
		}
	}

	if transactionID == "" {
		http.Error(w, "Transaction ID is required", http.StatusBadRequest)
		return
	}

	// Get transaction status from Midtrans
	transaction, err := h.midtransClient.GetTransactionStatus(transactionID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get transaction status: %v", err), http.StatusInternalServerError)
		return
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Send response
	response := map[string]interface{}{
		"transaction": transaction,
		"status": map[string]string{
			"status":  "success",
			"message": "Transaction status retrieved successfully",
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode response: %v", err), http.StatusInternalServerError)
		return
	}
}
