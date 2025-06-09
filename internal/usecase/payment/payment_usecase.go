package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	midtransUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/midtrans"
)

// PaymentUsecase handles business logic for payments
// Use interfaces for easier testing
type PaymentUsecase struct {
	paymentRepo     entity.PaymentRepository
	invoiceRepo     entity.InvoiceRepository
	bookingRepo     entity.BookingRepository
	midtransUsecase *midtransUsecase.MidtransUsecase
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo entity.PaymentRepository,
	invoiceRepo entity.InvoiceRepository,
	bookingRepo entity.BookingRepository,
	midtransUsecase *midtransUsecase.MidtransUsecase,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo:     paymentRepo,
		invoiceRepo:     invoiceRepo,
		bookingRepo:     bookingRepo,
		midtransUsecase: midtransUsecase,
	}
}

// CreatePayment creates a new payment
func (u *PaymentUsecase) CreatePayment(ctx context.Context,
	bookingID, tenantID, invoiceID int,
	amount float64,
	paymentMethod, paymentChannel, notes string) (*entity.Payment, error) {

	// Validate payment amount
	if amount <= 0 {
		return nil, errors.New("payment amount must be greater than zero")
	}

	// Validate that booking exists
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("invalid booking ID: %w", err)
	}

	// Validate that the tenant is the owner of the booking
	if booking.TenantID != tenantID {
		return nil, errors.New("tenant does not own this booking")
	}

	// If invoice ID is provided, validate that it exists and belongs to the booking
	if invoiceID != 0 {
		invoice, err := u.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
		if err != nil {
			return nil, fmt.Errorf("invalid invoice ID: %w", err)
		}

		if invoice.BookingID != bookingID {
			return nil, errors.New("invoice does not belong to this booking")
		}
	}

	// Create payment object
	payment := &entity.Payment{
		BookingID:      bookingID,
		TenantID:       tenantID,
		InvoiceID:      invoiceID,
		Amount:         amount,
		Status:         entity.PaymentStatus("pending"),
		PaymentMethod:  entity.PaymentMethod(paymentMethod),
		PaymentChannel: paymentChannel,
		Notes:          notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment to database
	if err := u.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("error creating payment: %w", err)
	}

	// If this is a Midtrans payment, use midtrans usecase to initiate payment
	if paymentMethod == "midtrans" && u.midtransUsecase != nil {
		// Get tenant name for customer details
		firstName := ""
		if booking.Tenant != nil {
			firstName = booking.Tenant.Name
		}
		lastName := ""

		customerDetails := &entity.CustomerDetails{
			FirstName:  firstName,
			LastName:   lastName,
			Email:      booking.Tenant.Email,
			Phone:      booking.Tenant.Phone,
			Address:    booking.Tenant.Address,
			City:       "Jakarta", // Default city
			PostalCode: "10000",   // Default postal code
			Country:    "IDN",     // Default country
		}

		// Create payment items
		var items []entity.PaymentItem
		if invoiceID != 0 {
			// If invoice provided, use invoice items
			invoice, _ := u.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
			if invoice != nil && len(invoice.Items) > 0 {
				for _, item := range invoice.Items {
					items = append(items, entity.PaymentItem{
						ID:       fmt.Sprintf("ITEM-%d", item.ID),
						Name:     item.Description,
						Price:    item.UnitPrice,
						Quantity: item.Quantity,
					})
				}
			} else {
				// If no items, create a default one
				items = []entity.PaymentItem{
					{
						ID:       fmt.Sprintf("INV-%d", invoiceID),
						Name:     "Invoice Payment",
						Price:    amount,
						Quantity: 1,
					},
				}
			}
		} else {
			// Create default item for booking payment
			items = []entity.PaymentItem{
				{
					ID:       fmt.Sprintf("BOOKING-%d", bookingID),
					Name:     "Booking Payment",
					Price:    amount,
					Quantity: 1,
				},
			}
		}

		// Initiate payment with Midtrans
		midtransPayment, err := u.midtransUsecase.InitiatePayment(
			ctx,
			bookingID,
			invoiceID,
			amount,
			paymentChannel,
			customerDetails,
			"", // Let Midtrans generate order ID
			items,
		)

		if err != nil {
			// Update payment status to failed
			payment.Status = entity.PaymentStatus("failed")
			payment.Notes = fmt.Sprintf("%s. Error: %s", notes, err.Error())
			u.paymentRepo.Update(ctx, payment)

			return nil, fmt.Errorf("error initiating Midtrans payment: %w", err)
		}

		// Update payment with Midtrans details
		payment.TransactionID = midtransPayment.TransactionID
		payment.PaymentURL = midtransPayment.PaymentURL

		if err := u.paymentRepo.Update(ctx, payment); err != nil {
			return nil, fmt.Errorf("error updating payment with Midtrans details: %w", err)
		}
	}

	return payment, nil
}

