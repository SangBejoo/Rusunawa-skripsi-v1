package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"github.com/SangBejoo/Rusunawa/pkg/midtrans"
)

// PaymentUsecase manages payment operations
type PaymentUsecase struct {
	paymentRepo      *paymentRepo.PaymentRepository
	invoiceRepo      *paymentRepo.InvoiceRepository
	midtransLinkRepo *paymentRepo.MidtransPaymentLinkRepository
	bookingRepo      *bookingRepo.BookingRepository
	tenantRepo       *tenantRepo.TenantRepository
	midtransConfig   *config.MidtransConfig
	midtransService  *midtrans.MidtransService
}

// GetTenantTenantTn implamentP payment.PaymentUsecase.
func (u *PaymentUsecase) GetTenantPayments(ctx context.Context, tenantID int, status string, page int, limit int) ([]*entity.Payment, int, error) {
	panic("unimplemented")
}

// HandleMidtransCallback implements payment.PaymentUsecase.
func (u *PaymentUsecase) HandleMidtransCallback(ctx context.Context, callback *entity.MidtransCallback) error {
	panic("unimplemented")
}

// UploadPaymentProof implements payment.PaymentUsecase.
func (u *PaymentUsecase) UploadPaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	panic("unimplemented")
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo *paymentRepo.PaymentRepository,
	invoiceRepo *paymentRepo.InvoiceRepository,
	midtransLinkRepo *paymentRepo.MidtransPaymentLinkRepository,
	bookingRepo *bookingRepo.BookingRepository,
	tenantRepo *tenantRepo.TenantRepository,
	midtransConfig *config.MidtransConfig,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo:      paymentRepo,
		invoiceRepo:      invoiceRepo,
		midtransLinkRepo: midtransLinkRepo,
		bookingRepo:      bookingRepo,
		tenantRepo:       tenantRepo,
		midtransConfig:   midtransConfig,
	}
}

// GenerateInvoice creates an invoice for a booking
func (u *PaymentUsecase) GenerateInvoice(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	// Get booking details
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error fetching booking: %w", err)
	}

	// Check if booking exists and is approved
	if booking == nil {
		return nil, errors.New("booking not found")
	}
	if booking.Status != entity.BookingStatusApproved {
		return nil, errors.New("cannot generate invoice for non-approved booking")
	}

	// Generate invoice number
	// Format: INV-{YY}{MM}{DD}-{BookingID}
	now := time.Now()
	invoiceNumber := fmt.Sprintf("INV-%s-%d", now.Format("060102"), bookingID)

	// Create invoice entity
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		TenantID:      booking.TenantID,
		InvoiceNumber: invoiceNumber,
		InvoiceNo:     invoiceNumber, // For compatibility
		TotalAmount:   booking.TotalAmount,
		Amount:        booking.TotalAmount, // For compatibility
		Status:        entity.InvoiceStatusUnpaid,
		IssueDate:     now,
		IssuedAt:      now,                  // For compatibility
		DueDate:       now.AddDate(0, 0, 7), // Due in 7 days
		Notes:         "Payment for room booking",
	}

	// Save invoice to database
	err = u.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, fmt.Errorf("error creating invoice: %w", err)
	}

	// Add booking reference to invoice
	invoice.Booking = booking

	return invoice, nil
}

// GetInvoice retrieves an invoice by its ID
func (u *PaymentUsecase) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}

	// Get associated booking information
	booking, err := u.bookingRepo.GetByID(ctx, invoice.BookingID)
	if err != nil {
		// Don't fail the whole request if booking can't be found
		// Just log the error and continue
		fmt.Printf("Warning: could not fetch booking %d for invoice %d: %v\n",
			invoice.BookingID, invoice.InvoiceID, err)
	} else {
		invoice.Booking = booking
	}

	// Get tenant information
	tenant, err := u.tenantRepo.GetByID(ctx, invoice.TenantID)
	if err != nil {
		// Don't fail the whole request if tenant can't be found
		fmt.Printf("Warning: could not fetch tenant %d for invoice %d: %v\n",
			invoice.TenantID, invoice.InvoiceID, err)
	} else {
		invoice.Tenant = tenant
	}

	return invoice, nil
}

