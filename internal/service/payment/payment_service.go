package payment

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
	"github.com/google/uuid"
)

type PaymentService struct {
	paymentRepo     paymentRepo.PaymentRepository
	invoiceRepo     paymentRepo.InvoiceRepository
	midtransRepo    paymentRepo.MidtransRepository
	bookingRepo     bookingRepo.BookingRepository
	tenantRepo      tenantRepo.TenantRepository
	midtransClient  midtrans.Client
	storageProvider StorageProvider
}

// StorageProvider handles file storage operations
type StorageProvider interface {
	SaveFile(ctx context.Context, content []byte, path string) (string, error)
	GenerateThumbnail(ctx context.Context, content []byte, maxSize int) ([]byte, error)
	GetFile(ctx context.Context, path string) ([]byte, error)
}

// NewPaymentService creates a new paymentService instance
func NewPaymentService(
	paymentRepo paymentRepo.PaymentRepository,
	invoiceRepo paymentRepo.InvoiceRepository,
	midtransRepo paymentRepo.MidtransRepository,
	bookingRepo bookingRepo.BookingRepository,
	tenantRepo tenantRepo.TenantRepository,
	midtransClient midtrans.Client,
	storageProvider StorageProvider,
) *PaymentService {
	return &PaymentService{
		paymentRepo:     paymentRepo,
		invoiceRepo:     invoiceRepo,
		midtransRepo:    midtransRepo,
		bookingRepo:     bookingRepo,
		tenantRepo:      tenantRepo,
		midtransClient:  midtransClient,
		storageProvider: storageProvider,
	}
}

// GetPayment retrieves a payment by ID
func (s *PaymentService) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return s.paymentRepo.GetByID(ctx, paymentID)
}

// GetPayments retrieves payments with filtering
func (s *PaymentService) GetPayments(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Payment, int, error) {
	filter := map[string]interface{}{}

	if status != "" {
		filter["status"] = status
	}

	if startDate != nil {
		filter["start_date"] = startDate
	}

	if endDate != nil {
		filter["end_date"] = endDate
	}

	return s.paymentRepo.GetAll(ctx, filter, page, limit)
}

// GetTenantPayments retrieves payments for a specific tenant
func (s *PaymentService) GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error) {
	return s.paymentRepo.GetByTenantID(ctx, tenantID, status, page, limit)
}

// GetInvoice retrieves an invoice by ID
func (s *PaymentService) GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	return s.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
}

// GetInvoices retrieves invoices with filtering
func (s *PaymentService) GetInvoices(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Invoice, int, error) {
	filter := map[string]interface{}{}

	if status != "" {
		filter["status"] = status
	}

	if startDate != nil {
		filter["start_date"] = startDate
	}

	if endDate != nil {
		filter["end_date"] = endDate
	}

	return s.invoiceRepo.GetAllInvoices(ctx, filter, page, limit)
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (s *PaymentService) GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error) {
	return s.invoiceRepo.GetInvoicesByTenantID(ctx, tenantID, status, page, limit)
}

// GenerateInvoiceWithMidtrans creates an invoice and optionally generates a Midtrans snap token
func (s *PaymentService) GenerateInvoiceWithMidtrans(ctx context.Context, bookingID int, tenantID int, dueDate time.Time, notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error) {
	// Get booking details (not used, remove unused variable)
	_, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Get tenant details
	tenant, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Calculate total amount from items
	var totalAmount float64
	for _, item := range items {
		totalAmount += item.Total
	}
	// Check if an invoice already exists for this booking
	existingInvoices, err := s.invoiceRepo.GetInvoicesByBookingID(ctx, bookingID)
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
		err = s.invoiceRepo.Update(ctx, invoice)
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
		err = s.invoiceRepo.Create(ctx, invoice)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create invoice: %w", err)
		}

		isNewInvoice = true
	}

	// Save invoice items only for new invoices
	if isNewInvoice {
		for i := range items {
			items[i].InvoiceID = invoice.ID
			err = s.invoiceRepo.AddInvoiceItem(ctx, &items[i])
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
	} // Generate Midtrans snap token
	token, redirectURL, err := s.midtransClient.GenerateSnapToken(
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
	err = s.invoiceRepo.Update(ctx, invoice)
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
	err = s.midtransRepo.SaveMidtransToken(ctx, midtransToken)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to save Midtrans token: %w", err)
	}

	return invoice, midtransToken, nil
}