// GetPayment retrieves a payment by ID
func (u *PaymentUsecase) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payment: %w", err)
	}

	// If this is a Midtrans payment, check current status
	if payment.PaymentMethod == entity.PaymentMethod("midtrans") && payment.Status == entity.PaymentStatus("pending") && u.midtransUsecase != nil {
		if payment.TransactionID != "" {
			// Check status from Midtrans
			_, err := u.midtransUsecase.CheckPaymentStatus(ctx, payment.TransactionID)
			if err != nil {
				// Log error but continue
				fmt.Printf("Error checking Midtrans status: %v\n", err)
			}

			// Refresh payment data after status check
			payment, err = u.paymentRepo.GetByID(ctx, paymentID)
			if err != nil {
				return nil, fmt.Errorf("error retrieving refreshed payment: %w", err)
			}
		}
	}

	return payment, nil
}

// GetPayments retrieves payments with optional status filter
func (u *PaymentUsecase) GetPayments(ctx context.Context, status string, page, limit int) ([]entity.Payment, int, error) {
	if status != "" {
		return u.paymentRepo.GetByStatus(ctx, entity.PaymentStatus(status), page, limit)
	}

	return u.paymentRepo.GetAll(ctx, page, limit)
}

// GetTenantPayments retrieves payments for a specific tenant
func (u *PaymentUsecase) GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error) {
	if status != "" {
		// Get payments filtered by status
		payments, count, err := u.paymentRepo.GetByTenantIDAndStatus(ctx, tenantID, entity.PaymentStatus(status), page, limit)
		if err != nil {
			return nil, 0, fmt.Errorf("error retrieving tenant payments by status: %w", err)
		}
		return payments, count, nil
	}

	// Get all tenant payments
	payments, count, err := u.paymentRepo.GetByTenantID(ctx, tenantID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("error retrieving tenant payments: %w", err)
	}

	return payments, count, nil
}

// UpdatePaymentStatus updates the status of a payment
func (u *PaymentUsecase) UpdatePaymentStatus(ctx context.Context, paymentID int, status string, verifiedBy int, notes string) (*entity.Payment, error) {
	// Get payment
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payment: %w", err)
	}

	// Validate status
	validStatus := map[string]bool{
		"pending":  true,
		"verified": true,
		"failed":   true,
		"refunded": true,
		"expired":  true,
	}

	if !validStatus[status] {
		return nil, fmt.Errorf("invalid payment status: %s", status)
	}

	// Update status
	payment.Status = entity.PaymentStatus(status)

	// If setting to verified, set verified by and time
	if status == "verified" {
		now := time.Now()
		payment.VerifiedAt = &now
		payment.VerifiedBy = &verifiedBy

		// If payment date not set, set it to now
		if payment.PaymentDate == nil {
			payment.PaymentDate = &now
		}
	}

	// Update notes if provided
	if notes != "" {
		payment.Notes = notes
	}

	payment.UpdatedAt = time.Now()

	// Save changes
	if err := u.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("error updating payment: %w", err)
	}

	return payment, nil
}

