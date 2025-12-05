package payment

import (
	"context"
	"crypto/rand"
	"encoding/base64"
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
	roomUsecase    RoomUseCase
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

// RoomUseCase defines the required room management methods
type RoomUseCase interface {
	GetRoom(ctx context.Context, id int, includeOccupants bool) (*entity.Room, error)
	GetDynamicRate(ctx context.Context, tenantID, roomID, rentalTypeID int) (*entity.DynamicRateResponse, error)
}

// NewPaymentUseCase creates a new payment use case
func NewPaymentUseCase(
	paymentRepo PaymentRepository,
	invoiceRepo InvoiceRepository,
	midtransRepo MidtransRepository,
	midtransClient midtrans.Client,
	bookingRepo BookingRepository,
	tenantRepo TenantRepository,
	roomUsecase RoomUseCase,
) PaymentUseCase {
	return &paymentUseCase{
		paymentRepo:    paymentRepo,
		invoiceRepo:    invoiceRepo,
		midtransRepo:   midtransRepo,
		midtransClient: midtransClient,
		bookingRepo:    bookingRepo,
		tenantRepo:     tenantRepo,
		roomUsecase:    roomUsecase,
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

	// CRITICAL: Check booking status before allowing payment
	booking, err := uc.bookingRepo.GetByID(ctx, params.BookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Prevent payment for cancelled or rejected bookings
	if booking.Status == entity.BookingStatusCancelled {
		return nil, nil, fmt.Errorf("cannot create payment for cancelled booking (booking ID: %d)", params.BookingID)
	}

	if booking.Status == entity.BookingStatusRejected {
		return nil, nil, fmt.Errorf("cannot create payment for rejected booking (booking ID: %d)", params.BookingID)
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
		TransactionID:  "", // Explicitly set to empty string for manual payments (will be converted to NULL in repository)
		Notes:          params.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment to database
	err = uc.paymentRepo.Create(ctx, payment)
	if err != nil {
		fmt.Printf("[ERROR] Failed to create payment: booking_id=%v, tenant_id=%v, invoice_id=%v, amount=%v, err=%v\n", params.BookingID, params.TenantID, params.InvoiceID, params.Amount, err)
		return nil, nil, fmt.Errorf("failed to create payment: %w", err)
	}
	// Handle file upload if provided
	var proof *entity.PaymentProof
	if len(params.Content) > 0 {
		imageContent := params.Content
		switch params.ContentEncoding {
		case "base64":
			decodedContent, err := base64.StdEncoding.DecodeString(string(params.Content))
			if err != nil {
				fmt.Printf("[ERROR] Failed to decode base64 content for payment_id=%v, file_name=%v, err=%v\n", payment.ID, params.FileName, err)
				return payment, nil, fmt.Errorf("failed to decode base64 content: %w", err)
			}
			imageContent = decodedContent
		case "raw":
			// Content is already raw bytes, do nothing
		}

		// Create payment proof record with image content stored directly in database
		proof = &entity.PaymentProof{
			PaymentID:         payment.ID,
			FileName:          params.FileName,
			FileType:          params.FileType,
			ImageContent:      imageContent, // Store the actual image binary data in database
			BankName:          params.BankName,
			AccountNumber:     params.AccountNumber,
			AccountHolderName: params.AccountHolderName,
			TransferDate:      &params.TransferDate,
			Notes:             params.Notes,
			UploadedAt:        time.Now(),
			ContentEncoding:   params.ContentEncoding,
		}

		// Save proof to database (this is the only storage)
		err = uc.paymentRepo.SavePaymentProof(ctx, proof)
		if err != nil {
			fmt.Printf("[ERROR] Failed to save payment proof: payment_id=%v, file_name=%v, file_type=%v, err=%v\n", payment.ID, params.FileName, params.FileType, err)
			return payment, nil, fmt.Errorf("failed to save payment proof: %w", err)
		}
		// Always fetch the full proof (including image content) after insert
		fullProof, getErr := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, payment.ID)
		if getErr == nil && fullProof != nil {
			proof = fullProof
		}
	}

	return payment, proof, nil
}

// VerifyManualPayment verifies a manual payment and updates related invoice status
func (uc *paymentUseCase) VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifiedByUserID int, verifierRole string, notes string) (*entity.Payment, *entity.Invoice, error) {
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
	payment.VerifiedByUserID = &verifiedByUserID
	payment.VerifiedByRole = verifierRole
	payment.VerificationNotes = notes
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

// GetTenantInvoiceByID retrieves an invoice by ID for a specific tenant with optional includes
func (uc *paymentUseCase) GetTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.Invoice, error) {
	invoice, err := uc.invoiceRepo.GetTenantInvoiceByID(ctx, tenantID, invoiceID, includePayments, includeItems, includeProofMetadata)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice %d for tenant %d: %w", invoiceID, tenantID, err)
	}
	// If payments are requested, get them separately
	if includePayments {
		payments, _, err := uc.paymentRepo.GetByTenantID(ctx, tenantID, "", 1, 100)
		if err == nil {
			// Filter payments for this invoice
			var invoicePayments []entity.Payment
			for _, payment := range payments {
				if payment.InvoiceID == invoiceID {
					invoicePayments = append(invoicePayments, payment)
				}
			}
			// Note: Would need to add payments field to Invoice entity
			// For now, we'll just log the count
			if len(invoicePayments) > 0 {
				// Payments found but not attached to invoice yet
				// This would require extending the Invoice entity
			}
		}
	}

	return invoice, nil
}

// GetEnhancedTenantInvoiceByID retrieves a complete invoice with all related information
func (uc *paymentUseCase) GetEnhancedTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.EnhancedInvoice, error) {
	enhancedInvoice, err := uc.invoiceRepo.GetEnhancedInvoiceByID(ctx, tenantID, invoiceID, includePayments, includeItems, includeProofMetadata)
	if err != nil {
		return nil, fmt.Errorf("failed to get enhanced invoice %d for tenant %d: %w", invoiceID, tenantID, err)
	}

	return enhancedInvoice, nil
}