// CreateManualPayment creates a manual payment with proof upload
func (s *PaymentService) CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error) {
	// Validate required fields
	if params.BookingID <= 0 || params.TenantID <= 0 || params.InvoiceID <= 0 || params.Amount <= 0 {
		return nil, nil, fmt.Errorf("invalid payment parameters: missing required fields")
	}

	// Check if invoice exists and is unpaid
	invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, params.InvoiceID)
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
	err = s.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Handle file upload
	var imageContent []byte
	var proof *entity.PaymentProof

	if params.Content != nil && len(params.Content) > 0 {
		// If content is base64 encoded, decode it
		if params.ContentEncoding == "base64" {
			imageContent, err = base64.StdEncoding.DecodeString(string(params.Content))
			if err != nil {
				return payment, nil, fmt.Errorf("failed to decode base64 content: %w", err)
			}
		} else {
			imageContent = params.Content
		}

		// Create payment proof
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

		// Save image to storage and get URL
		storagePath := fmt.Sprintf("payment_proofs/%d/%s", payment.ID, params.FileName)
		fileURL, err := s.storageProvider.SaveFile(ctx, imageContent, storagePath)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to save payment proof image: %w", err)
		}
		proof.FileURL = fileURL

		// Generate thumbnail and save it
		thumbnailContent, err := s.storageProvider.GenerateThumbnail(ctx, imageContent, 200)
		if err != nil {
			// Log error but continue as this is not critical
			fmt.Printf("failed to generate thumbnail: %v\n", err)
		} else {
			thumbnailPath := fmt.Sprintf("payment_proofs/%d/thumbnails/%s", payment.ID, params.FileName)
			thumbnailURL, err := s.storageProvider.SaveFile(ctx, thumbnailContent, thumbnailPath)
			if err != nil {
				fmt.Printf("failed to save thumbnail: %v\n", err)
			} else {
				proof.ThumbnailURL = thumbnailURL
			}
		}

		// Save payment proof to database
		err = s.paymentRepo.SavePaymentProof(ctx, proof)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to save payment proof: %w", err)
		}
	}

	return payment, proof, nil
}

// VerifyManualPayment verifies a manual payment and updates related invoice status
func (s *PaymentService) VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifiedByUserID int, notes string) (*entity.Payment, *entity.Invoice, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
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
	err = s.paymentRepo.Update(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update payment: %w", err)
	}

	// If payment is approved, update invoice status
	var invoice *entity.Invoice
	if approved && payment.InvoiceID > 0 {
		// Get invoice
		invoice, err = s.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Calculate total verified payments for this invoice
		totalVerified, err := s.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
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
		err = s.invoiceRepo.Update(ctx, invoice)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
		}
	}

	return payment, invoice, nil
}

// HandleMidtransCallback processes Midtrans payment callback
func (s *PaymentService) HandleMidtransCallback(ctx context.Context, callbackData entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	// Log midtrans transaction
	err := s.midtransRepo.LogMidtransTransaction(
		ctx,
		callbackData.OrderID,
		callbackData.TransactionID,
		callbackData.StatusCode,
		callbackData.TransactionStatus,
		callbackData.PaymentType,
		callbackData.GrossAmount,
		callbackData.RawNotification,
	)
	if err != nil {
		// Log error but continue processing
		fmt.Printf("failed to log midtrans transaction: %v\n", err)
	}

	// Extract order ID from the callback data
	orderID := callbackData.OrderID
	if orderID == "" {
		return nil, nil, fmt.Errorf("invalid callback: missing order ID")
	}

	// Find existing payment by transaction ID or create new payment
	payment, err := s.paymentRepo.GetByTransactionID(ctx, callbackData.TransactionID)
	if err != nil {
		// Payment doesn't exist, extract invoice ID from order ID
		// Format: ORDER-{invoiceID}-{random}
		var invoiceID int
		_, err := fmt.Sscanf(orderID, "ORDER-%d-", &invoiceID)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid order ID format: %w", err)
		}

		// Get invoice
		invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Create new payment record
		payment = &entity.Payment{
			BookingID:      invoice.BookingID,
			TenantID:       invoice.TenantID,
			InvoiceID:      invoiceID,
			Amount:         callbackData.GrossAmount,
			Status:         mapMidtransStatus(callbackData.TransactionStatus),
			PaymentMethod:  entity.PaymentMethodMidtrans,
			PaymentChannel: callbackData.PaymentType,
			TransactionID:  callbackData.TransactionID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if callbackData.TransactionStatus == "capture" || callbackData.TransactionStatus == "settlement" {
			now := time.Now()
			payment.PaymentDate = &now
		}

		// Save payment to database
		err = s.paymentRepo.Create(ctx, payment)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create payment from callback: %w", err)
		}
	} else {
		// Payment exists, update its status
		payment.Status = mapMidtransStatus(callbackData.TransactionStatus)
		payment.UpdatedAt = time.Now()

		if callbackData.TransactionStatus == "capture" || callbackData.TransactionStatus == "settlement" {
			now := time.Now()
			payment.PaymentDate = &now
		}

		// Update payment in database
		err = s.paymentRepo.Update(ctx, payment)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to update payment from callback: %w", err)
		}
	}

	// If payment is verified, update invoice status
	var invoice *entity.Invoice
	if payment.Status == entity.PaymentVerified && payment.InvoiceID > 0 {
		invoice, err = s.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Calculate total verified payments for this invoice
		totalVerified, err := s.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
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
		err = s.invoiceRepo.Update(ctx, invoice)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
		}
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

// GetPaymentMethods retrieves available payment methods
func (s *PaymentService) GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]entity.PaymentMethod, error) {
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
