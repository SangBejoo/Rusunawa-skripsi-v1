package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
	"github.com/google/uuid"
)

type paymentUseCase struct {
	paymentRepo    PaymentRepository
	invoiceRepo    InvoiceRepository
	midtransRepo   MidtransRepository
	midtransClient midtrans.Client
	bookingRepo    BookingRepository
	tenantRepo     TenantRepository
	storageService StorageService
}

// BookingRepository defines the required booking data access methods
type BookingRepository interface {
	GetByID(ctx context.Context, id int) (*entity.Booking, error)
	Update(ctx context.Context, booking *entity.Booking) error
}

// TenantRepository defines the required tenant data access methods
type TenantRepository interface {
	GetByID(ctx context.Context, id int) (*entity.Tenant, error)
}

// StorageService defines methods for handling file storage
type StorageService interface {
	SaveFile(ctx context.Context, content []byte, path string) (string, error)
	GenerateThumbnail(ctx context.Context, content []byte, maxSize int) ([]byte, error)
}

// NewPaymentUseCase creates a new payment use case
func NewPaymentUseCase(
	paymentRepo PaymentRepository,
	invoiceRepo InvoiceRepository,
	midtransRepo MidtransRepository,
	midtransClient midtrans.Client,
	bookingRepo BookingRepository,
	tenantRepo TenantRepository,
	storageService StorageService,
) PaymentUseCase {
	return &paymentUseCase{
		paymentRepo:    paymentRepo,
		invoiceRepo:    invoiceRepo,
		midtransRepo:   midtransRepo,
		midtransClient: midtransClient,
		bookingRepo:    bookingRepo,
		tenantRepo:     tenantRepo,
		storageService: storageService,
	}
}

// GetPayment retrieves a payment by ID
func (uc *paymentUseCase) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return uc.paymentRepo.GetByID(ctx, paymentID)
}

// GetPayments retrieves payments with filtering
func (uc *paymentUseCase) GetPayments(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Payment, int, error) {
	filter := make(map[string]interface{})

	if status != "" {
		filter["status"] = status
	}

	if startDate != nil {
		filter["start_date"] = startDate
	}

	if endDate != nil {
		filter["end_date"] = endDate
	}

	return uc.paymentRepo.GetAll(ctx, filter, page, limit)
}

// GetTenantPayments retrieves payments for a specific tenant
func (uc *paymentUseCase) GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error) {
	return uc.paymentRepo.GetByTenantID(ctx, tenantID, status, page, limit)
}

