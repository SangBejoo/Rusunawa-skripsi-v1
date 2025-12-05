package payment

import (
	"context"
	"crypto/rand"
	"crypto/sha512"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	booking_repo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	payment_repo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// MidtransResponse represents response from Midtrans API
type MidtransResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// PaymentRequest represents payment creation request
type PaymentRequest struct {
	BookingID       int     `json:"booking_id"`
	TenantID        int     `json:"tenant_id"`
	InvoiceID       int     `json:"invoice_id"`
	Amount          float64 `json:"amount"`
	PaymentChannel  string  `json:"payment_channel"`
	Notes           string  `json:"notes"`
	CustomerDetails struct {
		FirstName  string `json:"first_name"`
		LastName   string `json:"last_name"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
		Address    string `json:"address"`
		City       string `json:"city"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
	} `json:"customer_details"`
}

// EnhancedPaymentService provides robust payment processing with transaction support
type EnhancedPaymentService struct {
	db            *sql.DB
	paymentRepo   payment_repo.PaymentRepository
	invoiceRepo   payment_repo.InvoiceRepository
	midtransRepo  payment_repo.MidtransRepository
	bookingRepo   booking_repo.BookingRepository
	midtransConfig *config.MidtransConfig
}

// NewEnhancedPaymentService creates a new enhanced payment service
func NewEnhancedPaymentService(
	db *sql.DB,
	paymentRepo payment_repo.PaymentRepository,
	invoiceRepo payment_repo.InvoiceRepository,
	midtransRepo payment_repo.MidtransRepository,
	bookingRepo booking_repo.BookingRepository,
	midtransConfig *config.MidtransConfig,
) *EnhancedPaymentService {
	return &EnhancedPaymentService{
		db:            db,
		paymentRepo:   paymentRepo,
		invoiceRepo:   invoiceRepo,
		midtransRepo:  midtransRepo,
		bookingRepo:   bookingRepo,
		midtransConfig: midtransConfig,
	}
}

// Error codes for structured error handling
const (
	ErrCodeValidation       = "VALIDATION_ERROR"
	ErrCodeDatabase         = "DATABASE_ERROR"
	ErrCodeMidtransAPI      = "MIDTRANS_API_ERROR"
	ErrCodeBookingNotFound  = "BOOKING_NOT_FOUND"
	ErrCodeInvoiceNotFound  = "INVOICE_NOT_FOUND"
	ErrCodeInvalidStatus    = "INVALID_STATUS"
	ErrCodeCallbackError    = "CALLBACK_ERROR"
	ErrCodeDuplicatePayment = "DUPLICATE_PAYMENT"
)

// PaymentError represents structured payment error
type PaymentError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e PaymentError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// CreateMidtransPayment creates a payment using Midtrans with full transaction support
func (s *EnhancedPaymentService) CreateMidtransPayment(ctx context.Context, req PaymentRequest) (*entity.Payment, error) {
	// Start database transaction
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to start transaction",
			Details: err.Error(),
		}
	}
	defer tx.Rollback()

	// 1. Validate request
	if err := s.validatePaymentRequest(ctx, req); err != nil {
		return nil, err
	}

	// 2. Check for duplicate payment
	existingPayment, err := s.checkDuplicatePayment(ctx, req)
	if err != nil {
		return nil, err
	}
	if existingPayment != nil {
		// Return existing payment instead of creating duplicate
		if commitErr := tx.Commit(); commitErr != nil {
			log.Printf("Failed to commit transaction for duplicate check: %v", commitErr)
		}
		return existingPayment, nil
	}

	// 3. Generate unique transaction ID
	transactionID := s.generateTransactionID(req.BookingID, req.InvoiceID)

	// 4. Create payment record with proper defaults
	payment := &entity.Payment{
		BookingID:      req.BookingID,
		TenantID:       req.TenantID,
		InvoiceID:      req.InvoiceID,
		Amount:         req.Amount,
		Status:         entity.PaymentPending,
		PaymentMethod:  entity.PaymentMethodMidtrans,
		PaymentChannel: s.getPaymentChannel(req.PaymentChannel),
		TransactionID:  transactionID,
		Notes:          s.getPaymentNotes(req),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 5. Save payment to database first
	if err := s.createPaymentWithTx(ctx, tx, payment); err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to create payment record",
			Details: err.Error(),
		}
	}

	// 6. Create Midtrans transaction
	midtransResp, err := s.createMidtransTransaction(ctx, payment, req)
	if err != nil {
		// Log error and update payment status to failed
		log.Printf("Midtrans creation failed for payment %d: %v", payment.ID, err)

		payment.Status = entity.PaymentFailed
		payment.Notes = fmt.Sprintf("Midtrans creation failed: %s", err.Error())
		payment.UpdatedAt = time.Now()

		if updateErr := s.updatePaymentWithTx(ctx, tx, payment); updateErr != nil {
			return nil, PaymentError{
				Code:    ErrCodeDatabase,
				Message: "Failed to update payment after Midtrans error",
				Details: updateErr.Error(),
			}
		}

		// Commit the transaction for audit trail
		if commitErr := tx.Commit(); commitErr != nil {
			return nil, PaymentError{
				Code:    ErrCodeDatabase,
				Message: "Failed to commit transaction",
				Details: commitErr.Error(),
			}
		}

		return payment, PaymentError{
			Code:    ErrCodeMidtransAPI,
			Message: "Midtrans transaction creation failed",
			Details: err.Error(),
		}
	}

	// 7. Update payment with Midtrans response
	payment.PaymentURL = midtransResp.RedirectURL
	if midtransResp.Token != "" {
		payment.MidtransToken = midtransResp.Token
	}
	if midtransResp.RedirectURL != "" {
		payment.RedirectURL = midtransResp.RedirectURL
	}
	payment.UpdatedAt = time.Now()

	if err := s.updatePaymentWithTx(ctx, tx, payment); err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to update payment with Midtrans data",
			Details: err.Error(),
		}
	}

	// 8. Save Midtrans transaction log
	if err := s.saveMidtransTransactionLog(ctx, tx, payment, midtransResp); err != nil {
		log.Printf("Failed to save Midtrans transaction log: %v", err)
		// Don't fail the entire process for logging issues
	}

	// 9. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to commit transaction",
			Details: err.Error(),
		}
	}

	log.Printf("Successfully created Midtrans payment %d for booking %d", payment.ID, req.BookingID)
	return payment, nil
}