// GetInvoicesByBooking retrieves all invoices for a booking
func (u *PaymentUsecase) GetInvoicesByBooking(ctx context.Context, bookingID int) ([]*entity.Invoice, error) {
	return u.invoiceRepo.GetByBookingID(ctx, bookingID)
}

// GetTenantInvoices retrieves all invoices for a tenant
func (u *PaymentUsecase) GetTenantInvoices(ctx context.Context, tenantID int, page, pageSize int) ([]*entity.Invoice, int, error) {
	// Convert page to offset
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	invoices, total, err := u.invoiceRepo.GetByTenantID(ctx, tenantID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	// For each invoice, try to get booking information
	for _, invoice := range invoices {
		booking, err := u.bookingRepo.GetByID(ctx, invoice.BookingID)
		if err == nil && booking != nil {
			invoice.Booking = booking
		}
	}

	return invoices, total, nil
}

// CreatePayment creates a new payment record
func (u *PaymentUsecase) CreatePayment(ctx context.Context, bookingID, tenantID int, amount float64,
	method entity.PaymentMethod, channel string) (*entity.Payment, error) {

	// Check if booking exists
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error fetching booking: %w", err)
	}
	if booking == nil {
		return nil, errors.New("booking not found")
	}

	// Create payment entity
	payment := &entity.Payment{
		BookingID:      bookingID,
		TenantID:       tenantID,
		Amount:         amount,
		Status:         entity.PaymentStatusPending,
		PaymentMethod:  method,
		PaymentChannel: channel,
		Notes:          fmt.Sprintf("Payment for booking #%d via %s", bookingID, channel),
	}

	// If payment method is Midtrans, get appropriate payment link
	if method == entity.PaymentMethodMidtrans {
		// Determine tenant type and rental type
		var tenantType, rentalType string

		// Get tenant information to determine tenant type
		tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("error fetching tenant: %w", err)
		}

		// Map tenant type (simplify as needed)
		switch strings.ToLower(tenant.TenantType) {
		case "mahasiswa":
			if strings.ToUpper(tenant.Gender) == "L" {
				tenantType = "mahasiswa_putra"
			} else {
				tenantType = "mahasiswa_putri"
			}
		default:
			tenantType = "non_mahasiswa"
		}

		// Determine rental type based on booking duration
		days := int(booking.CheckOut.Sub(booking.CheckIn).Hours() / 24)
		if days <= 7 {
			rentalType = "harian"
		} else {
			rentalType = "bulanan"
		}

		// Get payment link
		link, err := u.midtransLinkRepo.GetPaymentLink(ctx, tenantType, rentalType)
		if err != nil {
			return nil, fmt.Errorf("error fetching payment link: %w", err)
		}

		// Set payment URL
		payment.PaymentURL = link.PaymentURL
	}

	// Save payment to database
	err = u.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("error creating payment: %w", err)
	}

	// Add booking reference to payment
	payment.Booking = booking

	return payment, nil
}

// CreateManualPayment creates a new manual payment record
func (u *PaymentUsecase) CreateManualPayment(ctx context.Context, bookingID int, amount float64) (*entity.Payment, error) {
	// Get booking information
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error fetching booking: %w", err)
	}
	if booking == nil {
		return nil, errors.New("booking not found")
	}

	// Create payment entity
	payment := &entity.Payment{
		BookingID:      bookingID,
		TenantID:       booking.Tenant.ID, // Use ID from Tenant entity
		Amount:         amount,
		Status:         entity.PaymentStatusPending,
		PaymentMethod:  entity.PaymentMethodManual,
		PaymentChannel: "manual_upload",
		Notes:          fmt.Sprintf("Manual payment for booking #%d", bookingID),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment to database
	err = u.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("error creating payment: %w", err)
	}

	// Add booking reference to payment
	payment.Booking = booking

	return payment, nil
}

