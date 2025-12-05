package payment

import (
	"context"
	"database/sql"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	booking_repo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	payment_repo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// PaymentServiceAdapter provides backward compatibility with existing PaymentService interface
type PaymentServiceAdapter struct {
	enhancedService *EnhancedPaymentService
	legacyService   *PaymentService
}

// NewPaymentServiceAdapter creates a new adapter that bridges enhanced and legacy services
func NewPaymentServiceAdapter(
	db *sql.DB,
	paymentRepo payment_repo.PaymentRepository,
	invoiceRepo payment_repo.InvoiceRepository,
	midtransRepo payment_repo.MidtransRepository,
	bookingRepo booking_repo.BookingRepository,
	midtransConfig *config.MidtransConfig,
) *PaymentServiceAdapter {
	enhanced := NewEnhancedPaymentService(db, paymentRepo, invoiceRepo, midtransRepo, bookingRepo, midtransConfig)

	// Create legacy service using repository implementations
	legacy := &PaymentService{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
	}

	return &PaymentServiceAdapter{
		enhancedService: enhanced,
		legacyService:   legacy,
	}
}

// GetPayments delegates to legacy service with additional time filters
func (a *PaymentServiceAdapter) GetPayments(ctx context.Context, status string, page, limit int) ([]entity.Payment, int, error) {
	// Use legacy service method signature that matches existing interface
	return a.legacyService.GetPayments(ctx, status, nil, nil, page, limit)
}

// GetPayment delegates to legacy service
func (a *PaymentServiceAdapter) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return a.legacyService.GetPayment(ctx, paymentID)
}

// GetTenantPayments delegates to legacy service
func (a *PaymentServiceAdapter) GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error) {
	return a.legacyService.GetTenantPayments(ctx, tenantID, status, page, limit)
}

// CreatePayment creates a new payment using enhanced service if it's Midtrans, otherwise uses legacy
func (a *PaymentServiceAdapter) CreatePayment(ctx context.Context, payment *entity.Payment) error {
	if payment.PaymentMethod == entity.PaymentMethodMidtrans {
		// Use enhanced service for Midtrans payments
		req := PaymentRequest{
			BookingID:      payment.BookingID,
			TenantID:       payment.TenantID,
			InvoiceID:      payment.InvoiceID,
			Amount:         payment.Amount,
			PaymentChannel: payment.PaymentChannel,
			Notes:          payment.Notes,
		}

		createdPayment, err := a.enhancedService.CreateMidtransPayment(ctx, req)
		if err != nil {
			return err
		}

		// Copy results back to the input payment
		*payment = *createdPayment
		return nil
	}

	// Use legacy service for other payment methods
	return a.legacyService.paymentRepo.Create(ctx, payment)
}

// UpdatePayment delegates to legacy service
func (a *PaymentServiceAdapter) UpdatePayment(ctx context.Context, payment *entity.Payment) error {
	return a.legacyService.paymentRepo.Update(ctx, payment)
}

// VerifyPayment verifies a manual payment
func (a *PaymentServiceAdapter) VerifyPayment(ctx context.Context, paymentID int, verifierID int, notes string) (*entity.Payment, *entity.Invoice, error) {
	return a.legacyService.VerifyManualPayment(ctx, paymentID, true, verifierID, notes)
}

// RejectPayment rejects a manual payment
func (a *PaymentServiceAdapter) RejectPayment(ctx context.Context, paymentID int, verifierID int, reason string) (*entity.Payment, *entity.Invoice, error) {
	return a.legacyService.VerifyManualPayment(ctx, paymentID, false, verifierID, reason)
}

// GenerateInvoice creates an invoice
func (a *PaymentServiceAdapter) GenerateInvoice(ctx context.Context, bookingID, tenantID int, items []entity.InvoiceItem, dueDate, notes string) (*entity.Invoice, error) {
	// This would need to be implemented based on the legacy service
	// For now, create a basic invoice
	invoice := &entity.Invoice{
		BookingID: bookingID,
		TenantID:  tenantID,
		Status:    entity.InvoiceUnpaid,
		Notes:     notes,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Calculate total amount from items
	var totalAmount float64
	for _, item := range items {
		totalAmount += item.Total
	}
	invoice.TotalAmount = totalAmount

	err := a.legacyService.invoiceRepo.Create(ctx, invoice)
	return invoice, err
}

// GetInvoices delegates to legacy service
func (a *PaymentServiceAdapter) GetInvoices(ctx context.Context, status string, page, limit int) ([]entity.Invoice, int, error) {
	// Use legacy service method with additional time filters
	return a.legacyService.GetInvoices(ctx, status, nil, nil, page, limit)
}

// HandleMidtransCallback uses enhanced service for better reliability
func (a *PaymentServiceAdapter) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	return a.enhancedService.HandleMidtransCallback(ctx, callback)
}

// CreateManualPayment delegates to legacy service
func (a *PaymentServiceAdapter) CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error) {
	return a.legacyService.CreateManualPayment(ctx, params)
}

// Additional helper methods for enhanced functionality

// CreateMidtransPayment provides direct access to enhanced Midtrans functionality
func (a *PaymentServiceAdapter) CreateMidtransPayment(ctx context.Context, req PaymentRequest) (*entity.Payment, error) {
	return a.enhancedService.CreateMidtransPayment(ctx, req)
}

// ValidatePayment provides validation functionality
func (a *PaymentServiceAdapter) ValidatePayment(ctx context.Context, payment *entity.Payment) error {
	if payment.Amount <= 0 {
		return PaymentError{
			Code:    ErrCodeValidation,
			Message: "Invalid amount",
			Details: "Amount must be greater than 0",
		}
	}

	if payment.BookingID <= 0 {
		return PaymentError{
			Code:    ErrCodeValidation,
			Message: "Invalid booking ID",
			Details: "Booking ID must be provided",
		}
	}

	return nil
}

// GetPaymentStatistics provides payment statistics (enhanced functionality)
func (a *PaymentServiceAdapter) GetPaymentStatistics(ctx context.Context, startDate, endDate *time.Time) (map[string]interface{}, error) {
	// This could be implemented to provide enhanced analytics
	// For now, return basic statistics
	stats := map[string]interface{}{
		"total_payments":    0,
		"verified_payments": 0,
		"pending_payments":  0,
		"failed_payments":   0,
		"total_amount":      0.0,
		"verified_amount":   0.0,
	}

	return stats, nil
}