// HandleMidtransCallback processes Midtrans callback with enhanced error handling and deduplication
func (s *EnhancedPaymentService) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	// Start database transaction
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return nil, nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to start transaction",
			Details: err.Error(),
		}
	}
	defer tx.Rollback()

	// 1. Validate callback
	if err := s.validateCallback(callback); err != nil {
		return nil, nil, err
	}

	// 2. Check for duplicate callback (idempotency)
	if isDuplicate, err := s.checkDuplicateCallback(ctx, tx, callback); err != nil {
		return nil, nil, err
	} else if isDuplicate {
		log.Printf("Duplicate callback detected for transaction %s", callback.TransactionID)
		// Return existing payment without processing again
		payment, _ := s.getPaymentByTransactionID(ctx, callback.OrderID)
		if commitErr := tx.Commit(); commitErr != nil {
			log.Printf("Failed to commit transaction for duplicate callback: %v", commitErr)
		}
		return payment, nil, nil
	}

	// 3. Log callback for audit trail
	if err := s.logCallback(ctx, tx, callback); err != nil {
		log.Printf("Failed to log callback: %v", err)
		// Continue processing even if logging fails
	}

	// 4. Find or create payment
	payment, err := s.findOrCreatePaymentFromCallback(ctx, tx, callback)
	if err != nil {
		return nil, nil, err
	}

	// 5. Update payment status
	oldStatus := payment.Status
	if err := s.updatePaymentFromCallback(ctx, tx, payment, callback); err != nil {
		return nil, nil, err
	}

	// 6. Update invoice if payment is verified
	var invoice *entity.Invoice
	if payment.Status == entity.PaymentVerified && oldStatus != entity.PaymentVerified && payment.InvoiceID > 0 {
		invoice, err = s.updateInvoiceFromPayment(ctx, tx, payment)
		if err != nil {
			log.Printf("Failed to update invoice %d: %v", payment.InvoiceID, err)
			// Don't fail the entire process for invoice update issues
		}
	}

	// 7. Mark callback as processed
	if err := s.markCallbackProcessed(ctx, tx, callback); err != nil {
		log.Printf("Failed to mark callback as processed: %v", err)
	}

	// 8. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to commit transaction",
			Details: err.Error(),
		}
	}

	log.Printf("Successfully processed callback for payment %d, status: %s", payment.ID, payment.Status)

	// 9. Send notification asynchronously
	go s.sendPaymentNotification(payment, invoice)

	return payment, invoice, nil
}

