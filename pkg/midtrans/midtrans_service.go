package midtrans

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// Error types for specific error handling
var (
	ErrInvalidRequest      = errors.New("invalid request parameters")
	ErrMidtransAPI         = errors.New("midtrans API error")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrDatabaseError       = errors.New("database error")
)

// MidtransService handles interaction with Midtrans API
type MidtransService struct {
	config *config.MidtransConfig
	db     *sql.DB // For transaction support
	logger *slog.Logger
}

// NewMidtransService creates a new Midtrans service
func NewMidtransService(config *config.MidtransConfig, db *sql.DB) *MidtransService {
	logger := slog.Default().With(
		"service", "midtrans",
		"environment", config.Environment,
		"merchant_id", config.MerchantID,
	)

	return &MidtransService{
		config: config,
		db:     db,
		logger: logger,
	}
}

// DatabaseContext wraps a database transaction in the context
type DatabaseContext struct {
	ctx context.Context
	tx  *sql.Tx
}

// WithTransaction creates a new transaction and returns a context with the transaction
func (s *MidtransService) WithTransaction(ctx context.Context) (*DatabaseContext, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}
	return &DatabaseContext{ctx: ctx, tx: tx}, nil
}

// Commit commits the transaction
func (d *DatabaseContext) Commit() error {
	if err := d.tx.Commit(); err != nil {
		return fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}
	return nil
}

// Rollback rolls back the transaction
func (d *DatabaseContext) Rollback() error {
	if err := d.tx.Rollback(); err != nil {
		return fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}
	return nil
}

// PaymentRequest represents a request to create a transaction in Midtrans
type PaymentRequest struct {
	TransactionDetails struct {
		OrderID     string  `json:"order_id"`
		GrossAmount float64 `json:"gross_amount"`
	} `json:"transaction_details"`
	CustomerDetails struct {
		FirstName string `json:"first_name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		Address   string `json:"address,omitempty"`
	} `json:"customer_details"`
	ItemDetails []struct {
		ID       string  `json:"id"`
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
		Name     string  `json:"name"`
	} `json:"item_details"`
	EnabledPayments []string `json:"enabled_payments"`
	CreditCard      *struct {
		Secure bool `json:"secure"`
	} `json:"credit_card,omitempty"`
}

// PaymentResponse represents a response from Midtrans API
type PaymentResponse struct {
	Token         string `json:"token"`
	RedirectURL   string `json:"redirect_url"`
	StatusCode    string `json:"status_code"`
	StatusMessage string `json:"status_message"`
}

// TransactionStatus represents transaction status from Midtrans
type TransactionStatus struct {
	StatusCode        string `json:"status_code"`
	TransactionID     string `json:"transaction_id"`
	OrderID           string `json:"order_id"`
	GrossAmount       string `json:"gross_amount"`
	PaymentType       string `json:"payment_type"`
	TransactionTime   string `json:"transaction_time"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	StatusMessage     string `json:"status_message"`
	MerchantID        string `json:"merchant_id"`
	Signature         string `json:"signature"`
}

// CreateTransaction creates a new transaction in Midtrans using Snap API
func (s *MidtransService) CreateTransaction(ctx context.Context, payment *entity.Payment, tenant *entity.Tenant, booking *entity.Booking) (*PaymentResponse, error) {
	// Input validation
	if payment == nil || tenant == nil || booking == nil {
		s.logger.Error("invalid input parameters",
			"error", "nil parameters",
			"payment", payment != nil,
			"tenant", tenant != nil,
			"booking", booking != nil)
		return nil, ErrInvalidRequest
	}

	// Create database transaction context
	dbCtx, err := s.WithTransaction(ctx)
	if err != nil {
		s.logger.Error("failed to create transaction", "error", err)
		return nil, err
	}
	defer dbCtx.Rollback() // Rollback if not committed

	// Prepare the request
	url := fmt.Sprintf("%s/snap/v1/transactions", s.config.BaseURL)

	// Create the order ID with a unique identifier and timestamp
	orderID := fmt.Sprintf("RWA-%d-%s", payment.PaymentID, time.Now().Format("20060102150405"))
	s.logger.Info("creating new transaction",
		"order_id", orderID,
		"amount", payment.Amount,
		"tenant_id", tenant.ID)

	// Create the request body
	var req PaymentRequest
	req.TransactionDetails.OrderID = orderID
	req.TransactionDetails.GrossAmount = payment.Amount

	// Set customer details
	req.CustomerDetails.FirstName = tenant.Name
	req.CustomerDetails.Email = tenant.Email
	req.CustomerDetails.Phone = tenant.Phone
	req.CustomerDetails.Address = tenant.Address

	// Set item details
	var roomName string
	if booking.Room != nil {
		roomName = booking.Room.Name
	} else {
		roomName = fmt.Sprintf("Room %d", booking.RoomID)
	}

	item := struct {
		ID       string  `json:"id"`
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
		Name     string  `json:"name"`
	}{
		ID:       fmt.Sprintf("BOOKING-%d", booking.BookingID),
		Price:    payment.Amount,
		Quantity: 1,
		Name:     fmt.Sprintf("Rusunawa Room Booking - %s", roomName),
	}
	req.ItemDetails = append(req.ItemDetails, item)

	// Enable specific payment methods
	req.EnabledPayments = s.config.EnabledPayments

	// Enable secure credit card transaction
	req.CreditCard = &struct {
		Secure bool `json:"secure"`
	}{
		Secure: true,
	}

	// Convert request to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		s.logger.Error("error marshaling request",
			"error", err,
			"request", fmt.Sprintf("%+v", req))
		return nil, fmt.Errorf("%w: failed to marshal request: %v", ErrInvalidRequest, err)
	}

	// Create and configure the HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		s.logger.Error("error creating HTTP request", "error", err)
		return nil, fmt.Errorf("%w: %v", ErrMidtransAPI, err)
	}

	// Set headers for Snap API
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.SetBasicAuth(s.config.ServerKey, "")

	// Send the request with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		s.logger.Error("error sending request to Midtrans",
			"error", err,
			"url", url)
		return nil, fmt.Errorf("%w: %v", ErrMidtransAPI, err)
	}
	defer resp.Body.Close()

	// Read and parse the response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("error reading response body", "error", err)
		return nil, fmt.Errorf("%w: failed to read response: %v", ErrMidtransAPI, err)
	}

	// Check response status code
	if resp.StatusCode != http.StatusOK {
		s.logger.Error("error response from Midtrans",
			"status_code", resp.StatusCode,
			"response", string(body))
		return nil, fmt.Errorf("%w: %s (HTTP %d)", ErrMidtransAPI, string(body), resp.StatusCode)
	}

	// Parse the response
	var paymentResp PaymentResponse
	if err := json.Unmarshal(body, &paymentResp); err != nil {
		s.logger.Error("error parsing response",
			"error", err,
			"response", string(body))
		return nil, fmt.Errorf("%w: failed to parse response: %v", ErrMidtransAPI, err)
	}

	// Update payment record with transaction details
	payment.TransactionID = paymentResp.Token
	payment.PaymentURL = paymentResp.RedirectURL
	payment.Status = entity.PaymentStatusPending
	payment.UpdatedAt = time.Now()

	// Save changes in database
	if err := s.updatePayment(dbCtx, payment); err != nil {
		s.logger.Error("error updating payment record",
			"error", err,
			"payment_id", payment.PaymentID)
		return nil, err
	}

	// Commit transaction
	if err := dbCtx.Commit(); err != nil {
		s.logger.Error("error committing transaction", "error", err)
		return nil, err
	}

	s.logger.Info("transaction created successfully",
		"order_id", orderID,
		"transaction_id", paymentResp.Token,
		"redirect_url", paymentResp.RedirectURL)

	return &paymentResp, nil
}