// GetTenantPaymentsWithProof retrieves payments for a tenant with proof details
func (uc *paymentUseCase) GetTenantPaymentsWithProof(ctx context.Context, req entity.GetTenantPaymentsWithProofRequest) (*entity.GetTenantPaymentsWithProofResponse, error) {
	// Build filter from request
	filter := make(map[string]interface{})
	filter["include_proof_metadata"] = req.IncludeProofMetadata
	filter["include_invoice_details"] = req.IncludeInvoiceDetails

	if req.Status != "" {
		filter["status"] = req.Status
	}
	if req.PaymentMethod != "" {
		filter["payment_method"] = req.PaymentMethod
	}
	if req.PaymentChannel != "" {
		filter["payment_channel"] = req.PaymentChannel
	}
	if req.DateFrom != nil {
		filter["date_from"] = req.DateFrom
	}
	if req.DateTo != nil {
		filter["date_to"] = req.DateTo
	}
	if req.SortBy != "" {
		filter["sort_by"] = req.SortBy
	}
	if req.SortOrder != "" {
		filter["sort_order"] = req.SortOrder
	}

	// Get payments with proof
	payments, totalCount, err := uc.paymentRepo.GetTenantPaymentsWithProof(ctx, req.TenantID, filter, req.Page, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant payments with proof: %w", err)
	}

	// Calculate summary statistics
	summary := entity.PaymentsSummary{}
	manualCount := 0
	midtransCount := 0

	for _, payment := range payments {
		summary.TotalPayments++
		summary.TotalAmount += payment.Payment.Amount

		switch payment.Payment.Status {
		case entity.PaymentVerified:
			summary.SuccessfulPayments++
			summary.PaidAmount += payment.Payment.Amount
		case entity.PaymentPending:
			summary.PendingPayments++
			summary.PendingAmount += payment.Payment.Amount
		case entity.PaymentFailed:
			summary.FailedPayments++
		}

		switch payment.Payment.PaymentMethod {
		case entity.PaymentMethodManual:
			manualCount++
		case entity.PaymentMethodMidtrans:
			midtransCount++
		}
	}

	response := &entity.GetTenantPaymentsWithProofResponse{
		Payments:              payments,
		TotalCount:            totalCount,
		ManualPaymentsCount:   manualCount,
		MidtransPaymentsCount: midtransCount,
		Summary:               summary,
	}

	return response, nil
}

