package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// GetPaymentByTransactionID retrieves a payment by transaction ID
func (u *PaymentUsecase) GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	if transactionID == "" {
		return nil, errors.New("transaction ID is required")
	}

	payment, err := u.paymentRepo.GetByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// UpdatePaymentStatusByTransaction updates the status of a payment by transaction ID
func (u *PaymentUsecase) UpdatePaymentStatusByTransaction(ctx context.Context, transactionID string, status string, paidAt *time.Time) error {
	if transactionID == "" {
		return errors.New("transaction ID is required")
	}

	// Validate status
	validStatuses := map[string]bool{
		entity.PaymentStatusPending:         true,
		entity.PaymentStatusWaitingApproval: true,
		entity.PaymentStatusSuccess:         true,
		entity.PaymentStatusFailed:          true,
		entity.PaymentStatusExpired:         true,
		entity.PaymentStatusRefunded:        true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status value")
	}

	// Get payment to check if it exists and get its ID
	payment, err := u.paymentRepo.GetByTransactionID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}

	// Only allow certain state transitions
	if payment.Status == entity.PaymentStatusSuccess && status != entity.PaymentStatusRefunded {
		return errors.New("cannot change status of a successful payment except to refunded")
	}

	// Update status
	if err := u.paymentRepo.UpdateStatus(ctx, payment.ID, status, paidAt); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// If payment is successful, update invoice status too
	if status == entity.PaymentStatusSuccess {
		var paidAtValue time.Time
		if paidAt != nil {
			paidAtValue = *paidAt
		} else {
			paidAtValue = time.Now()
		}

		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPaid, payment.TransactionID, paidAtValue); err != nil {
			return fmt.Errorf("failed to update invoice status: %w", err)
		}
	} else if status == entity.PaymentStatusFailed || status == entity.PaymentStatusExpired {
		// Reset invoice status if payment failed or expired
		emptyTime := time.Time{} // Use empty time.Time instead of nil
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, entity.InvoiceStatusPending, "", emptyTime); err != nil {
			return fmt.Errorf("failed to reset invoice status: %w", err)
		}
	}

	return nil
}

// ProcessMidtransWebhook processes a webhook notification from Midtrans
func (u *PaymentUsecase) ProcessMidtransWebhook(ctx context.Context, notificationData map[string]interface{}) error {
	// Extract necessary data from the notification
	transactionID, ok := notificationData["transaction_id"].(string)
	if !ok || transactionID == "" {
		return errors.New("invalid transaction ID in notification")
	}

	transactionStatus, ok := notificationData["transaction_status"].(string)
	if !ok || transactionStatus == "" {
		return errors.New("invalid transaction status in notification")
	}

	// Map Midtrans status to our status
	var ourStatus string
	var paidAt *time.Time

	switch transactionStatus {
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
		return fmt.Errorf("unknown transaction status from Midtrans: %s", transactionStatus)
	}

	// Update payment status
	return u.UpdatePaymentStatusByTransaction(ctx, transactionID, ourStatus, paidAt)
}