// GetPayment retrieves a payment by its ID
func (u *PaymentUsecase) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	// Get associated booking information
	booking, err := u.bookingRepo.GetByID(ctx, payment.BookingID)
	if err == nil && booking != nil {
		payment.Booking = booking
	}

	// Get tenant information
	tenant, err := u.tenantRepo.GetByID(ctx, payment.TenantID)
	if err == nil && tenant != nil {
		payment.Tenant = tenant
	}

	// Get payment proof if available
	proof, err := u.paymentRepo.GetPaymentProof(ctx, paymentID)
	if err == nil && proof != nil {
		payment.Proof = proof
	}

	// Get invoice if available
	if payment.InvoiceID != nil {
		invoice, err := u.invoiceRepo.GetByID(ctx, *payment.InvoiceID)
		if err == nil && invoice != nil {
			payment.Invoice = invoice
		}
	}

	return payment, nil
}

// GetPaymentByID retrieves a payment by its ID (interface compatibility)
func (u *PaymentUsecase) GetPaymentByID(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return u.GetPayment(ctx, paymentID)
}

// GetBookingPayments retrieves all payments for a booking
func (u *PaymentUsecase) GetBookingPayments(ctx context.Context, bookingID int, status string) ([]*entity.Payment, error) {
	payments, err := u.paymentRepo.GetByBookingID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	// If status is not specified, return all payments
	if status == "" {
		return payments, nil
	}

	// Filter payments by status if specified
	filteredPayments := make([]*entity.Payment, 0)
	for _, payment := range payments {
		if string(payment.Status) == status {
			filteredPayments = append(filteredPayments, payment)
		}
	}

	return filteredPayments, nil
}

// VerifyPayment marks a payment as verified
func (u *PaymentUsecase) VerifyPayment(ctx context.Context, paymentID, verifierID int) error {
	// Get payment information
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}

	// Check if payment is already verified
	if payment.Status == entity.PaymentStatusVerified {
		return errors.New("payment already verified")
	}

	// Mark payment as verified
	err = u.paymentRepo.VerifyPayment(ctx, paymentID, verifierID)
	if err != nil {
		return err
	}

	// If payment is linked to an invoice, mark it as paid
	if payment.InvoiceID != nil {
		err = u.invoiceRepo.MarkAsPaid(ctx, *payment.InvoiceID, string(payment.PaymentMethod), payment.TransactionID)
		if err != nil {
			// Log the error but don't fail the whole operation
			fmt.Printf("Warning: could not mark invoice %d as paid: %v\n", *payment.InvoiceID, err)
		}
	}

	// Update booking payment status if needed
	booking, err := u.bookingRepo.GetByID(ctx, payment.BookingID)
	if err == nil && booking != nil {
		// Get all payments for this booking
		payments, err := u.paymentRepo.GetByBookingID(ctx, payment.BookingID)
		if err == nil {
			// Calculate total paid amount
			var totalPaid float64
			for _, p := range payments {
				if p.Status == entity.PaymentStatusVerified {
					totalPaid += p.Amount
				}
			}

			// Determine payment status
			var paymentStatus string
			if totalPaid >= booking.TotalAmount {
				paymentStatus = "paid"
			} else if totalPaid > 0 {
				paymentStatus = "partially_paid"
			} else {
				paymentStatus = "unpaid"
			} // Update booking payment status
			err = u.bookingRepo.UpdatePaymentStatusForBooking(ctx, payment.BookingID, paymentStatus)
			if err != nil {
				fmt.Printf("Warning: could not update booking %d payment status: %v\n", payment.BookingID, err)
			}
		}
	}

	return nil
}

// UpdatePaymentStatus updates the status of a payment
func (u *PaymentUsecase) UpdatePaymentStatus(ctx context.Context, paymentID int, status entity.PaymentStatus, notes string, verifierID *int) error {
	if verifierID != nil && status == entity.PaymentStatusVerified {
		return u.VerifyPayment(ctx, paymentID, *verifierID)
	}
	return u.paymentRepo.UpdateStatus(ctx, paymentID, status, notes)
}