// GenerateInvoiceWithMidtrans creates an invoice and optionally generates a Midtrans snap token
func (uc *paymentUseCase) GenerateInvoiceWithMidtrans(ctx context.Context, bookingID, tenantID int, dueDate time.Time, notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error) {
	// Get tenant details
	tenant, err := uc.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Calculate total amount from items
	var totalAmount float64
	for _, item := range items {
		totalAmount += item.Total
	}

	// Check if an invoice already exists for this booking
	existingInvoices, err := uc.invoiceRepo.GetInvoicesByBookingID(ctx, bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to check existing invoices: %w", err)
	}

	var invoice *entity.Invoice
	var isNewInvoice bool

	if len(existingInvoices) > 0 {
		// Use the first unpaid invoice or the first one if all are paid
		for _, existingInvoice := range existingInvoices {
			if existingInvoice.Status == entity.InvoiceUnpaid || existingInvoice.Status == entity.InvoicePartiallyPaid {
				invoice = existingInvoice
				break
			}
		}

		// If no unpaid invoice found, use the first one
		if invoice == nil {
			invoice = existingInvoices[0]
		}

		// Update the existing invoice with new details
		invoice.TotalAmount = totalAmount
		invoice.DueDate = dueDate
		invoice.Notes = notes
		invoice.UpdatedAt = time.Now()

		// Set payment method based on enableMidtrans flag
		if enableMidtrans {
			invoice.PaymentMethod = "midtrans"
		} else {
			invoice.PaymentMethod = "manual"
		}

		// Update the invoice in database
		err = uc.invoiceRepo.Update(ctx, invoice)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to update existing invoice: %w", err)
		}

		isNewInvoice = false
	} else {
		// Generate invoice number
		invoiceNumber := fmt.Sprintf("INV-%s-%d", time.Now().Format("20060102"), bookingID)
		// Create new invoice
		invoice = &entity.Invoice{
			BookingID:     bookingID,
			TenantID:      tenantID,
			InvoiceNumber: invoiceNumber,
			TotalAmount:   totalAmount,
			Status:        entity.InvoiceUnpaid,
			IssueDate:     time.Now(),
			DueDate:       dueDate,
			Notes:         notes,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		// Set payment method based on enableMidtrans flag
		if enableMidtrans {
			invoice.PaymentMethod = "midtrans"
		} else {
			invoice.PaymentMethod = "manual"
		}

		// Save invoice to database
		err = uc.invoiceRepo.Create(ctx, invoice)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create invoice: %w", err)
		}

		isNewInvoice = true
	}
	// Save invoice items only for new invoices
	if isNewInvoice {
		for i := range items {
			items[i].InvoiceID = invoice.ID
			err = uc.invoiceRepo.AddInvoiceItem(ctx, &items[i])
			if err != nil {
				return nil, nil, fmt.Errorf("failed to add invoice item: %w", err)
			}
		}
	}

	// If Midtrans integration is not enabled, return invoice only
	if !enableMidtrans {
		return invoice, nil, nil
	}

	// Prepare Midtrans items for payment
	midtransItems := make([]midtrans.Item, 0, len(items))
	for _, item := range items {
		midtransItems = append(midtransItems, midtrans.Item{
			ID:       fmt.Sprintf("ITEM-%d", item.ID),
			Name:     item.Description,
			Price:    item.UnitPrice,
			Quantity: uint(item.Quantity),
		})
	}
	// Create Midtrans order
	orderID := fmt.Sprintf("ORDER-%d-%s", invoice.ID, uuid.New().String()[:8])
	// Prepare customer details from tenant data
	customerDetails := midtrans.CustomerDetails{
		FirstName: tenant.Name,
		Email:     tenant.Email,
		Phone:     tenant.Phone,
		Address:   tenant.Address,
	}
	// Generate Midtrans snap token
	token, redirectURL, err := uc.midtransClient.GenerateSnapToken(
		orderID,
		totalAmount,
		invoice.InvoiceNumber,
		customerDetails,
		midtransItems,
	)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to generate Midtrans token: %w", err)
	}

	// Update invoice with Midtrans payment ID
	invoice.MidtransPaymentID = orderID
	invoice.UpdatedAt = time.Now()

	// Update the invoice in database with Midtrans payment ID
	err = uc.invoiceRepo.Update(ctx, invoice)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to update invoice with Midtrans payment ID: %w", err)
	}

	// Save snap token to database
	midtransToken := &entity.MidtransToken{
		BookingID:   bookingID,
		InvoiceID:   invoice.ID,
		Token:       token,
		RedirectURL: redirectURL,
		ExpiryTime:  time.Now().Add(24 * time.Hour),
		IsUsed:      false,
		CreatedAt:   time.Now(),
	}

	// Save token to database
	err = uc.midtransRepo.SaveMidtransToken(ctx, midtransToken)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to save Midtrans token: %w", err)
	}

	return invoice, midtransToken, nil
}

