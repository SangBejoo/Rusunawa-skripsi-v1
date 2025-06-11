package service

import (
	"context"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentServiceInterface defines the contract for payment service
type PaymentServiceInterface interface {
	// Midtrans payments
	CreatePaymentWithMidtrans(ctx context.Context, req CreateMidtransPaymentRequest) (*entity.Payment, error)
	CreateSnapTransaction(ctx context.Context, orderID string, amount float64, customer *entity.CustomerDetails, items []entity.PaymentItem) (string, string, error)

	// Manual payments
	CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error)

	// Payment management
	GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error)
	GetPayments(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]*entity.Payment, int, error)
	GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Payment, int, error)
	UpdatePaymentStatus(ctx context.Context, paymentID int, status string, verifiedBy int, notes string) (*entity.Payment, error)

	// Payment verification
	VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifiedBy int, notes string) (*entity.Payment, *entity.Invoice, error)
	HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error)

	// Payment methods
	GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]*entity.PaymentMethodEntity, error)

	// Invoice management
	GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error)
	GetInvoices(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]*entity.Invoice, int, error)
	GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Invoice, int, error)
	GenerateInvoiceWithMidtrans(ctx context.Context, bookingID, tenantID int, dueDate time.Time, notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransSnapToken, error)

	// Status checking
	CheckPaymentStatus(ctx context.Context, orderID string) (*entity.MidtransTransaction, error)
}

// MidtransServiceInterface defines the contract for Midtrans-specific operations
type MidtransServiceInterface interface {
	GenerateSnapToken(ctx context.Context, bookingID, invoiceID int, customerDetails *entity.CustomerDetails) (*entity.MidtransSnapToken, error)
	GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error)
	CreatePaymentLink(ctx context.Context, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error)
	UpdatePaymentLink(ctx context.Context, id int, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error)
}