// validatePaymentRequest validates the payment request
func (s *EnhancedPaymentService) validatePaymentRequest(ctx context.Context, req PaymentRequest) error {
	if req.Amount <= 0 {
		return PaymentError{
			Code:    ErrCodeValidation,
			Message: "Invalid amount",
			Details: "Amount must be greater than 0",
		}
	}

	if req.BookingID <= 0 {
		return PaymentError{
			Code:    ErrCodeValidation,
			Message: "Invalid booking ID",
			Details: "Booking ID must be provided",
		}
	}

	// Check if booking exists and is valid for payment
	booking, err := s.bookingRepo.GetByID(ctx, req.BookingID)
	if err != nil {
		return PaymentError{
			Code:    ErrCodeBookingNotFound,
			Message: "Booking not found",
			Details: fmt.Sprintf("Booking %d does not exist", req.BookingID),
		}
	}

	if booking.Status != "confirmed" && booking.Status != "approved" {
		return PaymentError{
			Code:    ErrCodeInvalidStatus,
			Message: "Invalid booking status",
			Details: fmt.Sprintf("Booking must be confirmed/approved before payment, current status: %s", booking.Status),
		}
	}

	// Validate tenant
	if req.TenantID <= 0 {
		return PaymentError{
			Code:    ErrCodeValidation,
			Message: "Invalid tenant ID",
			Details: "Tenant ID must be provided",
		}
	}

	return nil
}

// checkDuplicatePayment checks for existing payment for the same booking
func (s *EnhancedPaymentService) checkDuplicatePayment(ctx context.Context, req PaymentRequest) (*entity.Payment, error) {
	payments, err := s.paymentRepo.GetByBookingID(ctx, req.BookingID)
	if err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to check for duplicate payments",
			Details: err.Error(),
		}
	}

	for _, payment := range payments {
		if payment.Status == entity.PaymentPending || payment.Status == entity.PaymentVerified {
			return &payment, nil
		}
	}

	return nil, nil
}

// generateTransactionID generates a unique transaction ID
func (s *EnhancedPaymentService) generateTransactionID(bookingID, invoiceID int) string {
	timestamp := time.Now().Unix()
	// Add random component to prevent collisions when multiple requests occur in same second
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	randomComponent := fmt.Sprintf("%x", randomBytes)

	if invoiceID > 0 {
		return fmt.Sprintf("ORDER-%d-%d-%d-%s", invoiceID, bookingID, timestamp, randomComponent)
	}
	return fmt.Sprintf("ORDER-0-%d-%d-%s", bookingID, timestamp, randomComponent)
}

// getPaymentChannel returns appropriate payment channel
func (s *EnhancedPaymentService) getPaymentChannel(channel string) string {
	if channel != "" {
		return channel
	}
	return "midtrans_gateway"
}

// getPaymentNotes generates appropriate payment notes
func (s *EnhancedPaymentService) getPaymentNotes(req PaymentRequest) string {
	if req.Notes != "" {
		return req.Notes
	}
	return fmt.Sprintf("Midtrans payment for booking %d", req.BookingID)
}