// CreateManualPayment creates a manual payment with proof upload
func (uc *paymentUseCase) CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error) {
	// Validate required fields
	if params.BookingID <= 0 || params.TenantID <= 0 || params.InvoiceID <= 0 || params.Amount <= 0 {
		return nil, nil, fmt.Errorf("invalid payment parameters: missing required fields")
	}

	// Check if invoice exists and is unpaid
	invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, params.InvoiceID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	if invoice.Status == entity.InvoicePaid {
		return nil, nil, fmt.Errorf("invoice is already paid")
	}

	// Create payment record
	payment := &entity.Payment{
		BookingID:      params.BookingID,
		TenantID:       params.TenantID,
		InvoiceID:      params.InvoiceID,
		Amount:         params.Amount,
		Status:         entity.PaymentPending,
		PaymentMethod:  entity.PaymentMethodManual,
		PaymentChannel: params.PaymentChannel,
		Notes:          params.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment to database
	err = uc.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create payment: %w", err)
	}
	// Handle file upload if provided
	var proof *entity.PaymentProof
	if len(params.Content) > 0 {
		// Create payment proof record
		proof = &entity.PaymentProof{
			PaymentID:         payment.ID,
			FileName:          params.FileName,
			FileType:          params.FileType,
			BankName:          params.BankName,
			AccountNumber:     params.AccountNumber,
			AccountHolderName: params.AccountHolderName,
			TransferDate:      &params.TransferDate,
			Notes:             params.Notes,
			UploadedAt:        time.Now(),
			ContentEncoding:   params.ContentEncoding,
		}

		// Process file content (decode if needed)
		imageContent := params.Content

		// Save file to storage
		storagePath := fmt.Sprintf("payment_proofs/%d/%s", payment.ID, params.FileName)
		fileURL, err := uc.storageService.SaveFile(ctx, imageContent, storagePath)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to save payment proof image: %w", err)
		}
		proof.FileURL = fileURL

		// Generate and save thumbnail
		thumbnailContent, err := uc.storageService.GenerateThumbnail(ctx, imageContent, 200)
		if err == nil && thumbnailContent != nil {
			thumbnailPath := fmt.Sprintf("payment_proofs/%d/thumbnails/%s", payment.ID, params.FileName)
			thumbnailURL, err := uc.storageService.SaveFile(ctx, thumbnailContent, thumbnailPath)
			if err == nil {
				proof.ThumbnailURL = thumbnailURL
			}
		}

		// Save proof to database
		err = uc.paymentRepo.SavePaymentProof(ctx, proof)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to save payment proof: %w", err)
		}
	}

	return payment, proof, nil
}

// VerifyManualPayment verifies a manual payment and updates related invoice status
func (uc *paymentUseCase) VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifiedByUserID int, notes string) (*entity.Payment, *entity.Invoice, error) {
	// Get payment
	payment, err := uc.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Make sure payment is in pending status
	if payment.Status != entity.PaymentPending {
		return nil, nil, fmt.Errorf("payment is not in pending status")
	}

	// Update payment status
	now := time.Now()
	if approved {
		payment.Status = entity.PaymentVerified
		payment.PaymentDate = &now
	} else {
		payment.Status = entity.PaymentFailed
	}

	payment.VerifiedBy = verifiedByUserID
	payment.VerifiedAt = &now
	payment.Notes = notes
	payment.UpdatedAt = now

	// Update payment in database
	err = uc.paymentRepo.Update(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update payment: %w", err)
	}

	// If payment is approved, update invoice status
	var invoice *entity.Invoice
	if approved && payment.InvoiceID > 0 {
		// Get invoice
		invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Calculate total verified payments for this invoice
		totalVerified, err := uc.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to calculate verified payments: %w", err)
		}

		// Update invoice status based on payment amount
		if totalVerified >= invoice.TotalAmount {
			invoice.Status = entity.InvoicePaid
			invoice.PaidDate = &now
		} else if totalVerified > 0 {
			invoice.Status = entity.InvoicePartiallyPaid
		}

		invoice.UpdatedAt = now

		// Update invoice in database
		err = uc.invoiceRepo.Update(ctx, invoice)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
		}
	}

	// Synchronize booking status
	err = uc.synchronizeBookingStatus(ctx, payment)
	if err != nil {
		// Log error but don't fail the verification
		fmt.Printf("Warning: Failed to synchronize booking status: %v\n", err)
	}

	return payment, invoice, nil
}

// GetInvoice retrieves an invoice by ID
func (uc *paymentUseCase) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	return uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
}