// UploadPaymentProof uploads a proof of payment
func (u *PaymentUsecase) UploadPaymentProof(ctx context.Context,
	paymentID int,
	fileName, fileType string,
	content []byte,
	bankName, accountNumber, accountHolderName string,
	transferDate *time.Time,
	notes string) (*entity.PaymentProof, error) {

	// Validate payment exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("invalid payment ID: %w", err)
	}

	// Create proof object
	proof := &entity.PaymentProof{
		PaymentID:         paymentID,
		FileName:          fileName,
		FileType:          fileType,
		BankName:          bankName,
		AccountNumber:     accountNumber,
		AccountHolderName: accountHolderName,
		TransferDate:      transferDate,
		Notes:             notes,
		UploadedAt:        time.Now(),
	}

	// For now, we'll store the file in local storage
	// In production, you would upload this to cloud storage and store the URL

	// Generate a file URL (in production this would be a cloud storage URL)
	fileURL := fmt.Sprintf("/uploads/payment-proofs/%d-%s", paymentID, fileName)
	proof.FileURL = fileURL

	// Create proof record
	if err := u.paymentRepo.CreateProof(ctx, proof); err != nil {
		return nil, fmt.Errorf("error saving payment proof: %w", err)
	}

	// Update payment to show proof was uploaded
	if payment.Notes == "" {
		payment.Notes = "Payment proof uploaded"
	} else {
		payment.Notes = payment.Notes + ". Payment proof uploaded"
	}

	payment.UpdatedAt = time.Now()
	if err := u.paymentRepo.Update(ctx, payment); err != nil {
		// Log error but continue
		fmt.Printf("Error updating payment after proof upload: %v\n", err)
	}

	return proof, nil
}

// GetPaymentProof retrieves a payment proof
func (u *PaymentUsecase) GetPaymentProof(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	proof, err := u.paymentRepo.GetProofByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payment proof: %w", err)
	}

	if proof == nil {
		return nil, errors.New("no payment proof found")
	}

	return proof, nil
}

// VerifyPayment verifies a payment
func (u *PaymentUsecase) VerifyPayment(ctx context.Context, paymentID int, approved bool, verifiedBy int, notes string) (*entity.Payment, error) {
	// Get payment
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payment: %w", err)
	}

	if payment.Status == entity.PaymentStatus("verified") && approved {
		return nil, errors.New("payment already verified")
	}

	// Update status based on approval
	status := "verified"
	if !approved {
		status = "failed"
	}

	// Update verification details
	now := time.Now()
	payment.Status = entity.PaymentStatus(status)

	if notes != "" {
		if payment.Notes != "" {
			payment.Notes = payment.Notes + ". " + notes
		} else {
			payment.Notes = notes
		}
	}

	payment.UpdatedAt = now

	// Save changes
	if err := u.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("error updating payment: %w", err)
	}

	// If payment verified, update invoice if associated
	if approved && payment.InvoiceID > 0 {
		invoice, err := u.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err == nil {
			// Check if invoice is fully paid
			payments, err := u.paymentRepo.GetByInvoiceID(ctx, invoice.ID)
			if err == nil {
				var totalPaid float64
				for _, p := range payments {
					if p.Status == entity.PaymentStatus("verified") {
						totalPaid += p.Amount
					}
				}

				// Update invoice status based on payment amount
				if totalPaid >= invoice.TotalAmount {
					invoice.Status = entity.InvoiceStatus("paid")
					invoice.PaidDate = &now
				} else if totalPaid > 0 {
					invoice.Status = entity.InvoiceStatus("partially_paid")
				} // Save invoice changes using context parameter
				invoice.UpdatedAt = time.Now()
				if err := u.invoiceRepo.UpdateInvoice(ctx, invoice); err != nil {
					// Log error but continue
					fmt.Printf("Error updating invoice status: %v\n", err)
				}
			}
		}
	}

	return payment, nil
}