// createPaymentWithTx creates payment record within transaction
func (s *EnhancedPaymentService) createPaymentWithTx(ctx context.Context, tx *sql.Tx, payment *entity.Payment) error {
	query := `
		INSERT INTO payments (
			booking_id, tenant_id, invoice_id, amount, status, 
			payment_method, payment_channel, transaction_id, 
			notes, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING payment_id
	`

	// Handle nullable transaction_id for manual payments
	var transactionID interface{}
	if payment.TransactionID != "" {
		transactionID = payment.TransactionID
	}

	err := tx.QueryRowContext(
		ctx, query,
		payment.BookingID, payment.TenantID, payment.InvoiceID, payment.Amount, payment.Status,
		payment.PaymentMethod, payment.PaymentChannel, transactionID,
		payment.Notes, payment.CreatedAt, payment.UpdatedAt,
	).Scan(&payment.ID)

	return err
}

// updatePaymentWithTx updates payment record within transaction
func (s *EnhancedPaymentService) updatePaymentWithTx(ctx context.Context, tx *sql.Tx, payment *entity.Payment) error {
	query := `
		UPDATE payments SET 
			status = $1, payment_url = $2, notes = $3, updated_at = $4,
			midtrans_token = $5, midtrans_redirect_url = $6,
			payment_date = $7, verified_at = $8, verified_by = $9
		WHERE payment_id = $10
	`

	_, err := tx.ExecContext(
		ctx, query,
		payment.Status, payment.PaymentURL, payment.Notes, payment.UpdatedAt,
		payment.MidtransToken, payment.RedirectURL,
		payment.PaymentDate, payment.VerifiedAt, payment.VerifiedBy,
		payment.ID,
	)

	return err
}

// validateCallback validates Midtrans callback
func (s *EnhancedPaymentService) validateCallback(callback entity.MidtransCallback) error {
	if callback.OrderID == "" {
		return PaymentError{
			Code:    ErrCodeCallbackError,
			Message: "Invalid callback",
			Details: "Order ID is required",
		}
	}

	if callback.TransactionID == "" {
		return PaymentError{
			Code:    ErrCodeCallbackError,
			Message: "Invalid callback",
			Details: "Transaction ID is required",
		}
	}

	if callback.TransactionStatus == "" {
		return PaymentError{
			Code:    ErrCodeCallbackError,
			Message: "Invalid callback",
			Details: "Transaction status is required",
		}
	}

	// Validate signature
	if err := s.validateSignature(callback); err != nil {
		return err
	}

	return nil
}

// validateSignature validates the Midtrans signature
func (s *EnhancedPaymentService) validateSignature(callback entity.MidtransCallback) error {
	// Midtrans signature format: SHA512(order_id + status_code + gross_amount + server_key)
	// gross_amount should be formatted as integer (no decimal)
	grossAmountStr := fmt.Sprintf("%.0f", callback.GrossAmount)
	data := callback.OrderID + callback.StatusCode + grossAmountStr + s.midtransConfig.ServerKey

	hash := sha512.Sum512([]byte(data))
	expectedSignature := hex.EncodeToString(hash[:])

	if expectedSignature != callback.SignatureKey {
		return PaymentError{
			Code:    ErrCodeCallbackError,
			Message: "Invalid signature",
			Details: fmt.Sprintf("Expected: %s, Got: %s", expectedSignature, callback.SignatureKey),
		}
	}

	return nil
}