// GetPendingPayments retrieves all pending payments (for admin dashboard)
func (u *PaymentUsecase) GetPendingPayments(ctx context.Context, page, pageSize int) ([]*entity.Payment, int, error) {
	// Convert page to offset
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	return u.paymentRepo.GetPendingPayments(ctx, pageSize, offset)
}

// SubmitPaymentProof submits proof for a manual payment
func (u *PaymentUsecase) SubmitPaymentProof(ctx context.Context,
	paymentID int, fileURL, fileName, fileType, thumbnailURL,
	bankName, accountNumber, accountHolderName string,
	transferDate *time.Time, notes string) error {

	// Check if payment exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}

	// Check if payment method is manual
	if payment.PaymentMethod != entity.PaymentMethodManual {
		return errors.New("payment proof can only be submitted for manual payments")
	}

	// Create payment proof entity
	proof := &entity.PaymentProof{
		PaymentID:         paymentID,
		FileURL:           fileURL,
		FileName:          fileName,
		FileType:          fileType,
		ThumbnailURL:      thumbnailURL,
		BankName:          bankName,
		AccountNumber:     accountNumber,
		AccountHolderName: accountHolderName,
		TransferDate:      transferDate,
		Notes:             notes,
	}

	// Save payment proof to database
	return u.paymentRepo.SavePaymentProof(ctx, proof)
}

// GetMidtransPaymentLink retrieves a Midtrans payment link based on tenant type and rental type
func (u *PaymentUsecase) GetMidtransPaymentLink(ctx context.Context, tenantType, rentalType string) (*entity.MidtransPaymentLink, error) {
	return u.midtransLinkRepo.GetPaymentLink(ctx, tenantType, rentalType)
}

// ListMidtransPaymentLinks retrieves all Midtrans payment links
func (u *PaymentUsecase) ListMidtransPaymentLinks(ctx context.Context) ([]*entity.MidtransPaymentLink, error) {
	return u.midtransLinkRepo.ListPaymentLinks(ctx)
}

// CreateMidtransPaymentLink creates a new Midtrans payment link
func (u *PaymentUsecase) CreateMidtransPaymentLink(ctx context.Context, tenantType, rentalType, paymentURL, linkCode string) (*entity.MidtransPaymentLink, error) {
	// Create payment link entity
	link := &entity.MidtransPaymentLink{
		TenantType: tenantType,
		RentalType: rentalType,
		PaymentURL: paymentURL,
		LinkCode:   linkCode,
	}

	// Save payment link to database
	err := u.midtransLinkRepo.CreatePaymentLink(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("error creating payment link: %w", err)
	}

	return link, nil
}

// UpdateMidtransPaymentLink updates an existing Midtrans payment link
func (u *PaymentUsecase) UpdateMidtransPaymentLink(ctx context.Context, linkID int, paymentURL, linkCode string) error {
	// Get existing payment link
	link, err := u.midtransLinkRepo.GetPaymentLink(ctx, "", "")
	if err != nil {
		return err
	}

	// Update fields
	link.PaymentURL = paymentURL
	link.LinkCode = linkCode

	// Save changes to database
	return u.midtransLinkRepo.UpdatePaymentLink(ctx, link)
}

// DeleteMidtransPaymentLink deletes a Midtrans payment link
func (u *PaymentUsecase) DeleteMidtransPaymentLink(ctx context.Context, linkID int) error {
	return u.midtransLinkRepo.DeletePaymentLink(ctx, linkID)
}