// GetInvoice retrieves an invoice by ID
func (u *PaymentUsecase) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	invoice, err := u.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving invoice: %w", err)
	}

	// Get payments for this invoice
	payments, err := u.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err == nil && len(payments) > 0 {
		invoice.Payments = payments
	}

	return invoice, nil
}

// GetInvoices retrieves all invoices with optional status filter
func (u *PaymentUsecase) GetInvoices(ctx context.Context, status string, page, limit int) ([]entity.Invoice, int, error) {
	if status != "" {
		invoices, count, err := u.invoiceRepo.GetInvoicesByStatus(ctx, entity.InvoiceStatus(status), page, limit)
		if err != nil {
			return nil, 0, fmt.Errorf("error getting invoices by status: %w", err)
		}
		return invoices, count, nil
	}

	return u.invoiceRepo.GetInvoices(ctx, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (u *PaymentUsecase) GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error) {
	if status != "" {
		// Filter by status
		invoices, count, err := u.invoiceRepo.GetInvoicesByTenantIDAndStatus(ctx, tenantID, entity.InvoiceStatus(status), page, limit)
		if err != nil {
			return nil, 0, fmt.Errorf("error retrieving tenant invoices by status: %w", err)
		}
		return invoices, count, nil
	}

	// Get all tenant invoices
	invoices, count, err := u.invoiceRepo.GetInvoicesByTenantID(ctx, tenantID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("error retrieving tenant invoices: %w", err)
	}

	return invoices, count, nil
}

// GenerateInvoice generates a new invoice for a booking
func (u *PaymentUsecase) GenerateInvoice(ctx context.Context, bookingID int, dueDate time.Time, notes string) (*entity.Invoice, error) {
	// Get booking
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving booking: %w", err)
	}

	// Generate invoice number (format: INV-YEAR-MONTH-BOOKING_ID)
	now := time.Now()
	invoiceNumber := fmt.Sprintf("INV-%d%02d-%d", now.Year(), now.Month(), bookingID)

	// Create invoice
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		TenantID:      booking.TenantID,
		InvoiceNumber: invoiceNumber,
		TotalAmount:   booking.TotalAmount,
		Status:        entity.InvoiceStatus("unpaid"),
		IssueDate:     now,
		DueDate:       dueDate,
		Notes:         notes,
		PaymentMethod: "manual", // Default to manual payment
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Create invoice in database
	if err := u.invoiceRepo.CreateInvoice(ctx, invoice); err != nil {
		return nil, fmt.Errorf("error creating invoice: %w", err)
	}

	// Add invoice item for the booking
	item := &entity.InvoiceItem{
		InvoiceID:   invoice.ID,
		Description: fmt.Sprintf("Room booking from %s to %s", booking.CheckIn.Format("2006-01-02"), booking.CheckOut.Format("2006-01-02")),
		Quantity:    1,
		UnitPrice:   booking.TotalAmount,
		Total:       booking.TotalAmount,
		CreatedAt:   now,
	}

	if err := u.invoiceRepo.AddInvoiceItem(ctx, item); err != nil {
		// Log error but continue
		fmt.Printf("Error adding invoice item: %v\n", err)
	} else {
		// Add item to invoice object
		invoice.Items = append(invoice.Items, *item)
	}

	return invoice, nil
}

// GetByBookingID retrieves payments for a specific booking
func (u *PaymentUsecase) GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) {
	payments, err := u.paymentRepo.GetByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payments for booking: %w", err)
	}

	return payments, nil
}

// Function to add missing GetByTransactionID method
func (u *PaymentUsecase) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	// Check if this method exists in the repository
	payment, err := u.paymentRepo.GetByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving payment by transaction ID: %w", err)
	}

	return payment, nil
}