// GetInvoices retrieves invoices with filtering
func (uc *paymentUseCase) GetInvoices(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Invoice, int, error) {
	filter := make(map[string]interface{})

	if status != "" {
		filter["status"] = status
	}

	if startDate != nil {
		filter["start_date"] = startDate
	}

	if endDate != nil {
		filter["end_date"] = endDate
	}

	return uc.invoiceRepo.GetAllInvoices(ctx, filter, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (uc *paymentUseCase) GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error) {
	return uc.invoiceRepo.GetInvoicesByTenantID(ctx, tenantID, status, page, limit)
}

// HandleMidtransCallback processes Midtrans payment notification
func (uc *paymentUseCase) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	// Log the transaction
	err := uc.midtransRepo.LogMidtransTransaction(
		ctx,
		callback.OrderID,
		callback.TransactionID,
		callback.StatusCode,
		callback.TransactionStatus,
		callback.PaymentType,
		callback.GrossAmount,
		callback.RawNotification,
	)
	if err != nil {
		// Log error but continue processing
		fmt.Printf("failed to log midtrans transaction: %v\n", err)
	}

	// Extract order ID from the callback data
	orderID := callback.OrderID
	if orderID == "" {
		return nil, nil, fmt.Errorf("invalid callback: missing order ID")
	}

	// Find existing payment by transaction ID or create new payment
	payment, err := uc.paymentRepo.GetByTransactionID(ctx, callback.TransactionID)
	if err != nil {
		// Payment doesn't exist, extract invoice ID from order ID
		// Format: ORDER-{invoiceID}-{random}
		var invoiceID int
		_, err := fmt.Sscanf(orderID, "ORDER-%d-", &invoiceID)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid order ID format: %w", err)
		}

		// Get invoice
		invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Create new payment record
		payment = &entity.Payment{
			BookingID:      invoice.BookingID,
			TenantID:       invoice.TenantID,
			InvoiceID:      invoiceID,
			Amount:         callback.GrossAmount,
			Status:         mapMidtransStatus(callback.TransactionStatus),
			PaymentMethod:  entity.PaymentMethodMidtrans,
			PaymentChannel: callback.PaymentType,
			TransactionID:  callback.TransactionID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if callback.TransactionStatus == "capture" || callback.TransactionStatus == "settlement" {
			now := time.Now()
			payment.PaymentDate = &now
		}

		// Save payment to database
		err = uc.paymentRepo.Create(ctx, payment)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create payment from callback: %w", err)
		}
	} else {
		// Payment exists, update its status
		payment.Status = mapMidtransStatus(callback.TransactionStatus)
		payment.UpdatedAt = time.Now()

		if callback.TransactionStatus == "capture" || callback.TransactionStatus == "settlement" {
			now := time.Now()
			payment.PaymentDate = &now
		}

		// Update payment in database
		err = uc.paymentRepo.Update(ctx, payment)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to update payment from callback: %w", err)
		}
	}

	// If payment is verified, update invoice status
	var invoice *entity.Invoice
	if payment.Status == entity.PaymentVerified && payment.InvoiceID > 0 {
		invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Calculate total verified payments for this invoice
		totalVerified, err := uc.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to calculate verified payments: %w", err)
		}

		// Update invoice status based on payment amount
		now := time.Now()
		if totalVerified >= invoice.TotalAmount {
			invoice.Status = entity.InvoicePaid
			invoice.PaidDate = &now
		} else if totalVerified > 0 {
			invoice.Status = entity.InvoicePartiallyPaid
		}

		invoice.UpdatedAt = now

		// Update invoice in database
		err = uc.invoiceRepo.Update(ctx, invoice)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
		}
	}

	// Synchronize booking status
	err = uc.synchronizeBookingStatus(ctx, payment)
	if err != nil {
		// Log error but don't fail the callback handling
		fmt.Printf("Warning: Failed to synchronize booking status: %v\n", err)
	}

	return payment, invoice, nil
}

// Map Midtrans transaction status to payment status
func mapMidtransStatus(transactionStatus string) entity.PaymentStatus {
	switch transactionStatus {
	case "capture", "settlement":
		return entity.PaymentVerified
	case "pending":
		return entity.PaymentPending
	case "deny", "cancel":
		return entity.PaymentFailed
	case "expire":
		return entity.PaymentExpired
	case "refund":
		return entity.PaymentRefunded
	default:
		return entity.PaymentPending
	}
}

// synchronizeBookingStatus ensures booking status is updated after payment changes
func (uc *paymentUseCase) synchronizeBookingStatus(ctx context.Context, payment *entity.Payment) error {
	if payment.BookingID <= 0 {
		return nil // No booking to synchronize
	}

	// Calculate total payments for this booking
	totalAmount := 0.0
	verifiedAmount := 0.0

	payments, err := uc.paymentRepo.GetByBookingID(ctx, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking payments: %w", err)
	}

	// Get the invoices for this booking
	invoices, err := uc.invoiceRepo.GetInvoicesByBookingID(ctx, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking invoices: %w", err)
	}

	// Calculate total invoice amount
	for _, invoice := range invoices {
		totalAmount += invoice.TotalAmount
	}

	// Calculate verified payment amount
	for _, p := range payments {
		if p.Status == entity.PaymentVerified {
			verifiedAmount += p.Amount
		}
	}

	// Get the booking to update status
	booking, err := uc.bookingRepo.GetByID(ctx, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}

	// Determine payment status
	paymentStatus := "unpaid"
	if verifiedAmount >= totalAmount {
		paymentStatus = "paid"
	} else if verifiedAmount > 0 {
		paymentStatus = "partially_paid"
	}

	// Update booking payment status
	if booking.PaymentStatus != paymentStatus {
		booking.PaymentStatus = paymentStatus

		// If payment is completed and booking was pending, update booking status
		if paymentStatus == "paid" && booking.Status == entity.BookingStatusPending {
			booking.Status = entity.BookingStatusApproved
		}

		err = uc.bookingRepo.Update(ctx, booking)
		if err != nil {
			return fmt.Errorf("failed to update booking status: %w", err)
		}
	}

	return nil
}

