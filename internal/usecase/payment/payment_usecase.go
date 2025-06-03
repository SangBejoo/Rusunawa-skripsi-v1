package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	midtransService "github.com/SangBejoo/Rusunawa/internal/service/midtrans"
)

// PaymentUsecase handles payment business logic
type PaymentUsecase struct {
	paymentRepo *paymentRepo.PaymentRepository
	invoiceRepo *paymentRepo.InvoiceRepository
	midtrans    *midtransService.MidtransService
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo *paymentRepo.PaymentRepository,
	invoiceRepo *paymentRepo.InvoiceRepository,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
		midtrans:    midtransService.NewMidtransService(),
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

	// Handle different payment methods
	if paymentMethod == "manual" {
		// For manual payments, simply create a pending payment that will be approved by admin
		payment.TransactionID = fmt.Sprintf("MAN-%d-%d", invoiceID, time.Now().Unix())
		payment.PaymentChannel = "Manual Transfer"
	} else {
		// For Midtrans payments, integrate with Midtrans API
		// Set payment channel based on method if not specified
		switch paymentMethod {
		case "bank_transfer":
			payment.PaymentChannel = "BCA" // Default bank
		case "e_wallet":
			payment.PaymentChannel = "GOPAY" // Default e-wallet
		case "credit_card":
			payment.PaymentChannel = "CREDIT_CARD"
		default:
			return nil, errors.New("unsupported payment method")
		}

		// Create transaction in Midtrans
		midtransResp, err := u.midtrans.CreateTransaction(payment, invoice)
		if err != nil {
			return nil, fmt.Errorf("failed to create payment in Midtrans: %w", err)
		}

		// Update payment with Midtrans response
		payment.TransactionID = midtransResp.TransactionID

		// Add payment details based on method
		switch paymentMethod {
		case "bank_transfer":
			if len(midtransResp.VirtualAccountNumbers) > 0 {
				payment.VirtualAccount = midtransResp.VirtualAccountNumbers[0].VANumber
			}
		case "e_wallet":
			// Extract QR Code or payment URL from actions
			for _, action := range midtransResp.Actions {
				if action["name"] == "generate-qr-code" {
					payment.QRCodeURL = action["url"]
				} else if action["name"] == "deeplink-redirect" {
					payment.PaymentURL = action["url"]
				}
			}
		case "credit_card":
			payment.PaymentURL = midtransResp.RedirectURL
		}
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
		transactionID := payment.TransactionID
		var paidAtValue time.Time
		if paidAt != nil {
			paidAtValue = *paidAt
		}
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPaid, transactionID, paidAtValue); err != nil {
			return nil, fmt.Errorf("failed to update invoice status: %w", err)
		}
	} else if status == entity.PaymentStatusFailed || status == entity.PaymentStatusExpired {
		// Reset invoice status if payment failed or expired
		emptyTime := time.Time{} // Use empty time.Time instead of nil
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPending, "", emptyTime); err != nil {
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

// UploadManualPaymentReceipt uploads a receipt for a manual payment
func (u *PaymentUsecase) UploadManualPaymentReceipt(ctx context.Context, paymentID int, content []byte, fileType string) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual
	if payment.PaymentMethod != "manual" {
		return nil, errors.New("receipt upload is only available for manual payments")
	}

	// Check if payment is pending
	if payment.Status != entity.PaymentStatusPending {
		return nil, errors.New("receipt can only be uploaded for pending payments")
	}

	// Generate receipt ID
	receiptID := fmt.Sprintf("RECEIPT-%d-%d", paymentID, time.Now().Unix())

	// Save receipt to database
	if err := u.paymentRepo.SavePaymentReceipt(ctx, paymentID, content, receiptID, fileType); err != nil {
		return nil, fmt.Errorf("failed to save payment receipt: %w", err)
	}

	// Update payment status to waiting for admin approval
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, "waiting_approval", nil); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// ApproveManualPayment approves a manual payment by an admin
func (u *PaymentUsecase) ApproveManualPayment(ctx context.Context, paymentID int, approved bool, adminID string) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual and waiting for approval
	if payment.PaymentMethod != "manual" || payment.Status != "waiting_approval" {
		return nil, errors.New("only manual payments waiting for approval can be approved")
	}

	// Set status based on approval
	status := entity.PaymentStatusSuccess
	var paidAt *time.Time

	if approved {
		now := time.Now()
		paidAt = &now
	} else {
		status = entity.PaymentStatusFailed
	}

	// Update payment status
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, status, paidAt); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// If approved, update invoice status too
	if approved {
		transactionID := payment.TransactionID
		paidAtValue := *paidAt
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPaid, transactionID, paidAtValue); err != nil {
			return nil, fmt.Errorf("failed to update invoice status: %w", err)
		}
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// CheckMidtransPaymentStatus checks the status of a Midtrans payment
func (u *PaymentUsecase) CheckMidtransPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is not manual
	if payment.PaymentMethod == "manual" {
		return nil, errors.New("cannot check Midtrans status for manual payments")
	}

	// Check transaction status in Midtrans
	midtransResp, err := u.midtrans.CheckTransactionStatus(payment.TransactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to check transaction status: %w", err)
	}

	// Map Midtrans status to our status
	var ourStatus string
	var paidAt *time.Time

	switch midtransResp.TransactionStatus {
	case "capture", "settlement":
		ourStatus = entity.PaymentStatusSuccess
		now := time.Now()
		paidAt = &now
	case "pending":
		ourStatus = entity.PaymentStatusPending
	case "deny", "cancel", "failure":
		ourStatus = entity.PaymentStatusFailed
	case "expire":
		ourStatus = entity.PaymentStatusExpired
	case "refund":
		ourStatus = entity.PaymentStatusRefunded
	default:
		return nil, errors.New("unknown status from Midtrans")
	}

	// Update payment status if changed
	if payment.Status != ourStatus {
		if err := u.paymentRepo.UpdateStatus(ctx, paymentID, ourStatus, paidAt); err != nil {
			return nil, fmt.Errorf("failed to update payment status: %w", err)
		}

		// If payment is successful, update invoice status too
		if ourStatus == entity.PaymentStatusSuccess {
			transactionID := payment.TransactionID
			var paidAtValue time.Time
			if paidAt != nil {
				paidAtValue = *paidAt
			}
			if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPaid, transactionID, paidAtValue); err != nil {
				return nil, fmt.Errorf("failed to update invoice status: %w", err)
			}
		}
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}
