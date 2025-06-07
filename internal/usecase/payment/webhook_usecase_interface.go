package usecase

import (
	"context"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// WebhookUsecaser defines the interface that must be implemented by webhook handlers
type WebhookUsecaser interface {
	// HandleMidtransWebhook processes webhooks from Midtrans
	HandleMidtransWebhook(ctx context.Context, transactionID, status string, amount float64) (*entity.Payment, error)

	// HandleMidtransNotification processes notification from Midtrans
	HandleMidtransNotification(ctx context.Context, orderID, transactionStatus, fraudStatus string, grossAmount float64) (*entity.Payment, error)

	// ProcessWebhook processes a generic webhook from any payment provider
	ProcessWebhook(ctx context.Context, webhookData map[string]interface{}) error

	// Added methods required by handler
	GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	UpdatePaymentStatusByTransaction(ctx context.Context, transactionID, status string, paidAt *time.Time) error

	// ProcessMidtransWebhookData processes the data from Midtrans webhook
	ProcessMidtransWebhookData(ctx context.Context, webhookData map[string]interface{}) error
}
