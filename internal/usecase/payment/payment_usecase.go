package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// PaymentUsecase handles payment business logic
type PaymentUsecase struct {
	paymentRepo *paymentRepo.PaymentRepository
	invoiceRepo *paymentRepo.InvoiceRepository
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo *paymentRepo.PaymentRepository,
	invoiceRepo *paymentRepo.InvoiceRepository,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
	}
}

// CreatePayment initiates a payment for an invoice
func (u *PaymentUsecase) CreatePayment(ctx context.Context, invoiceID int, paymentMethod string) (*entity.Payment, error) {
	// Get invoice to validate and get amount
	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("invoice not found: %w", err)
	}

	// Check if invoice is already paid
	if invoice.Status == entity.InvoiceStatusPaid {
		return nil, errors.New("invoice is already paid")
	}

	// Check if there's an existing payment
	existingPayment, err := u.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err == nil && existingPayment.Status == entity.PaymentStatusSuccess {
		return nil, errors.New("invoice already has a successful payment")
	}

	// Create payment record
	payment := &entity.Payment{
		InvoiceID:     invoiceID,
		Amount:        invoice.Amount,
		PaymentMethod: paymentMethod,
		Status:        entity.PaymentStatusPending,
		ExpiryTime:    time.Now().Add(24 * time.Hour), // 24 hour expiry by default
	}

	// TODO: Integrate with actual payment gateway (e.g., Midtrans)
	// This is where you would make a call to the payment gateway API
	// and set the relevant fields from the response:
	// - payment.TransactionID
	// - payment.PaymentURL
	// - payment.VirtualAccount
	// - payment.QRCodeURL
	// - payment.PaymentChannel

	// For now, we'll simulate this with dummy values
	payment.TransactionID = fmt.Sprintf("TRX-%d-%d", invoiceID, time.Now().Unix())

	// Set payment channel and details based on method
	switch paymentMethod {
	case "bank_transfer":
		payment.PaymentChannel = "BCA" // Example
		payment.VirtualAccount = fmt.Sprintf("9882%010d", invoiceID)
	case "e_wallet":
		payment.PaymentChannel = "DANA" // Example
		payment.QRCodeURL = fmt.Sprintf("https://api.example.com/qr/%s", payment.TransactionID)
	case "credit_card":
		payment.PaymentChannel = "VISA" // Example
		payment.PaymentURL = fmt.Sprintf("https://api.example.com/pay/%s", payment.TransactionID)
	}

	// Save payment to database
	err = u.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	return payment, nil
}

// GetPayment retrieves a payment by ID
func (u *PaymentUsecase) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	if paymentID <= 0 {
		return nil, errors.New("invalid payment ID")
	}

	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// GetPaymentByInvoice retrieves a payment by invoice ID
func (u *PaymentUsecase) GetPaymentByInvoice(ctx context.Context, invoiceID int) (*entity.Payment, error) {
	if invoiceID <= 0 {
		return nil, errors.New("invalid invoice ID")
	}

	payment, err := u.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// UpdatePaymentStatus updates the status of a payment
func (u *PaymentUsecase) UpdatePaymentStatus(ctx context.Context, paymentID int, status string) (*entity.Payment, error) {
	if paymentID <= 0 {
		return nil, errors.New("invalid payment ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		entity.PaymentStatusPending:  true,
		entity.PaymentStatusSuccess:  true,
		entity.PaymentStatusFailed:   true,
		entity.PaymentStatusExpired:  true,
		entity.PaymentStatusRefunded: true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Get payment to check if it exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Only allow certain state transitions
	if payment.Status == entity.PaymentStatusSuccess && status != entity.PaymentStatusRefunded {
		return nil, errors.New("cannot change status of a successful payment except to refunded")
	}

	var paidAt *time.Time
	if status == entity.PaymentStatusSuccess {
		now := time.Now()
		paidAt = &now
	}

	// Update status
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, status, paidAt); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// If payment is successful, update invoice status too
	if status == entity.PaymentStatusSuccess {
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPaid, &payment.TransactionID, paidAt); err != nil {
			return nil, fmt.Errorf("failed to update invoice status: %w", err)
		}
	} else if status == entity.PaymentStatusFailed || status == entity.PaymentStatusExpired {
		// Reset invoice status if payment failed or expired
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPending, nil, nil); err != nil {
			return nil, fmt.Errorf("failed to reset invoice status: %w", err)
		}
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// HandlePaymentCallback processes payment callbacks from payment gateway
func (u *PaymentUsecase) HandlePaymentCallback(ctx context.Context, transactionID string, status string, amount float64) (*entity.Payment, error) {
	// Find payment by transaction ID
	payment, err := u.paymentRepo.GetByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Verify amount
	if payment.Amount != amount {
		return nil, errors.New("payment amount mismatch")
	}

	// Map payment gateway status to our status
	var ourStatus string
	switch status {
	case "settlement", "capture":
		ourStatus = entity.PaymentStatusSuccess
	case "pending":
		ourStatus = entity.PaymentStatusPending
	case "deny", "cancel", "failure":
		ourStatus = entity.PaymentStatusFailed
	case "expire":
		ourStatus = entity.PaymentStatusExpired
	case "refund":
		ourStatus = entity.PaymentStatusRefunded
	default:
		return nil, errors.New("unknown payment status from gateway")
	}

	// Update payment status
	return u.UpdatePaymentStatus(ctx, payment.ID, ourStatus)
}

// GetTenantPayments retrieves payments for a specific tenant
func (u *PaymentUsecase) GetTenantPayments(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Payment, int, error) {
	if tenantID == "" {
		return nil, 0, errors.New("tenant ID is required")
	}

	return u.paymentRepo.GetByTenantID(ctx, tenantID, status, page, limit)
}