// updatePayment updates the payment record in the database
func (s *MidtransService) updatePayment(dbCtx *DatabaseContext, payment *entity.Payment) error {
	query := `
		UPDATE payments 
		SET transaction_id = $1, payment_url = $2, updated_at = $3
		WHERE payment_id = $4
	`
	result, err := dbCtx.tx.ExecContext(dbCtx.ctx, query,
		payment.TransactionID,
		payment.PaymentURL,
		payment.UpdatedAt,
		payment.PaymentID,
	)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}

	if rows == 0 {
		return fmt.Errorf("%w: payment ID %d", ErrTransactionNotFound, payment.PaymentID)
	}

	return nil
}

// CheckTransactionStatus checks the status of a transaction in Midtrans
func (s *MidtransService) CheckTransactionStatus(orderID string) (*TransactionStatus, error) {
	if orderID == "" {
		s.logger.Error("invalid order ID", "error", "empty order ID")
		return nil, ErrInvalidRequest
	}

	// Prepare the request
	url := fmt.Sprintf("%s/v2/%s/status/%s", s.config.BaseURL, s.config.MerchantID, orderID)
	s.logger.Debug("checking transaction status",
		"order_id", orderID,
		"url", url)

	// Create the HTTP request with timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		s.logger.Error("error creating request", "error", err)
		return nil, fmt.Errorf("%w: %v", ErrMidtransAPI, err)
	}

	// Set headers
	httpReq.Header.Set("Accept", "application/json")
	httpReq.SetBasicAuth(s.config.ServerKey, "")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		s.logger.Error("error sending request",
			"error", err,
			"url", url)
		return nil, fmt.Errorf("%w: %v", ErrMidtransAPI, err)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("error reading response", "error", err)
		return nil, fmt.Errorf("%w: failed to read response: %v", ErrMidtransAPI, err)
	}

	// Check response status code
	if resp.StatusCode == http.StatusNotFound {
		s.logger.Warn("transaction not found",
			"order_id", orderID,
			"response", string(body))
		return nil, ErrTransactionNotFound
	}

	if resp.StatusCode != http.StatusOK {
		s.logger.Error("error response from Midtrans",
			"status_code", resp.StatusCode,
			"response", string(body))
		return nil, fmt.Errorf("%w: %s (HTTP %d)", ErrMidtransAPI, string(body), resp.StatusCode)
	}

	// Parse the response
	var status TransactionStatus
	err = json.Unmarshal(body, &status)
	if err != nil {
		s.logger.Error("error parsing response",
			"error", err,
			"response", string(body))
		return nil, fmt.Errorf("%w: failed to parse response: %v", ErrMidtransAPI, err)
	}

	s.logger.Info("transaction status checked successfully",
		"order_id", orderID,
		"status", status.TransactionStatus)

	return &status, nil
}

