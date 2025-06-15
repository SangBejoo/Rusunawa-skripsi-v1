package payment

import (
	"context"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentRepository defines the data access interface for payment operations
type PaymentRepository interface {
	// Core payment operations
	Create(ctx context.Context, payment *entity.Payment) error
	GetByID(ctx context.Context, id int) (*entity.Payment, error)
	GetAll(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Payment, int, error)
	GetByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error)
	GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) // Added method
	Update(ctx context.Context, payment *entity.Payment) error
	Delete(ctx context.Context, id int) error
	GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	GetTotalVerifiedPayments(ctx context.Context, invoiceID int) (float64, error)
	// Payment proof operations
	SavePaymentProof(ctx context.Context, proof *entity.PaymentProof) error
	GetPaymentProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error)
	UpdatePaymentProof(ctx context.Context, proof *entity.PaymentProof) error

	// New enhanced payment operations
	GetTenantPaymentsWithProof(ctx context.Context, tenantID int, filter map[string]interface{}, page, limit int) ([]entity.PaymentWithProof, int, error)
	GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error)
}

// InvoiceRepository defines the data access interface for invoice operations
type InvoiceRepository interface { // Invoice operations
	Create(ctx context.Context, invoice *entity.Invoice) error
	GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error)
	GetAllInvoices(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Invoice, int, error)
	GetInvoicesByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error)
	GetInvoicesByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error) // Added method
	Update(ctx context.Context, invoice *entity.Invoice) error
	// New tenant-specific invoice operations
	GetTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.Invoice, error)
	GetEnhancedInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.EnhancedInvoice, error)

	// Invoice item operations
	AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error
	GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error)
}

// MidtransRepository defines the data access interface for Midtrans integration
type MidtransRepository interface {
	// Midtrans token operations
	SaveMidtransToken(ctx context.Context, token *entity.MidtransToken) error
	GetMidtransTokenByID(ctx context.Context, id int) (*entity.MidtransToken, error)
	GetMidtransTokenByToken(ctx context.Context, token string) (*entity.MidtransToken, error)
	MarkTokenAsUsed(ctx context.Context, id int) error

	// Midtrans transaction logging
	LogMidtransTransaction(ctx context.Context, orderID, transactionID string, statusCode, status, paymentType string, amount float64, callbackData string) error
	GetMidtransTransactionByOrderID(ctx context.Context, orderID string) (map[string]interface{}, error)
}