// CreateMidtransPayment creates a payment using Midtrans with enhanced validation and error handling
func (uc *paymentUseCase) CreateMidtransPayment(ctx context.Context, req CreateMidtransPaymentRequest) (*entity.Payment, error) {
	// 1. Validate request
	if err := uc.validateMidtransPaymentRequest(ctx, req); err != nil {
		return nil, err
	}

	// 2. Check for duplicate payment
	existingPayment, err := uc.checkDuplicateMidtransPayment(ctx, req)
	if err != nil {
		return nil, err
	}
	if existingPayment != nil {
		return existingPayment, nil
	}

	// 3. Generate unique transaction ID
	transactionID := uc.generateTransactionID(req.BookingID, req.InvoiceID)

	// 4. Create payment record with proper defaults
	payment := &entity.Payment{
		BookingID:      req.BookingID,
		TenantID:       req.TenantID,
		InvoiceID:      req.InvoiceID,
		Amount:         req.Amount,
		Status:         entity.PaymentPending,
		PaymentMethod:  entity.PaymentMethodMidtrans,
		PaymentChannel: uc.getPaymentChannel(req.PaymentChannel),
		TransactionID:  transactionID,
		Notes:          uc.getPaymentNotes(req),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 5. Save payment to database first
	if err := uc.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to create payment record: %w", err)
	}

	// 6. Create Midtrans transaction
	midtransResp, err := uc.createMidtransTransaction(ctx, payment, req)
	if err != nil {
		// Update payment status to failed
		payment.Status = entity.PaymentFailed
		payment.Notes = fmt.Sprintf("Midtrans creation failed: %s", err.Error())
		payment.UpdatedAt = time.Now()

		if updateErr := uc.paymentRepo.Update(ctx, payment); updateErr != nil {
			return nil, fmt.Errorf("failed to update payment after Midtrans error: %w", updateErr)
		}

		return payment, fmt.Errorf("midtrans transaction creation failed: %w", err)
	}

	// 7. Update payment with Midtrans response
	payment.PaymentURL = midtransResp.RedirectURL
	if midtransResp.Token != "" {
		payment.MidtransToken = midtransResp.Token
	}
	if midtransResp.RedirectURL != "" {
		payment.RedirectURL = midtransResp.RedirectURL
	}
	payment.UpdatedAt = time.Now()

	if err := uc.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment with Midtrans data: %w", err)
	}

	// 8. Save Midtrans transaction log
	if err := uc.saveMidtransTransactionLog(ctx, payment, midtransResp); err != nil {
		// Log error but don't fail the entire process
		fmt.Printf("Failed to save Midtrans transaction log: %v\n", err)
	}

	fmt.Printf("Successfully created Midtrans payment %d for booking %d\n", payment.ID, req.BookingID)
	return payment, nil
}

// validateMidtransPaymentRequest validates the payment request
func (uc *paymentUseCase) validateMidtransPaymentRequest(ctx context.Context, req CreateMidtransPaymentRequest) error {
	if req.Amount <= 0 {
		return fmt.Errorf("invalid amount: amount must be greater than 0")
	}

	if req.BookingID <= 0 {
		return fmt.Errorf("invalid booking ID: booking ID must be provided")
	}

	// Check if booking exists and is valid for payment
	booking, err := uc.bookingRepo.GetByID(ctx, req.BookingID)
	if err != nil {
		return fmt.Errorf("booking not found: booking %d does not exist", req.BookingID)
	}

	if booking.Status != "confirmed" && booking.Status != "approved" {
		return fmt.Errorf("invalid booking status: booking must be confirmed/approved before payment, current status: %s", booking.Status)
	}

	// Validate tenant
	if req.TenantID <= 0 {
		return fmt.Errorf("invalid tenant ID: tenant ID must be provided")
	}

	return nil
}

