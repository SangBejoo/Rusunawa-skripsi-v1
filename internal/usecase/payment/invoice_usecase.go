package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	"github.com/SangBejoo/Rusunawa/internal/util/storage"
)

// InvoiceUsecase handles invoice business logic
type InvoiceUsecase struct {
	invoiceRepo     *paymentRepo.InvoiceRepository
	bookingRepo     *bookingRepo.BookingRepository
	storageProvider storage.Provider
}

// NewInvoiceUsecase creates a new invoice usecase
func NewInvoiceUsecase(
	invoiceRepo *paymentRepo.InvoiceRepository,
	bookingRepo *bookingRepo.BookingRepository,
	storageProvider storage.Provider,
) *InvoiceUsecase {
	return &InvoiceUsecase{
		invoiceRepo:     invoiceRepo,
		bookingRepo:     bookingRepo,
		storageProvider: storageProvider,
	}
}

// CreateInvoice creates a new invoice for a booking
func (u *InvoiceUsecase) CreateInvoice(ctx context.Context, invoice *entity.Invoice) (*entity.Invoice, error) {
	// Validate inputs
	if invoice.BookingID <= 0 {
		return nil, errors.New("booking ID is required")
	}

	if invoice.Amount <= 0 {
		return nil, errors.New("invalid amount")
	}

	if invoice.DueDate.IsZero() {
		return nil, errors.New("due date is required")
	}

	// Verify that booking exists
	booking, err := u.bookingRepo.GetByID(ctx, invoice.BookingID)
	if err != nil {
		return nil, fmt.Errorf("booking not found: %w", err)
	}

	// Check if an invoice already exists for this booking
	existingInvoice, err := u.invoiceRepo.GetByBookingID(ctx, invoice.BookingID)
	if err == nil {
		return nil, fmt.Errorf("invoice already exists for this booking (ID: %d)", existingInvoice.ID)
	}

	// Ensure booking is in a valid state for invoicing
	if booking.Status != entity.BookingStatusApproved {
		return nil, fmt.Errorf("cannot create invoice for booking with status: %s", booking.Status)
	}

	// Generate invoice number if not provided
	if invoice.InvoiceNo == "" {
		invoice.InvoiceNo = generateInvoiceNumber()
	}

	// Set default payment method if not provided
	if invoice.PaymentMethod == "" {
		invoice.PaymentMethod = "Bank Transfer"
	}

	// Save invoice to database
	if err := u.invoiceRepo.Create(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	// Retrieve the created invoice with all details
	createdInvoice, err := u.invoiceRepo.GetByID(ctx, invoice.ID)
	if err != nil {
		return nil, fmt.Errorf("created invoice but failed to retrieve it: %w", err)
	}

	return createdInvoice, nil
}

// GetInvoice retrieves an invoice by ID
func (u *InvoiceUsecase) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	if invoiceID <= 0 {
		return nil, errors.New("invalid invoice ID")
	}

	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	return invoice, nil
}

// GetInvoiceByBookingID retrieves an invoice by booking ID
func (u *InvoiceUsecase) GetInvoiceByBookingID(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}

	invoice, err := u.invoiceRepo.GetByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	return invoice, nil
}

// GetInvoices retrieves invoices with optional filters
func (u *InvoiceUsecase) GetInvoices(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error) {
	return u.invoiceRepo.List(ctx, status, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (u *InvoiceUsecase) GetTenantInvoices(ctx context.Context, tenantID, status string, page, limit int) ([]*entity.Invoice, int, error) {
	if tenantID == "" {
		return nil, 0, errors.New("tenant ID is required")
	}

	return u.invoiceRepo.GetTenantInvoices(ctx, tenantID, status, page, limit)
}

// UpdateInvoiceStatus updates the status of an invoice
func (u *InvoiceUsecase) UpdateInvoiceStatus(ctx context.Context, invoiceID int, status string, midtransPaymentID *string, paidAt *time.Time) (*entity.Invoice, error) {
	if invoiceID <= 0 {
		return nil, errors.New("invalid invoice ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		entity.InvoiceStatusPending:  true,
		entity.InvoiceStatusPaid:     true,
		entity.InvoiceStatusFailed:   true,
		entity.InvoiceStatusRefunded: true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Get invoice to check if exists
	_, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// For paid status, set paid_at time if not provided
	if status == entity.InvoiceStatusPaid && paidAt == nil {
		now := time.Now()
		paidAt = &now
	}

	// Update status
	if err := u.invoiceRepo.UpdateStatus(ctx, invoiceID, status, midtransPaymentID, paidAt); err != nil {
		return nil, fmt.Errorf("failed to update invoice status: %w", err)
	}

	// Get updated invoice
	updatedInvoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated invoice: %w", err)
	}

	return updatedInvoice, nil
}

// UploadPaymentReceipt uploads a payment receipt for an invoice
func (u *InvoiceUsecase) UploadPaymentReceipt(ctx context.Context, invoiceID int, receiptImage []byte, fileType string) (string, error) {
	if invoiceID <= 0 {
		return "", errors.New("invalid invoice ID")
	}

	if len(receiptImage) == 0 {
		return "", errors.New("receipt image is required")
	}

	// Get invoice to check if exists
	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return "", fmt.Errorf("failed to get invoice: %w", err)
	}

	// Validate file type
	if !isValidImageType(fileType) {
		return "", errors.New("invalid file type, only images and PDFs are allowed")
	}

	// Generate a filename for the receipt
	ext := getFileExtension(fileType)
	filename := fmt.Sprintf("receipts/invoice_%d_%s%s", invoice.ID, time.Now().Format("20060102150405"), ext)

	// Save the file using storage provider
	receiptURL, err := u.storageProvider.Upload(ctx, filename, receiptImage, fileType)
	if err != nil {
		return "", fmt.Errorf("failed to upload receipt: %w", err)
	}

	// Update invoice with receipt URL
	if err := u.invoiceRepo.UpdateReceiptURL(ctx, invoiceID, receiptURL); err != nil {
		return "", fmt.Errorf("failed to update invoice with receipt URL: %w", err)
	}

	return receiptURL, nil
}

// SavePaymentReceipt saves a payment receipt file to the local filesystem
func (u *InvoiceUsecase) SavePaymentReceipt(invoiceId int, receiptImage []byte, fileType string) (string, error) {
	// Ensure upload directory exists
	uploadDir := "uploads/receipts"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Generate a unique filename
	ext := getFileExtension(fileType)
	filename := fmt.Sprintf("invoice_%d_%s%s", invoiceId, time.Now().Format("20060102150405"), ext)
	filePath := filepath.Join(uploadDir, filename)

	// Write the file
	if err := ioutil.WriteFile(filePath, receiptImage, 0644); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	// Return the relative path
	return filePath, nil
}

// Helper functions
func generateInvoiceNumber() string {
	return fmt.Sprintf("INV-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
}

func isValidImageType(fileType string) bool {
	validTypes := []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"application/pdf",
	}

	for _, validType := range validTypes {
		if fileType == validType {
			return true
		}
	}
	return false
}

func getFileExtension(fileType string) string {
	switch fileType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "application/pdf":
		return ".pdf"
	default:
		return ".bin"
	}
}
