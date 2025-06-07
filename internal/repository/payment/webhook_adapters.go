package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// WebhookPaymentAdapter adapts PaymentRepository to usecase.PaymentRepository interface
type WebhookPaymentAdapter struct {
	Repository *PaymentRepository
}

func (a *WebhookPaymentAdapter) GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	payment, err := a.Repository.FindByTransactionIDPattern(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}
	return payment, nil
}

func (a *WebhookPaymentAdapter) UpdatePaymentStatusByTransaction(ctx context.Context, transactionID, status string, paidAt *time.Time) error {
	payment, err := a.Repository.FindByTransactionIDPattern(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}
	return a.Repository.UpdateStatus(ctx, payment.PaymentID, status, paidAt)
}

func (a *WebhookPaymentAdapter) GetByID(ctx context.Context, paymentID string) (*entity.Payment, error) {
	id, err := strconv.Atoi(paymentID)
	if err != nil {
		return nil, fmt.Errorf("invalid paymentID: %w", err)
	}
	return a.Repository.GetByID(ctx, id)
}

// WebhookInvoiceAdapter adapts InvoiceRepository to usecase.InvoiceRepository interface
type WebhookInvoiceAdapter struct {
	Repository *InvoiceRepository
}

func (a *WebhookInvoiceAdapter) UpdateStatus(ctx context.Context, invoiceID, status, transactionID string, paidAt *time.Time) error {
	id, err := strconv.Atoi(invoiceID)
	if err != nil {
		return fmt.Errorf("invalid invoiceID: %w", err)
	}
	return a.Repository.UpdateStatus(ctx, id, status, transactionID, paidAt)
}
