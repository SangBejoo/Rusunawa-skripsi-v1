package usecase

import (
	"context"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// InvoiceUsecase defines methods for invoice operations
type InvoiceUsecase interface {
	// CreateInvoice creates a new invoice for a booking
	CreateInvoice(ctx context.Context, bookingID int, paymentMethod string, amount float64, dueDate time.Time) (*entity.Invoice, error)

	// GetInvoice retrieves an invoice by ID
	GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error)

	// GetInvoices retrieves a list of invoices with pagination and optional status filter
	GetInvoices(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error)

	// GetTenantInvoices retrieves invoices for a specific tenant
	GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Invoice, int, error)

	// UpdateInvoiceStatus updates the status of an invoice
	UpdateInvoiceStatus(ctx context.Context, invoiceID int, status string, midtransPaymentID *string, paidAt *time.Time) (*entity.Invoice, error)

	// UploadPaymentReceipt uploads a payment receipt for an invoice
	UploadPaymentReceipt(ctx context.Context, invoiceID int, fileName string, fileType string, content []byte, uploaderID int, notes string) (*entity.Payment, error)
}
