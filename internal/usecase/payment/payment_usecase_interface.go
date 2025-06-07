package usecase

import (
	"context"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentUsecaseInterface defines methods for payment operations
type PaymentUsecaseInterface interface {
	// Original methods
	CreatePayment(ctx context.Context, invoiceID int, paymentMethod string) (*entity.Payment, error)
	GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error)
	GetPaymentByInvoice(ctx context.Context, invoiceID int) (*entity.Payment, error)
	UpdatePaymentStatus(ctx context.Context, paymentID int, status string) (*entity.Payment, error)
	HandlePaymentCallback(ctx context.Context, transactionID string, status string, amount float64) (*entity.Payment, error)
	GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Payment, int, error)
	UploadManualPaymentReceipt(ctx context.Context, paymentID int, content []byte, fileType string, uploadedByID int) (*entity.Payment, error)
	CheckPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error)

	// Additional methods required by the handler
	GetPaymentLinkByRoom(ctx context.Context, roomID int) (*entity.PaymentLink, error)
	GenerateInvoiceWithPaymentLink(ctx context.Context, bookingID int, methodID int) (*entity.Invoice, *entity.PaymentLink, error)
	ApproveManualPayment(ctx context.Context, paymentID int, notes string) (*entity.Payment, error)
	RejectManualPayment(ctx context.Context, paymentID int, reason string) (*entity.Payment, error)
	GetPaymentMethods(ctx context.Context) ([]*entity.PaymentMethod, error)
	GetPaymentReceiptImage(ctx context.Context, paymentID int) ([]byte, string, error)
	GeneratePaymentReceiptThumbnail(ctx context.Context, paymentID int, width, height int) ([]byte, string, error)
	ProcessWebhook(ctx context.Context, webhookData map[string]interface{}) error
	ProcessMidtransWebhook(ctx context.Context, webhookData map[string]interface{}) error
}