// ValidateCallback validates a callback notification from Midtrans
func (s *MidtransService) ValidateCallback(ctx context.Context, data []byte) (*TransactionStatus, error) {
	s.logger.Debug("validating Midtrans callback", "data_length", len(data))

	// Parse the notification
	var status TransactionStatus
	err := json.Unmarshal(data, &status)
	if err != nil {
		s.logger.Error("error parsing callback data",
			"error", err,
			"data", string(data))
		return nil, fmt.Errorf("%w: failed to parse callback: %v", ErrInvalidRequest, err)
	}

	// Validate required fields
	if status.OrderID == "" || status.TransactionID == "" {
		s.logger.Error("missing required fields in callback",
			"order_id", status.OrderID,
			"transaction_id", status.TransactionID)
		return nil, fmt.Errorf("%w: missing required fields", ErrInvalidRequest)
	}

	// Validate the order ID format (PAY-{id}-{timestamp}-{type})
	if !strings.HasPrefix(status.OrderID, "PAY-") {
		s.logger.Error("invalid order ID format",
			"order_id", status.OrderID)
		return nil, fmt.Errorf("%w: invalid order ID format", ErrInvalidRequest)
	}

	// Verify merchant ID
	if status.MerchantID != s.config.MerchantID {
		s.logger.Error("merchant ID mismatch",
			"received", status.MerchantID,
			"expected", s.config.MerchantID)
		return nil, fmt.Errorf("%w: merchant ID mismatch", ErrInvalidRequest)
	}

	// Verify transaction exists in our database
	dbCtx, err := s.WithTransaction(ctx)
	if err != nil {
		s.logger.Error("failed to create transaction context", "error", err)
		return nil, err
	}
	defer dbCtx.Rollback()

	exists, err := s.verifyTransaction(dbCtx, status.OrderID)
	if err != nil {
		s.logger.Error("error verifying transaction",
			"error", err,
			"order_id", status.OrderID)
		return nil, err
	}

	if !exists {
		s.logger.Error("transaction not found in database",
			"order_id", status.OrderID)
		return nil, ErrTransactionNotFound
	}

	// Validate signature if provided
	if status.Signature != "" {
		if err := s.validateSignature(&status); err != nil {
			s.logger.Error("signature validation failed",
				"error", err,
				"order_id", status.OrderID)
			return nil, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
		}
	}

	s.logger.Info("callback validation successful",
		"order_id", status.OrderID,
		"status", status.TransactionStatus)

	return &status, nil
}

// verifyTransaction checks if a transaction exists in our database
func (s *MidtransService) verifyTransaction(dbCtx *DatabaseContext, orderID string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS(
			SELECT 1 FROM payments 
			WHERE transaction_id LIKE $1 || '%'
		)
	`
	err := dbCtx.tx.QueryRowContext(dbCtx.ctx, query, orderID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrDatabaseError, err)
	}
	return exists, nil
}

// validateSignature validates the Midtrans notification signature
func (s *MidtransService) validateSignature(status *TransactionStatus) error {
	// In a real implementation, this would validate the signature according to Midtrans documentation
	// For example:
	// 1. Concatenate order_id + status_code + gross_amount + ServerKey
	// 2. Generate SHA512 hash
	// 3. Compare with received signature

	// This is a placeholder for actual signature validation
	s.logger.Debug("signature validation placeholder",
		"order_id", status.OrderID,
		"signature", status.Signature)

	return nil
}

// MapTransactionStatusToPaymentStatus maps Midtrans transaction status to internal payment status
func (s *MidtransService) MapTransactionStatusToPaymentStatus(status string) entity.PaymentStatus {
	s.logger.Debug("mapping transaction status", "midtrans_status", status)

	var paymentStatus entity.PaymentStatus
	switch status {
	case "capture", "settlement":
		paymentStatus = entity.PaymentStatusVerified
	case "pending":
		paymentStatus = entity.PaymentStatusPending
	case "deny", "cancel", "failure":
		paymentStatus = entity.PaymentStatusFailed
	case "expire":
		paymentStatus = entity.PaymentStatusExpired
	case "refund", "partial_refund":
		paymentStatus = entity.PaymentStatusRefunded
	default:
		s.logger.Warn("unknown transaction status, defaulting to pending",
			"status", status)
		paymentStatus = entity.PaymentStatusPending
	}

	s.logger.Info("mapped transaction status",
		"midtrans_status", status,
		"payment_status", paymentStatus)

	return paymentStatus
}
