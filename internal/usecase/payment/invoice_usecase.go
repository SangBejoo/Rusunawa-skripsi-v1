package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// InvoiceUsecase handles invoice business logic
type InvoiceUsecase struct {
	invoiceRepo *paymentRepo.InvoiceRepository
	bookingRepo *bookingRepo.BookingRepository
}

// NewInvoiceUsecase creates a new invoice usecase
func NewInvoiceUsecase(
	invoiceRepo *paymentRepo.InvoiceRepository,
	bookingRepo *bookingRepo.BookingRepository,
) *InvoiceUsecase {
	return &InvoiceUsecase{
		invoiceRepo: invoiceRepo,
		bookingRepo: bookingRepo,
	}
}

// CreateInvoice creates a new invoice for a booking
func (u *InvoiceUsecase) CreateInvoice(ctx context.Context, bookingID int, paymentMethod string, amount float64, dueDate time.Time) (*entity.Invoice, error) {
	// Get the booking to verify it exists and check its status
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving booking: %w", err)
	}

	// Validate booking status
	if booking.Status != "approved" {
		return nil, errors.New("invoices can only be created for approved bookings")
	}

	// Check if invoice already exists
	existingInvoice, err := u.invoiceRepo.GetByBookingID(ctx, bookingID)
	if err == nil && existingInvoice != nil {
		return nil, errors.New("invoice already exists for this booking")
	}

	// If amount is not provided, calculate from room rate and booking duration
	if amount <= 0 && booking.Room != nil {
		// Calculate days between check-in and check-out
		days := int(booking.EndDate.Sub(booking.StartDate).Hours()/24) + 1 // Include both start and end days
		if days < 1 {
			days = 1
		}

		// Calculate amount based on room rate and rental type
		if booking.Room.RentalType == "bulanan" {
			// For monthly rentals, calculate months (round up)
			months := (days + 29) / 30 // Round up division
			amount = float64(months) * booking.Room.Rate
		} else {
			// For daily rentals
			amount = float64(days) * booking.Room.Rate
		}
	}

	if amount <= 0 {
		return nil, errors.New("invalid invoice amount")
	}

	// Set due date if not provided
	if dueDate.IsZero() {
		// Default due date: 3 days from now
		dueDate = time.Now().AddDate(0, 0, 3)
	}

	// Create unique invoice number
	invoiceNo := fmt.Sprintf("INV-%d-%d", bookingID, time.Now().Unix())

	// Create invoice entity
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		PaymentMethod: paymentMethod,
		InvoiceNo:     invoiceNo,
		DueDate:       dueDate,
		Amount:        amount,
		Status:        "pending",
	}

	// Save to repository
	err = u.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, fmt.Errorf("error creating invoice: %w", err)
	}

	return invoice, nil
}

// GetInvoice retrieves an invoice by ID
func (u *InvoiceUsecase) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	return u.invoiceRepo.GetByID(ctx, invoiceID)
}

// GetInvoiceByBookingID retrieves an invoice by booking ID
func (u *InvoiceUsecase) GetInvoiceByBookingID(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	return u.invoiceRepo.GetByBookingID(ctx, bookingID)
}

// GetInvoices retrieves invoices with pagination and optional status filter
func (u *InvoiceUsecase) GetInvoices(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error) {
	return u.invoiceRepo.List(ctx, status, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (u *InvoiceUsecase) GetTenantInvoices(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Invoice, int, error) {
	return u.invoiceRepo.GetTenantInvoices(ctx, tenantID, status, page, limit)
}

// UpdateInvoiceStatus updates the status of an invoice
func (u *InvoiceUsecase) UpdateInvoiceStatus(ctx context.Context, invoiceID int, status string, midtransPaymentID *string, paidAt *time.Time) (*entity.Invoice, error) {
	// Validate status
	validStatuses := map[string]bool{
		"pending":  true,
		"paid":     true,
		"failed":   true,
		"refunded": true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid invoice status")
	}

	// Get current invoice
	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}

	// Apply business rules
	// 1. Don't allow changing from 'paid' to 'pending' or 'failed'
	if invoice.Status == "paid" && (status == "pending" || status == "failed") {
		return nil, errors.New("cannot change status of a paid invoice to pending or failed")
	}

	// 2. If marking as paid, ensure we have a payment ID or paid date
	var paidAtValue time.Time
	var midtransIDValue string

	if midtransPaymentID != nil {
		midtransIDValue = *midtransPaymentID
	}

	if paidAt != nil {
		paidAtValue = *paidAt
	} else if status == "paid" && midtransIDValue == "" && paidAtValue.IsZero() {
		paidAtValue = time.Now() // Set paid time to now if not provided
	}

	// Update status
	err = u.invoiceRepo.UpdateStatus(ctx, invoiceID, status, midtransIDValue, paidAtValue)
	if err != nil {
		return nil, err
	}

	// Get updated invoice
	return u.invoiceRepo.GetByID(ctx, invoiceID)
}

// UploadPaymentReceipt uploads a receipt for an invoice
func (u *InvoiceUsecase) UploadPaymentReceipt(ctx context.Context, invoiceID int, receiptImage []byte, fileType string) (string, error) {
	// Validate receipt image
	if len(receiptImage) == 0 {
		return "", errors.New("receipt image is required")
	}

	// Get current invoice - check if it exists
	_, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return "", err
	}

	// Generate a filename for the receipt
	receiptURL := fmt.Sprintf("receipts/invoice-%d-%d.%s", invoiceID, time.Now().Unix(), fileType)

	// Update invoice with receipt URL
	err = u.invoiceRepo.UploadPaymentReceipt(ctx, invoiceID, receiptURL)
	if err != nil {
		return "", err
	}

	return receiptURL, nil
}
