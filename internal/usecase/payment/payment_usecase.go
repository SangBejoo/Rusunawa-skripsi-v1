package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	midtransService "github.com/SangBejoo/Rusunawa/internal/service/midtrans"
)

// PaymentUsecase handles payment business logic
type PaymentUsecase struct {
	paymentRepo *paymentRepo.PaymentRepository
	invoiceRepo *paymentRepo.InvoiceRepository
	bookingRepo *bookingRepo.BookingRepository
	roomRepo    *roomRepo.RoomRepository
	midtrans    *midtransService.MidtransService
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo *paymentRepo.PaymentRepository,
	invoiceRepo *paymentRepo.InvoiceRepository,
	bookingRepo *bookingRepo.BookingRepository,
	roomRepo *roomRepo.RoomRepository,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
		bookingRepo: bookingRepo,
		roomRepo:    roomRepo,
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

	// Check if payment method is an integer (method_id) or string (method name)
	var methodID int
	methodName := paymentMethod

	// If paymentMethod is a number, treat it as method_id
	if id, err := strconv.Atoi(paymentMethod); err == nil {
		methodID = id
		// We need to get the method name for later use
		if methodID == 1 {
			methodName = "midtrans"
		} else if methodID == 2 {
			methodName = "manual_upload"
		} else {
			return nil, errors.New("invalid payment method ID")
		}
	} else {
		// It's a string, get the method_id from the name
		id, err := u.paymentRepo.GetMethodIDByName(ctx, paymentMethod)
		if err != nil {
			return nil, fmt.Errorf("invalid payment method: %w", err)
		}
		methodID = id
	}

	// Create payment record
	payment := &entity.Payment{
		InvoiceID:     invoiceID,
		Amount:        invoice.Amount,
		MethodID:      methodID,
		PaymentMethod: methodName,
		Status:        entity.PaymentStatusPending,
		ExpiryTime:    time.Now().Add(24 * time.Hour), // 24 hour expiry by default
	}

	// Handle different payment methods
	if methodName == "manual_upload" {
		// For manual payments, simply create a pending payment that will be approved by admin
		payment.TransactionID = fmt.Sprintf("MAN-%d-%d", invoiceID, time.Now().Unix())
		payment.PaymentChannel = "Manual Transfer"
		payment.Provider = "manual"
	} else if methodName == "midtrans" {
		// For Midtrans payments, use pre-generated payment links based on room classification and rental type
		payment.Provider = "midtrans"

		// Get booking info to determine room classification and rental type
		booking, err := u.bookingRepo.GetByID(ctx, invoice.BookingID)
		if err != nil {
			return nil, fmt.Errorf("failed to get booking information: %w", err)
		}

		// Get room details to determine classification and rental type
		room, err := u.roomRepo.GetByID(ctx, booking.RoomID)
		if err != nil {
			return nil, fmt.Errorf("failed to get room information: %w", err)
		}

		// Get classification and rental type names
		classification, err := u.roomRepo.GetClassificationName(ctx, room.ClassificationID)
		if err != nil {
			return nil, fmt.Errorf("failed to get room classification: %w", err)
		}

		rentalType, err := u.roomRepo.GetRentalTypeName(ctx, room.RentalTypeID)
		if err != nil {
			return nil, fmt.Errorf("failed to get rental type: %w", err)
		}

		// Get pre-generated payment link
		paymentLink, found := midtransService.GetPaymentLink(classification, rentalType)
		if !found {
			return nil, fmt.Errorf("no pre-generated payment link found for %s %s", classification, rentalType)
		}

		// Set payment details using the pre-generated link
		payment.TransactionID = fmt.Sprintf("%s-%d", paymentLink.OrderID, invoiceID)
		payment.PaymentURL = paymentLink.URL
		payment.PaymentChannel = "midtrans_link"
	} else {
		return nil, errors.New("unsupported payment method")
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
	// Extract the original payment ID from the transaction ID
	// Format is "{ORDER_ID}-{INVOICE_ID}"

	// Find payment by transaction ID pattern
	payment, err := u.paymentRepo.FindByTransactionIDPattern(ctx, transactionID)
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

// CheckPaymentStatus checks the status of a payment (either Midtrans or manual)
func (u *PaymentUsecase) CheckPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Provider == "midtrans" {
		// For Midtrans payments, check with webhook if status has been updated
		// This is now simplified since we're using payment links
		// We rely on webhooks to update the status

		// If payment is still pending and past expiry time, mark as expired
		if payment.Status == entity.PaymentStatusPending && time.Now().After(payment.ExpiryTime) {
			return u.UpdatePaymentStatus(ctx, paymentID, entity.PaymentStatusExpired)
		}
	}

	// Return current payment status
	return payment, nil
}

// For backward compatibility, rename the old function to CheckMidtransPaymentStatus
// and have it call CheckPaymentStatus instead
func (u *PaymentUsecase) CheckMidtransPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return u.CheckPaymentStatus(ctx, paymentID)
}

// RejectManualPayment rejects a manual payment
func (u *PaymentUsecase) RejectManualPayment(ctx context.Context, paymentID int, reason string) error {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual and waiting for approval
	if payment.PaymentMethod != "manual_upload" || payment.Status != entity.PaymentStatusWaitingApproval {
		return errors.New("only manual payments waiting for approval can be rejected")
	}

	// Update payment status and add rejection reason
	if err := u.paymentRepo.UpdateStatusWithNotes(ctx, paymentID, entity.PaymentStatusFailed, nil, reason); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}

// GeneratePaymentAnalytics generates analytics data for payments
func (u *PaymentUsecase) GeneratePaymentAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.PaymentAnalytics, error) {
	return u.paymentRepo.GetPaymentAnalytics(ctx, startDate, endDate, groupBy)
}
