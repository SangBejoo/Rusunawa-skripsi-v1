package payment

import (
	"context"
)

// MidtransService interface for Midtrans payment processing
type MidtransService interface {
	CreateTransaction(ctx context.Context, flow *PaymentFlow, customerDetails *CustomerDetails) (*MidtransResponse, error)
	GetTransactionStatus(ctx context.Context, orderID string) (string, error)
	CancelTransaction(ctx context.Context, orderID string) error
}

// NotificationService interface for sending notifications
type NotificationService interface {
	SendPaymentCreated(flow *PaymentFlow) error
	SendPaymentVerified(flow *PaymentFlow) error
	SendPaymentFailed(flow *PaymentFlow, reason string) error
	SendInstallmentReminder(installment *InstallmentPlan) error
}