// CreateMidtransPaymentWithLink creates a payment record and generates a Midtrans payment link
func (u *PaymentUsecase) CreateMidtransPaymentWithLink(ctx context.Context, bookingID int, amount float64) (*entity.Payment, string, error) {
	// Get booking details to get tenant information
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, "", fmt.Errorf("error fetching booking: %w", err)
	}

	if booking == nil {
		return nil, "", errors.New("booking not found")
	}
	// Get tenant details for customer info
	tenant, err := u.tenantRepo.GetByID(ctx, booking.TenantID)
	if err != nil {
		return nil, "", fmt.Errorf("error fetching tenant: %w", err)
	}

	// Generate unique order ID
	orderID := strings.ReplaceAll(fmt.Sprintf("ORDER-%s-%d", time.Now().Format("20060102150405"), bookingID), "-", "")

	// Create payment record first
	payment := &entity.Payment{
		BookingID:      bookingID,
		TenantID:       tenant.ID,
		Amount:         amount,
		Status:         entity.PaymentStatusPending,
		PaymentMethod:  entity.PaymentMethodMidtrans,
		PaymentChannel: "payment_link",
		TransactionID:  fmt.Sprintf("TRANS-%s", orderID),
		PaymentURL:     "", // Will be updated with Midtrans link
		Notes:          fmt.Sprintf("Midtrans payment for booking #%d", bookingID),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save initial payment record
	err = u.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create payment record: %w", err)
	}

	// Create Midtrans payment link record
	now := time.Now()
	paymentLink := &entity.MidtransPaymentLink{
		OrderID:       orderID,
		TransactionID: payment.TransactionID,
		PaymentID:     payment.PaymentID,
		BookingID:     bookingID,
		TenantID:      tenant.ID,
		Amount:        amount,
		CustomerName:  tenant.Name,
		CustomerEmail: tenant.Email,
		Description:   fmt.Sprintf("Payment for Booking #%d", bookingID),
		TenantType:    tenant.TenantType,
		RentalType:    getRentalType(booking),
		Status:        "active",
		ExpiryTime:    now.Add(24 * time.Hour),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Call Midtrans API to create transaction
	midtransResp, err := u.midtransService.CreateTransaction(ctx, payment, tenant, booking)
	if err != nil {
		// If Midtrans API call fails, delete the payment record
		_ = u.paymentRepo.DeleteByID(ctx, payment.PaymentID)
		return nil, "", fmt.Errorf("failed to create Midtrans transaction: %w", err)
	}

	// Update payment link with Midtrans response
	paymentLink.PaymentURL = midtransResp.RedirectURL

	// Save payment link
	err = u.midtransLinkRepo.CreatePaymentLink(ctx, paymentLink)
	if err != nil {
		// If we fail to save payment link, delete the payment record
		_ = u.paymentRepo.DeleteByID(ctx, payment.PaymentID)
		return nil, "", fmt.Errorf("failed to save payment link: %w", err)
	}

	// Update payment record with payment URL
	payment.PaymentURL = midtransResp.RedirectURL
	err = u.paymentRepo.Update(ctx, payment)
	if err != nil {
		return nil, "", fmt.Errorf("failed to update payment with URL: %w", err)
	}

	return payment, midtransResp.RedirectURL, nil
}

// Helper function to determine rental type from booking
func getRentalType(booking *entity.Booking) string {
	duration := booking.CheckOut.Sub(booking.CheckIn)
	if duration.Hours() <= 24*7 { // 7 days or less
		return "daily"
	}
	return "monthly"
}

// CheckMidtransStatus checks a payment's status with Midtrans
func (u *PaymentUsecase) CheckMidtransStatus(ctx context.Context, transactionID string) (*entity.MidtransStatus, error) {
	// Find payment by transaction ID
	payment, err := u.paymentRepo.GetPaymentByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to find payment: %w", err)
	}

	// Initialize Midtrans status without TransactionID field
	status := &entity.MidtransStatus{
		Status:          string(payment.Status),
		PaymentType:     payment.PaymentChannel,
		GrossAmount:     payment.Amount,
		TransactionTime: payment.UpdatedAt,
	}

	return status, nil
}

