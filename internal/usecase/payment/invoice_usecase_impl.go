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
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
)

// InvoiceUsecaseImpl implements the InvoiceUsecase interface
type InvoiceUsecaseImpl struct {
	invoiceRepo *paymentRepo.InvoiceRepository
	bookingRepo *bookingRepo.BookingRepository
	roomRepo    *roomRepo.RoomRepository
	tenantRepo  *tenantRepo.TenantRepository
}

// NewInvoiceUsecase creates a new invoice usecase
func NewInvoiceUsecase(
	invoiceRepo *paymentRepo.InvoiceRepository,
	bookingRepo *bookingRepo.BookingRepository,
	roomRepo *roomRepo.RoomRepository,
	tenantRepo *tenantRepo.TenantRepository,
) InvoiceUsecase {
	return &InvoiceUsecaseImpl{
		invoiceRepo: invoiceRepo,
		bookingRepo: bookingRepo,
		roomRepo:    roomRepo,
		tenantRepo:  tenantRepo,
	}
}

// CreateInvoice creates a new invoice for a booking
func (u *InvoiceUsecaseImpl) CreateInvoice(ctx context.Context, bookingID int, paymentMethod string, amount float64, dueDate time.Time) (*entity.Invoice, error) {
	// Get booking to verify it exists
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("booking not found: %w", err)
	}

	// Generate invoice number with date and booking ID
	invoiceNo := fmt.Sprintf("INV-%d-%s", bookingID, strconv.FormatInt(time.Now().Unix(), 10))

	// Determine method ID from payment method string
	var methodID int
	switch paymentMethod {
	case "midtrans":
		methodID = 1
	case "manual_upload":
		methodID = 2
	default:
		return nil, errors.New("invalid payment method")
	}

	// Use booking amount if no amount specified
	if amount <= 0 {
		amount = booking.TotalAmount
	}

	// Use default due date (7 days from now) if not specified
	if dueDate.IsZero() {
		dueDate = time.Now().Add(7 * 24 * time.Hour)
	}

	// Create invoice entity
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		MethodID:      methodID,
		PaymentMethod: paymentMethod,
		InvoiceNo:     invoiceNo,
		IssuedAt:      time.Now(),
		DueDate:       dueDate,
		Amount:        amount,
		Status:        string(entity.InvoiceStatusPending),
	}

	// Save invoice to database
	err = u.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	return invoice, nil
}

// GetInvoice retrieves an invoice by ID
func (u *InvoiceUsecaseImpl) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	return u.invoiceRepo.GetByID(ctx, invoiceID)
}

// GetInvoices retrieves a list of invoices with pagination and optional status filter
func (u *InvoiceUsecaseImpl) GetInvoices(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error) {
	return u.invoiceRepo.GetAll(ctx, status, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (u *InvoiceUsecaseImpl) GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Invoice, int, error) {
	return u.invoiceRepo.GetByTenantID(ctx, tenantID, status, page, limit)
}

// UpdateInvoiceStatus updates the status of an invoice
func (u *InvoiceUsecaseImpl) UpdateInvoiceStatus(ctx context.Context, invoiceID int, status string, midtransPaymentID *string, paidAt *time.Time) (*entity.Invoice, error) {
	// Validate status
	validStatuses := map[string]bool{
		string(entity.InvoiceStatusPending):  true,
		string(entity.InvoiceStatusPaid):     true,
		string(entity.InvoiceStatusFailed):   true,
		string(entity.InvoiceStatusRefunded): true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid invoice status")
	}

	// Get the invoice to check if it exists
	_, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("invoice not found: %w", err)
	}

	// If moving to paid status, ensure we have a payment ID and paid date
	if status == string(entity.InvoiceStatusPaid) && paidAt == nil {
		now := time.Now()
		paidAt = &now
	}

	// Default midtransPaymentID if nil
	mpID := ""
	if midtransPaymentID != nil {
		mpID = *midtransPaymentID
	}

	// Update the invoice status
	err = u.invoiceRepo.UpdateStatus(ctx, invoiceID, status, mpID, paidAt)
	if err != nil {
		return nil, fmt.Errorf("failed to update invoice status: %w", err)
	}

	// Get the updated invoice
	updatedInvoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated invoice: %w", err)
	}

	return updatedInvoice, nil
}

// UploadPaymentReceipt uploads a payment receipt for an invoice
func (u *InvoiceUsecaseImpl) UploadPaymentReceipt(ctx context.Context, invoiceID int, fileName string, fileType string, content []byte, uploaderID int, notes string) (*entity.Payment, error) {
	// Create a new payment record for this receipt
	payment := &entity.Payment{
		InvoiceID:       invoiceID,
		Amount:          0, // Set to 0 or fetch the amount if needed
		MethodID:        2, // Manual upload method ID
		PaymentMethod:   "manual_upload",
		PaymentChannel:  "manual",
		TransactionID:   fmt.Sprintf("MAN-%d-%d", invoiceID, time.Now().Unix()),
		Status:          "waiting_approval", // Initial status for manual payments
		Provider:        "manual",
		ReceiptID:       fmt.Sprintf("RCPT-%d-%d", invoiceID, time.Now().Unix()),
		ReceiptFileType: fileType,
		Notes:           notes,
	}

	// Save payment record to database
	// This would typically be implemented in your repository
	// For simplicity, we'll just return the payment entity

	return payment, nil
}