// checkDuplicateMidtransPayment checks for existing payment for the same booking
func (uc *paymentUseCase) checkDuplicateMidtransPayment(ctx context.Context, req CreateMidtransPaymentRequest) (*entity.Payment, error) {
	payments, err := uc.paymentRepo.GetByBookingID(ctx, req.BookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to check for duplicate payments: %w", err)
	}

	for _, payment := range payments {
		if payment.Status == entity.PaymentPending || payment.Status == entity.PaymentVerified {
			return &payment, nil
		}
	}

	return nil, nil
}

// generateTransactionID generates a unique transaction ID
func (uc *paymentUseCase) generateTransactionID(bookingID, invoiceID int) string {
	timestamp := time.Now().Unix()
	if invoiceID > 0 {
		return fmt.Sprintf("ORDER-%d-%d-%d", invoiceID, bookingID, timestamp)
	}
	return fmt.Sprintf("ORDER-0-%d-%d", bookingID, timestamp)
}

// getPaymentChannel returns appropriate payment channel
func (uc *paymentUseCase) getPaymentChannel(channel string) string {
	if channel != "" {
		return channel
	}
	return "midtrans_gateway"
}

// getPaymentNotes generates appropriate payment notes
func (uc *paymentUseCase) getPaymentNotes(req CreateMidtransPaymentRequest) string {
	if req.Notes != "" {
		return req.Notes
	}
	return fmt.Sprintf("Midtrans payment for booking %d", req.BookingID)
}

// MidtransResponse represents response from Midtrans API
type MidtransResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// createMidtransTransaction creates Midtrans transaction
func (uc *paymentUseCase) createMidtransTransaction(ctx context.Context, payment *entity.Payment, req CreateMidtransPaymentRequest) (*MidtransResponse, error) {
	// Create Midtrans order
	orderID := payment.TransactionID

	// Prepare customer details
	customerDetails := midtrans.CustomerDetails{
		FirstName: req.CustomerDetails.FirstName,
		LastName:  req.CustomerDetails.LastName,
		Email:     req.CustomerDetails.Email,
		Phone:     req.CustomerDetails.Phone,
		Address:   req.CustomerDetails.Address,
	}

	// Prepare invoice items (simplified)
	var items []midtrans.Item
	if req.InvoiceID > 0 {
		invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, req.InvoiceID)
		if err == nil {
			items = append(items, midtrans.Item{
				ID:       fmt.Sprintf("INV-%d", invoice.ID),
				Name:     fmt.Sprintf("Invoice %s", invoice.InvoiceNumber),
				Price:    payment.Amount,
				Quantity: 1,
			})
		}
	}

	if len(items) == 0 {
		items = append(items, midtrans.Item{
			ID:       fmt.Sprintf("BOOKING-%d", payment.BookingID),
			Name:     fmt.Sprintf("Room Booking %d", payment.BookingID),
			Price:    payment.Amount,
			Quantity: 1,
		})
	}

	// Generate Midtrans snap token
	token, redirectURL, err := uc.midtransClient.GenerateSnapToken(
		orderID,
		payment.Amount,
		fmt.Sprintf("Payment for booking %d", payment.BookingID),
		customerDetails,
		items,
	)
	if err != nil {
		return nil, err
	}

	return &MidtransResponse{
		Token:       token,
		RedirectURL: redirectURL,
	}, nil
}

// saveMidtransTransactionLog saves Midtrans transaction log
func (uc *paymentUseCase) saveMidtransTransactionLog(ctx context.Context, payment *entity.Payment, resp *MidtransResponse) error {
	// Use existing MidtransRepository LogMidtransTransaction method
	return uc.midtransRepo.LogMidtransTransaction(
		ctx,
		payment.TransactionID,
		payment.TransactionID, // Use same ID for now
		"201",                 // Status code for created
		"pending",             // Initial status
		"snap",                // Payment type
		payment.Amount,
		fmt.Sprintf(`{"token":"%s","redirect_url":"%s"}`, resp.Token, resp.RedirectURL),
	)
}