// checkDuplicateCallback checks for duplicate callback processing
func (s *EnhancedPaymentService) checkDuplicateCallback(ctx context.Context, tx *sql.Tx, callback entity.MidtransCallback) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM midtrans_callback_dedupe 
			WHERE transaction_id = $1 AND order_id = $2
		)
	`

	var exists bool
	err := tx.QueryRowContext(ctx, query, callback.TransactionID, callback.OrderID).Scan(&exists)
	return exists, err
}

// markCallbackProcessed marks callback as processed for deduplication
func (s *EnhancedPaymentService) markCallbackProcessed(ctx context.Context, tx *sql.Tx, callback entity.MidtransCallback) error {
	query := `
		INSERT INTO midtrans_callback_dedupe (transaction_id, order_id, callback_hash, processed_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (transaction_id) DO NOTHING
	`

	// Simple hash for callback
	callbackHash := fmt.Sprintf("%s-%s-%s", callback.OrderID, callback.TransactionStatus, callback.TransactionID)

	_, err := tx.ExecContext(ctx, query, callback.TransactionID, callback.OrderID, callbackHash)
	return err
}

// sendPaymentNotification sends notification asynchronously
func (s *EnhancedPaymentService) sendPaymentNotification(payment *entity.Payment, invoice *entity.Invoice) {
	// Implement notification logic here
	log.Printf("Sending notification for payment %d with status %s for invoice %d",
		payment.ID, payment.Status, invoice.ID)
}

// logCallback logs the callback for audit purposes
func (s *EnhancedPaymentService) logCallback(ctx context.Context, tx *sql.Tx, callback entity.MidtransCallback) error {
	query := `
		INSERT INTO payment_audit_log (
			payment_id, action, previous_status, new_status, 
			data, created_at, user_id
		) SELECT 
			p.payment_id, 'callback_received', p.status, $1,
			$2, NOW(), NULL
		FROM payments p 
		WHERE p.transaction_id = $3
	`

	auditData := map[string]interface{}{
		"transaction_id":     callback.TransactionID,
		"order_id":           callback.OrderID,
		"status_code":        callback.StatusCode,
		"transaction_status": callback.TransactionStatus,
		"payment_type":       callback.PaymentType,
		"gross_amount":       callback.GrossAmount,
	}

	auditDataJSON, _ := json.Marshal(auditData)

	_, err := tx.ExecContext(ctx, query, s.mapMidtransStatus(callback.TransactionStatus),
		string(auditDataJSON), callback.OrderID)
	return err
}

// getPaymentByTransactionID gets payment by transaction ID
func (s *EnhancedPaymentService) getPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	return s.paymentRepo.GetByTransactionID(ctx, transactionID)
}

// findOrCreatePaymentFromCallback finds existing payment or creates new one from callback
func (s *EnhancedPaymentService) findOrCreatePaymentFromCallback(ctx context.Context, tx *sql.Tx, callback entity.MidtransCallback) (*entity.Payment, error) {
	// First try to find existing payment
	payment, err := s.paymentRepo.GetByTransactionID(ctx, callback.OrderID)
	if err == nil {
		return payment, nil
	}

	// Payment doesn't exist, extract invoice ID from order ID
	// Format: ORDER-{invoiceID}-{bookingID}-{timestamp}
	var invoiceID, bookingID int
	n, parseErr := fmt.Sscanf(callback.OrderID, "ORDER-%d-%d-", &invoiceID, &bookingID)
	if parseErr != nil || n < 2 {
		return nil, PaymentError{
			Code:    ErrCodeCallbackError,
			Message: "Invalid order ID format",
			Details: fmt.Sprintf("Cannot parse order ID: %s", callback.OrderID),
		}
	}

	// Get invoice to validate
	invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, PaymentError{
			Code:    ErrCodeInvoiceNotFound,
			Message: "Invoice not found",
			Details: fmt.Sprintf("Invoice %d not found for callback", invoiceID),
		}
	}

	// Create new payment from callback
	payment = &entity.Payment{
		BookingID:      bookingID,
		TenantID:       invoice.TenantID,
		InvoiceID:      invoiceID,
		Amount:         callback.GrossAmount,
		Status:         s.mapMidtransStatus(callback.TransactionStatus),
		PaymentMethod:  entity.PaymentMethodMidtrans,
		PaymentChannel: callback.PaymentType,
		TransactionID:  callback.OrderID,
		Notes:          fmt.Sprintf("Created from Midtrans callback %s", callback.TransactionID),
		CreatedAt:      callback.TransactionTime,
		UpdatedAt:      time.Now(),
	}

	// Set payment date for successful payments
	if payment.Status == entity.PaymentVerified {
		payment.PaymentDate = &callback.TransactionTime
		payment.VerifiedAt = &callback.TransactionTime
		systemUserID := 1 // System auto-verification
		payment.VerifiedBy = systemUserID
	}

	// Create payment record
	if err := s.createPaymentWithTx(ctx, tx, payment); err != nil {
		return nil, PaymentError{
			Code:    ErrCodeDatabase,
			Message: "Failed to create payment from callback",
			Details: err.Error(),
		}
	}

	return payment, nil
}

// updatePaymentFromCallback updates payment based on callback data
func (s *EnhancedPaymentService) updatePaymentFromCallback(ctx context.Context, tx *sql.Tx, payment *entity.Payment, callback entity.MidtransCallback) error {
	oldStatus := payment.Status
	newStatus := s.mapMidtransStatus(callback.TransactionStatus)

	payment.Status = newStatus
	payment.PaymentChannel = callback.PaymentType
	payment.UpdatedAt = time.Now()

	// Set payment date and verification info for successful payments
	if newStatus == entity.PaymentVerified && oldStatus != entity.PaymentVerified {
		payment.PaymentDate = &callback.TransactionTime
		payment.VerifiedAt = &callback.TransactionTime
		// FIXED: Use consistent system verification tracking
		systemUserID := 1 // Use system user ID instead of 0
		payment.VerifiedBy = systemUserID
		payment.VerifiedByUserID = &systemUserID
		payment.VerifiedByRole = "midtrans"
		payment.VerificationNotes = "Auto-verified by Midtrans payment gateway"
	}

	// Reset verification info for failed/cancelled payments
	if newStatus == entity.PaymentFailed {
		payment.PaymentDate = nil
		payment.VerifiedAt = nil
		payment.VerifiedBy = 0 // Use 0 to represent no user verification
	}

	return s.updatePaymentWithTx(ctx, tx, payment)
}

// updateInvoiceFromPayment updates invoice status based on payment
func (s *EnhancedPaymentService) updateInvoiceFromPayment(ctx context.Context, _ *sql.Tx, payment *entity.Payment) (*entity.Invoice, error) {
	invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
	if err != nil {
		return nil, err
	}

	// Calculate total verified payments for this invoice
	totalVerified, err := s.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
	if err != nil {
		return nil, err
	}

	// Update invoice status based on payment amount
	now := time.Now()
	if totalVerified >= invoice.TotalAmount {
		invoice.Status = entity.InvoicePaid
		invoice.PaidDate = &now
	} else if totalVerified > 0 {
		invoice.Status = entity.InvoicePartiallyPaid
	}

	invoice.UpdatedAt = now // Update invoice in database
	err = s.invoiceRepo.Update(ctx, invoice)
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// createMidtransTransaction creates Midtrans transaction
func (s *EnhancedPaymentService) createMidtransTransaction(_ context.Context, payment *entity.Payment, _ PaymentRequest) (*MidtransResponse, error) {
	// This would integrate with actual Midtrans SDK
	// For now, return a mock response
	log.Printf("Creating Midtrans transaction for payment %d in context", payment.ID)
	return &MidtransResponse{
		Token:       fmt.Sprintf("token_%d_%d", payment.ID, time.Now().Unix()),
		RedirectURL: fmt.Sprintf("https://app.sandbox.midtrans.com/snap/v2/vtweb/token_%d", payment.ID),
	}, nil
}

// saveMidtransTransactionLog saves Midtrans transaction log
func (s *EnhancedPaymentService) saveMidtransTransactionLog(ctx context.Context, tx *sql.Tx, payment *entity.Payment, resp *MidtransResponse) error {
	query := `
		INSERT INTO midtrans_transactions (
			order_id, payment_id, token, redirect_url, 
			transaction_status, gross_amount, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := tx.ExecContext(
		ctx, query,
		payment.TransactionID, payment.ID, resp.Token, resp.RedirectURL,
		"pending", payment.Amount, time.Now(), time.Now(),
	)

	return err
}

// mapMidtransStatus maps Midtrans transaction status to internal payment status
func (s *EnhancedPaymentService) mapMidtransStatus(midtransStatus string) entity.PaymentStatus {
	switch midtransStatus {
	case "capture", "settlement":
		return entity.PaymentVerified
	case "pending":
		return entity.PaymentPending
	case "cancel", "expire":
		return entity.PaymentExpired
	case "deny", "failure":
		return entity.PaymentFailed
	default:
		return entity.PaymentPending
	}
}