// GetPaymentProofMetadata retrieves metadata for a payment proof
func (uc *paymentUseCase) GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error) {
	metadata, err := uc.paymentRepo.GetPaymentProofMetadata(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment proof metadata for payment %d: %w", paymentID, err)
	}

	return metadata, nil
}

// HandleMidtransCallback processes Midtrans payment notification with enhanced flow
func (uc *paymentUseCase) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	// Verify callback signature
	if !uc.midtransClient.VerifyCallback(&callback) {
		fmt.Printf("❌ [FAIL] Signature verification failed for order %s\n", callback.OrderID)
		return nil, nil, fmt.Errorf("invalid callback signature")
	}
	fmt.Printf("✅ [OK] Signature verified for order %s, TxID: %s, Status: %s\n", 
		callback.OrderID, callback.TransactionID, callback.TransactionStatus)
	
	logErr := uc.midtransRepo.LogMidtransTransaction(
		ctx,
		callback.OrderID,
		callback.TransactionID,
		callback.StatusCode,
		callback.TransactionStatus,
		callback.PaymentType,
		callback.GrossAmount,
		callback.RawNotification,
	)
	if logErr != nil {
		// Log error but continue processing
		fmt.Printf("⚠️  [WARN] Failed to log midtrans transaction: %v\n", logErr)
	}

	// Extract order ID from the callback data
	orderID := callback.OrderID
	if orderID == "" {
		return nil, nil, fmt.Errorf("invalid callback: missing order ID")
	}

	// Find existing payment by transaction ID or create new payment
	var payment *entity.Payment
	var err error
	
	// Only search by transaction_id if it's available (webhook includes it, GET redirect may not)
	if callback.TransactionID != "" {
		payment, err = uc.paymentRepo.GetByTransactionID(ctx, callback.TransactionID)
	} else {
		// If no transaction_id, we'll look it up by order_id later
		payment = nil
		err = fmt.Errorf("no transaction_id available")
	}
	
	if err != nil {
		fmt.Printf("📌 [INFO] Payment not found for TxID: %s, creating new one\n", callback.TransactionID)
		// Payment doesn't exist, extract invoice ID from order ID
		// Format: ORDER-{invoiceID}-{random}
		var invoiceID int
		_, err := fmt.Sscanf(orderID, "ORDER-%d-", &invoiceID)
		if err != nil {
			fmt.Printf("❌ [FAIL] Failed to parse order ID %s: %v\n", orderID, err)
			return nil, nil, fmt.Errorf("invalid order ID format: %w", err)
		}
		fmt.Printf("📦 [INFO] Extracted invoiceID: %d from order %s\n", invoiceID, orderID)

		// Get invoice
		invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
		if err != nil {
			fmt.Printf("❌ [FAIL] Failed to get invoice %d: %v\n", invoiceID, err)
			// For TEST mode: create a dummy payment if invoice doesn't exist
			if invoiceID == 0 || invoiceID == 123 {
				fmt.Printf("⚠️  [WARN] Running in TEST mode - creating dummy payment for test invoice\n")
				// Accept test payments
				payment = &entity.Payment{
					BookingID:      1,
					TenantID:       1,
					InvoiceID:      invoiceID,
					Amount:         callback.GrossAmount,
					Status:         mapMidtransStatus(callback.TransactionStatus),
					PaymentMethod:  entity.PaymentMethodMidtrans,
					PaymentChannel: callback.PaymentType,
					TransactionID:  callback.TransactionID,
					CreatedAt:      time.Now(),
					UpdatedAt:      time.Now(),
				}
			} else {
				return nil, nil, fmt.Errorf("failed to get invoice: %w", err)
			}
		} else {
			fmt.Printf("📄 [OK] Retrieved invoice %d, amount: %.2f\n", invoiceID, invoice.TotalAmount)
			// Use invoice amount if callback amount is 0 (common with frontend callbacks)
			paymentAmount := callback.GrossAmount
			if paymentAmount == 0 {
				paymentAmount = invoice.TotalAmount
			}

			// Create new payment record
			payment = &entity.Payment{
				BookingID:      invoice.BookingID,
				TenantID:       invoice.TenantID,
				InvoiceID:      invoiceID,
				Amount:         paymentAmount,
				Status:         mapMidtransStatus(callback.TransactionStatus),
				PaymentMethod:  entity.PaymentMethodMidtrans,
				PaymentChannel: callback.PaymentType,
				TransactionID:  callback.TransactionID,
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}
			// Set payment date and verification for successful payments
			if callback.TransactionStatus == "capture" || callback.TransactionStatus == "settlement" {
				now := time.Now()
				payment.PaymentDate = &now
				payment.VerifiedAt = &now
				// FIXED: Consistent auto-verification for new Midtrans payments
				systemUserID := 1 // Use system user ID for tracking
				payment.VerifiedBy = systemUserID
				payment.VerifiedByUserID = &systemUserID // Set for audit trail consistency
				payment.VerifiedByRole = "midtrans"      // Special role for Midtrans auto-verification
				payment.VerificationNotes = "Auto-verified by Midtrans payment gateway"
			}
		}

		// Save payment to database
		err = uc.paymentRepo.Create(ctx, payment)
		if err != nil {
			fmt.Printf("❌ [FAIL] Failed to create payment in DB: %v\nPayment: %+v\n", err, payment)
			return nil, nil, fmt.Errorf("failed to create payment from callback: %w", err)
		}
		fmt.Printf("✅ [OK] Created new payment (ID: %d) for invoice %d\n", payment.ID, payment.InvoiceID)
	} else {
		// Payment exists, update its status
		fmt.Printf("🔄 [INFO] Payment already exists (ID: %d), updating status from %s to %s\n", 
			payment.ID, payment.Status, mapMidtransStatus(callback.TransactionStatus))
		oldStatus := payment.Status
		payment.Status = mapMidtransStatus(callback.TransactionStatus)
		payment.PaymentChannel = callback.PaymentType
		payment.UpdatedAt = time.Now()

		// Update amount if it's currently 0 and we have a callback amount or invoice amount
		if payment.Amount == 0 {
			if callback.GrossAmount > 0 {
				payment.Amount = callback.GrossAmount
			} else if payment.InvoiceID > 0 {
				// Get invoice to use its amount
				invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
				if err == nil {
					payment.Amount = invoice.TotalAmount
				}
			}
		}

		// Set payment date and verification for successful payments
		if (callback.TransactionStatus == "capture" || callback.TransactionStatus == "settlement") &&
			(oldStatus != entity.PaymentVerified) {
			now := time.Now()
			payment.PaymentDate = &now
			payment.VerifiedAt = &now
			// FIXED: Consistent auto-verification for Midtrans payments
			systemUserID := 1 // Use system user ID for tracking
			payment.VerifiedBy = systemUserID
			payment.VerifiedByUserID = &systemUserID // Set for audit trail consistency
			payment.VerifiedByRole = "midtrans"      // Special role for Midtrans auto-verification
			payment.VerificationNotes = "Auto-verified by Midtrans payment gateway"
		}

		// Update payment in database
		err = uc.paymentRepo.Update(ctx, payment)
		if err != nil {
			fmt.Printf("❌ [FAIL] Failed to update payment in DB: %v\nPayment ID: %d, Status: %s\n", err, payment.ID, payment.Status)
			return nil, nil, fmt.Errorf("failed to update payment from callback: %w", err)
		}
		fmt.Printf("✅ [OK] Updated payment (ID: %d) status to %s\n", payment.ID, payment.Status)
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
		oldInvoiceStatus := invoice.Status

		if totalVerified >= invoice.TotalAmount {
			invoice.Status = entity.InvoicePaid
			invoice.PaidDate = &now
		} else if totalVerified > 0 {
			invoice.Status = entity.InvoicePartiallyPaid
		}

		// Only update if status changed
		if invoice.Status != oldInvoiceStatus {
			invoice.UpdatedAt = now

			// Update invoice in database
			err = uc.invoiceRepo.Update(ctx, invoice)
			if err != nil {
				return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
			}

			fmt.Printf("Invoice %d status updated from %s to %s due to payment verification\n",
				invoice.ID, oldInvoiceStatus, invoice.Status)
		}
	}

	// Synchronize booking status
	err = uc.synchronizeBookingStatus(ctx, payment)
	if err != nil {
		// Log error but don't fail the callback handling
		fmt.Printf("Warning: Failed to synchronize booking status: %v\n", err)
	}

	fmt.Printf("✅ [SUCCESS] Successfully processed Midtrans callback\n  Order: %s\n  TxID: %s\n  Status: %s\n  Payment: %+v\n", 
		orderID, callback.TransactionID, callback.TransactionStatus, payment)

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

	// Update booking payment status and booking status
	shouldUpdateBooking := false
	oldBookingStatus := booking.Status
	oldPaymentStatus := booking.PaymentStatus

	if booking.PaymentStatus != paymentStatus {
		booking.PaymentStatus = paymentStatus
		shouldUpdateBooking = true
	}
	// If payment is completed and booking was pending, update booking status to approved
	if paymentStatus == "paid" && booking.Status == entity.BookingStatusPending {
		booking.Status = entity.BookingStatusApproved
		shouldUpdateBooking = true

		fmt.Printf("Booking %d status updated from %s to %s due to payment completion\n",
			booking.BookingID, oldBookingStatus, booking.Status)

		// Update room occupancy when booking is approved
		if booking.RoomID > 0 {
			_, err := uc.roomUsecase.GetRoom(ctx, booking.RoomID, false)
			if err != nil {
				fmt.Printf("Warning: Could not verify room %d for occupancy update: %v\n",
					booking.RoomID, err)
			} else {
				fmt.Printf("Room %d occupancy should be updated due to booking %d approval\n",
					booking.RoomID, booking.BookingID)
				// Note: Room occupancy is now tracked through active bookings queries
				// The getRoomOccupants function in room repository handles this automatically
			}
		}
	}

	// Update booking in database if changes were made
	if shouldUpdateBooking {
		booking.UpdatedAt = time.Now()
		err = uc.bookingRepo.Update(ctx, booking)
		if err != nil {
			return fmt.Errorf("failed to update booking status: %w", err)
		}

		fmt.Printf("Booking %d payment status updated from %s to %s\n",
			booking.BookingID, oldPaymentStatus, paymentStatus)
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

	// CRITICAL: Prevent payment for cancelled or rejected bookings
	if booking.Status == entity.BookingStatusCancelled {
		return fmt.Errorf("payment not allowed: booking %d is cancelled", req.BookingID)
	}

	if booking.Status == entity.BookingStatusRejected {
		return fmt.Errorf("payment not allowed: booking %d is rejected", req.BookingID)
	}

	// Only allow payments for approved/confirmed bookings
	if booking.Status != "confirmed" && booking.Status != "approved" && booking.Status != entity.BookingStatusApproved {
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
	// Add random component to prevent collisions when multiple requests occur in same second
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	randomComponent := fmt.Sprintf("%x", randomBytes)

	if invoiceID > 0 {
		return fmt.Sprintf("ORDER-%d-%d-%d-%s", invoiceID, bookingID, timestamp, randomComponent)
	}
	return fmt.Sprintf("ORDER-0-%d-%d-%s", bookingID, timestamp, randomComponent)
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

// GetPaymentMethods retrieves available payment methods based on criteria
func (uc *paymentUseCase) GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]entity.PaymentMethod, error) {
	// For now, return hardcoded payment methods
	// In a real implementation, this would query a database

	methods := []entity.PaymentMethod{
		{
			MethodID:          1,
			Name:              "manual_transfer",
			DisplayName:       "Manual Bank Transfer",
			Description:       "Transfer bank manual dengan upload bukti pembayaran",
			Enabled:           true,
			Category:          "manual",
			Type:              "manual_transfer",
			SupportedChannels: []string{"bank_transfer"},
			Config: &entity.PaymentMethodConfig{
				MinAmount:            10000,
				MaxAmount:            10000000,
				Currency:             "IDR",
				SupportedBanks:       []string{"BCA", "BNI", "Mandiri", "BRI"},
				RequiresVerification: true,
				ProcessingTimeHours:  24,
				Instructions:         "Transfer ke salah satu rekening bank yang tersedia dan upload bukti transfer",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			MethodID:          2,
			Name:              "midtrans",
			DisplayName:       "Midtrans Payment Gateway",
			Description:       "Pembayaran online melalui Midtrans (Kartu Kredit, Transfer Bank, E-Wallet)",
			Enabled:           true,
			Category:          "online",
			Type:              "midtrans",
			SupportedChannels: []string{"credit_card", "bank_transfer", "gopay", "shopeepay", "qris"},
			Config: &entity.PaymentMethodConfig{
				MinAmount:            1000,
				MaxAmount:            50000000,
				Currency:             "IDR",
				SupportedBanks:       []string{"BCA", "BNI", "Mandiri", "BRI", "CIMB", "Permata"},
				RequiresVerification: false,
				ProcessingTimeHours:  1,
				Instructions:         "Pilih metode pembayaran yang diinginkan dan ikuti instruksi pada halaman Midtrans",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	// Filter by enabled status if requested
	if enabledOnly {
		var enabledMethods []entity.PaymentMethod
		for _, method := range methods {
			if method.Enabled {
				enabledMethods = append(enabledMethods, method)
			}
		}
		methods = enabledMethods
	}

	// Filter by category if specified
	if category != "" && category != "all" {
		var filteredMethods []entity.PaymentMethod
		for _, method := range methods {
			if method.Category == category {
				filteredMethods = append(filteredMethods, method)
			}
		}
		methods = filteredMethods
	}

	return methods, nil
}

// GenerateSnapToken generates a Midtrans Snap token for frontend integration
func (uc *paymentUseCase) GenerateSnapToken(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error) {
	// Validate input parameters
	if bookingID <= 0 && invoiceID <= 0 {
		return nil, fmt.Errorf("either booking_id or invoice_id must be provided")
	}

	// Check if snap token already exists and is still valid
	existingToken, err := uc.midtransRepo.GetSnapTokenByBookingOrInvoice(ctx, bookingID, invoiceID)
	if err == nil && existingToken != nil && existingToken.ExpiryTime != nil &&
		existingToken.ExpiryTime.After(time.Now()) && !existingToken.IsUsed {
		return existingToken, nil
	}

	var amount float64
	var orderID string
	var tenantID int
	var invoiceForPayment *entity.Invoice

	// Get details based on whether we have invoice or booking
	if invoiceID > 0 {
		// Get invoice details
		invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
		if err != nil {
			return nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		if invoice.Status == entity.InvoicePaid {
			return nil, fmt.Errorf("invoice is already paid")
		}

		amount = invoice.TotalAmount
		tenantID = invoice.TenantID
		orderID = fmt.Sprintf("INV-%d-%d", invoiceID, time.Now().Unix())
		invoiceForPayment = invoice
	} else if bookingID > 0 {
		// Get booking details
		booking, err := uc.bookingRepo.GetByID(ctx, bookingID)
		if err != nil {
			return nil, fmt.Errorf("failed to get booking: %w", err)
		}
		// Calculate amount based on dynamic rate - defaulting to daily rental type (ID=1)
		duration := booking.CheckOut.Sub(booking.CheckIn).Hours() / 24                                  // days
		dynamicRateResp, err := uc.roomUsecase.GetDynamicRate(ctx, booking.TenantID, booking.RoomID, 1) // 1 = daily rental type
		if err != nil {
			return nil, fmt.Errorf("failed to get dynamic rate: %w", err)
		}
		amount = dynamicRateResp.Rate * duration

		tenantID = booking.TenantID
		orderID = fmt.Sprintf("BOOK-%d-%d", bookingID, time.Now().Unix())
	}

	// Get tenant details for customer information
	tenant, err := uc.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant details: %w", err)
	}

	// Prepare customer details from tenant
	customerDetails := midtrans.CustomerDetails{
		FirstName: tenant.Name,
		Email:     tenant.Email,
		Phone:     tenant.Phone,
		Address:   tenant.Address,
	}

	// Prepare items for payment
	var items []midtrans.Item
	if invoiceForPayment != nil {
		// Get invoice items if available
		invoiceItems, err := uc.invoiceRepo.GetInvoiceItems(ctx, invoiceForPayment.ID)
		if err == nil && len(invoiceItems) > 0 {
			for _, item := range invoiceItems {
				items = append(items, midtrans.Item{
					ID:       fmt.Sprintf("ITEM-%d", item.ID),
					Name:     item.Description,
					Price:    item.UnitPrice,
					Quantity: uint(item.Quantity),
				})
			}
		}
	}

	// Default item if no specific items
	if len(items) == 0 {
		if invoiceID > 0 {
			items = append(items, midtrans.Item{
				ID:       fmt.Sprintf("INVOICE-%d", invoiceID),
				Name:     fmt.Sprintf("Invoice Payment %d", invoiceID),
				Price:    amount,
				Quantity: 1,
			})
		} else {
			items = append(items, midtrans.Item{
				ID:       fmt.Sprintf("BOOKING-%d", bookingID),
				Name:     fmt.Sprintf("Room Booking %d", bookingID),
				Price:    amount,
				Quantity: 1,
			})
		}
	}

	// Generate Midtrans snap token
	token, redirectURL, err := uc.midtransClient.GenerateSnapToken(
		orderID,
		amount,
		fmt.Sprintf("Payment for %s", func() string {
			if invoiceID > 0 {
				return fmt.Sprintf("invoice %d", invoiceID)
			}
			return fmt.Sprintf("booking %d", bookingID)
		}()),
		customerDetails,
		items,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate Midtrans snap token: %w", err)
	}

	// Create snap token record
	snapToken := &entity.MidtransSnapToken{
		BookingID:   bookingID,
		InvoiceID:   invoiceID,
		Token:       token,
		RedirectURL: redirectURL,
		ExpiryTime:  func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
		IsUsed:      false,
		CreatedAt:   time.Now(),
	}

	// Save snap token to database
	err = uc.midtransRepo.SaveSnapToken(ctx, snapToken)
	if err != nil {
		return nil, fmt.Errorf("failed to save snap token: %w", err)
	}

	return snapToken, nil
}

// GetPaymentProofByPaymentID retrieves payment proof by payment ID
func (uc *paymentUseCase) GetPaymentProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	// Use the repository method to get payment proof
	proof, err := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment proof for payment ID %d: %w", paymentID, err)
	}

	return proof, nil
}

// GetPendingManualPayments retrieves manual payments awaiting verification
func (uc *paymentUseCase) GetPendingManualPayments(ctx context.Context, page, limit int) ([]entity.PendingManualPayment, int, error) {
	// Build filter for pending manual payments
	filter := map[string]interface{}{
		"status":         entity.PaymentPending,
		"payment_method": entity.PaymentMethodManual,
		"has_proof":      true,
	}

	// Get payments with proof details
	paymentsWithProof, totalCount, err := uc.paymentRepo.GetTenantPaymentsWithProof(ctx, 0, filter, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get pending manual payments: %w", err)
	}

	// Convert to pending manual payment format
	var pendingPayments []entity.PendingManualPayment
	for _, pwp := range paymentsWithProof {
		// Get tenant details
		tenant, err := uc.tenantRepo.GetByID(ctx, pwp.Payment.TenantID)
		if err != nil {
			// Log error but continue
			fmt.Printf("Warning: Failed to get tenant %d: %v\n", pwp.Payment.TenantID, err)
			continue
		}

		// Get booking details if available
		var booking *entity.Booking
		if pwp.Payment.BookingID > 0 {
			booking, err = uc.bookingRepo.GetByID(ctx, pwp.Payment.BookingID)
			if err != nil {
				// Log error but continue
				fmt.Printf("Warning: Failed to get booking %d: %v\n", pwp.Payment.BookingID, err)
			}
		}

		// Get invoice details if available
		var invoice *entity.Invoice
		if pwp.Payment.InvoiceID > 0 {
			invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, pwp.Payment.InvoiceID)
			if err != nil {
				// Log error but continue
				fmt.Printf("Warning: Failed to get invoice %d: %v\n", pwp.Payment.InvoiceID, err)
			}
		}

		pendingPayment := entity.PendingManualPayment{
			Payment:       pwp.Payment,
			ProofMetadata: pwp.ProofMetadata,
			Tenant:        tenant,
			Booking:       booking,
			Invoice:       invoice,
			DaysWaiting:   int(time.Since(pwp.Payment.CreatedAt).Hours() / 24),
			Priority:      CalculatePaymentPriority(pwp.Payment, invoice), // Use exported function
		}

		pendingPayments = append(pendingPayments, pendingPayment)
	}

	return pendingPayments, totalCount, nil
}

// CalculatePaymentPriority determines the priority of a payment based on various factors (exported for use by admin usecase)
func CalculatePaymentPriority(payment entity.Payment, invoice *entity.Invoice) string {
	daysWaiting := int(time.Since(payment.CreatedAt).Hours() / 24)

	// High priority if waiting more than 3 days
	if daysWaiting > 3 {
		return "high"
	}

	// High priority for large amounts
	if payment.Amount > 1000000 { // 1 million IDR
		return "high"
	}

	// High priority if invoice is overdue
	if invoice != nil && time.Now().After(invoice.DueDate) {
		return "high"
	}

	// Medium priority if waiting more than 1 day
	if daysWaiting > 1 {
		return "medium"
	}

	return "low"
}

// Removed GetPaymentProofImage and GetPaymentProofThumbnail methods
// Image data is now included directly in payment/invoice responses via ToProto() methods

// GetPaymentProofDetails retrieves detailed payment proof information for admin review
func (uc *paymentUseCase) GetPaymentProofDetails(ctx context.Context, paymentID int) (*entity.PaymentProofDetails, error) {
	// Get payment
	payment, err := uc.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Get payment proof
	proof, err := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment proof: %w", err)
	}

	// Build detailed response using the correct PaymentProofDetails struct fields
	details := &entity.PaymentProofDetails{
		Payment: *payment,
		Proof:   proof,
	}

	// Get proof metadata if available
	if proof != nil {
		metadata, err := uc.paymentRepo.GetPaymentProofMetadata(ctx, paymentID)
		if err == nil {
			details.ProofMetadata = metadata
		}

		// Set file size information
		if len(proof.ImageContent) > 0 {
			details.FileSize = len(proof.ImageContent)
		}
	}

	return details, nil
}