// SetMidtransService sets the Midtrans service instance
func (u *PaymentUsecase) SetMidtransService(service *midtrans.MidtransService) {
	u.midtransService = service
}

// CreateMidtransPayment creates a new payment using Midtrans payment gateway
func (u *PaymentUsecase) CreateMidtransPayment(ctx context.Context, bookingID int, amount float64) (*entity.Payment, error) {
	// Create payment through Midtrans with link and return only the payment
	payment, _, err := u.CreateMidtransPaymentWithLink(ctx, bookingID, amount)
	return payment, err
}

// GetPaymentStatistics retrieves payment statistics for a given time period
func (u *PaymentUsecase) GetPaymentStatistics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.PaymentStatisticData, error) {
	stats := make([]*entity.PaymentStatisticData, 0)

	// Get all payments within the date range
	payments, err := u.paymentRepo.GetPaymentsByDateRange(ctx, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("error fetching payments: %w", err)
	}

	// Group payments based on the groupBy parameter
	groupedPayments := make(map[string][]*entity.Payment)
	for _, payment := range payments {
		var period string
		switch strings.ToLower(groupBy) {
		case "daily":
			period = payment.CreatedAt.Format("2006-01-02")
		case "monthly":
			period = payment.CreatedAt.Format("2006-01")
		case "yearly":
			period = payment.CreatedAt.Format("2006")
		default:
			period = payment.CreatedAt.Format("2006-01-02") // Default to daily
		}
		groupedPayments[period] = append(groupedPayments[period], payment)
	}

	// Calculate statistics for each period
	for period, periodPayments := range groupedPayments {
		var totalAmount, verifiedAmount, pendingAmount float64
		var transactionCount int
		paymentMethods := make(map[string]int)

		for _, payment := range periodPayments {
			totalAmount += payment.Amount
			transactionCount++

			// Track payment methods
			paymentMethods[string(payment.PaymentMethod)]++

			// Track amounts by status
			if payment.Status == entity.PaymentStatusVerified {
				verifiedAmount += payment.Amount
			} else if payment.Status == entity.PaymentStatusPending {
				pendingAmount += payment.Amount
			}
		}

		// Determine most used payment method
		var mostUsedMethod string
		maxCount := 0
		for method, count := range paymentMethods {
			if count > maxCount {
				maxCount = count
				mostUsedMethod = method
			}
		}

		// Create statistics data
		statData := &entity.PaymentStatisticData{
			Period:           period,
			TotalAmount:      totalAmount,
			VerifiedAmount:   verifiedAmount,
			PendingAmount:    pendingAmount,
			TransactionCount: transactionCount,
			PaymentMethod:    mostUsedMethod,
		}
		stats = append(stats, statData)
	}

	return stats, nil
}

// GetPayments retrieves payments with filtering and pagination
func (u *PaymentUsecase) GetPayments(ctx context.Context, filter entity.PaymentFilter, page, limit int) ([]*entity.Payment, int, error) {
	// Convert page to offset
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	// Get all payments within the date range
	payments, err := u.paymentRepo.GetPaymentsByDateRange(ctx, filter.GetStartDate(), filter.GetEndDate())
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching payments: %w", err)
	}

	// Apply filters
	filteredPayments := make([]*entity.Payment, 0)
	for _, payment := range payments {
		// Filter by status if specified
		if filter.Status != "" && filter.Status != "all" && string(payment.Status) != filter.Status {
			continue
		}

		// Filter by payment method if specified
		if filter.PaymentMethod != "" && filter.PaymentMethod != "all" && string(payment.PaymentMethod) != filter.PaymentMethod {
			continue
		}

		filteredPayments = append(filteredPayments, payment)
	}

	// Get total count before pagination
	totalCount := len(filteredPayments)

	// Apply pagination
	start := offset
	end := offset + limit
	if start >= len(filteredPayments) {
		return []*entity.Payment{}, totalCount, nil
	}
	if end > len(filteredPayments) {
		end = len(filteredPayments)
	}

	return filteredPayments[start:end], totalCount, nil
}
