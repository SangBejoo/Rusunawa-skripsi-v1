package payment

import (
	"context"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// CreateMidtransPaymentRequest represents the request to create a Midtrans payment
type CreateMidtransPaymentRequest struct {
	BookingID       int     `json:"booking_id"`
	TenantID        int     `json:"tenant_id"`
	InvoiceID       int     `json:"invoice_id"`
	Amount          float64 `json:"amount"`
	PaymentChannel  string  `json:"payment_channel"`
	Notes           string  `json:"notes"`
	CustomerDetails struct {
		FirstName  string `json:"first_name"`
		LastName   string `json:"last_name"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
		Address    string `json:"address"`
		City       string `json:"city"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
	} `json:"customer_details"`
}

// PaymentUseCase defines the business logic interface for payment operations
type PaymentUseCase interface {
	// Core payment operations
	GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error)
	GetPayments(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Payment, int, error)
	GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error)
	GetPendingManualPayments(ctx context.Context, page, limit int) ([]entity.PendingManualPayment, int, error)

	// Invoice operations with Midtrans integration
	GenerateInvoiceWithMidtrans(ctx context.Context, bookingID, tenantID int, dueDate time.Time, notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error) // Manual payment operations
	CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error)
	VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifierID int, verifierRole string, notes string) (*entity.Payment, *entity.Invoice, error)
	GetPaymentProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error)
	GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error)
	GetPaymentProofDetails(ctx context.Context, paymentID int) (*entity.PaymentProofDetails, error)

	// Midtrans payment operations
	CreateMidtransPayment(ctx context.Context, req CreateMidtransPaymentRequest) (*entity.Payment, error)
	GenerateSnapToken(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error)

	// Invoice operations
	GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error)
	GetInvoices(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Invoice, int, error)
	GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error)

	// New tenant-specific invoice operations
	GetTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.Invoice, error)
	// Enhanced invoice operations
	GetEnhancedTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.EnhancedInvoice, error)

	// Enhanced tenant payments with proof
	GetTenantPaymentsWithProof(ctx context.Context, req entity.GetTenantPaymentsWithProofRequest) (*entity.GetTenantPaymentsWithProofResponse, error)

	// Payment methods
	GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]entity.PaymentMethod, error)

	// Midtrans callback handling
	HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error)
}

// PaymentStorage defines a facade interface for accessing all payment-related repositories
type PaymentStorage interface {
	Payment() PaymentRepository
	Invoice() InvoiceRepository
	Midtrans() MidtransRepository
}

// PaymentRepository defines the data access interface for the usecase layer
type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	GetByID(ctx context.Context, id int) (*entity.Payment, error)
	GetAll(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Payment, int, error)
	GetByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error)
	GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
	Delete(ctx context.Context, id int) error
	SavePaymentProof(ctx context.Context, proof *entity.PaymentProof) error
	GetPaymentProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error)
	GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	GetTotalVerifiedPayments(ctx context.Context, invoiceID int) (float64, error)

	// New enhanced payment methods
	GetTenantPaymentsWithProof(ctx context.Context, tenantID int, filter map[string]interface{}, page, limit int) ([]entity.PaymentWithProof, int, error)
	GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error)
}

// InvoiceRepository defines the data access interface for the usecase layer
type InvoiceRepository interface {
	Create(ctx context.Context, invoice *entity.Invoice) error
	GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error)
	GetAllInvoices(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Invoice, int, error)
	GetInvoicesByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error)
	GetInvoicesByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error)
	Update(ctx context.Context, invoice *entity.Invoice) error
	AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error
	GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error)

	// New tenant-specific invoice operations
	GetTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.Invoice, error)
	// Enhanced invoice operations
	GetEnhancedInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.EnhancedInvoice, error)
}

// MidtransRepository defines the data access interface for the usecase layer
type MidtransRepository interface {
	// Legacy methods
	SaveMidtransToken(ctx context.Context, token *entity.MidtransToken) error
	LogMidtransTransaction(ctx context.Context, orderID, transactionID string, statusCode, status, paymentType string, amount float64, callbackData string) error

	// Snap token methods
	SaveSnapToken(ctx context.Context, token *entity.MidtransSnapToken) error
	GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error)
	GetSnapToken(ctx context.Context, token string) (*entity.MidtransSnapToken, error)
	MarkTokenAsUsed(ctx context.Context, tokenID int) error
}
