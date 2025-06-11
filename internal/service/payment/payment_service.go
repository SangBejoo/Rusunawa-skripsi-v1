package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

type PaymentService struct {
	paymentRepo    entity.PaymentRepository
	invoiceRepo    entity.InvoiceRepository
	bookingRepo    entity.BookingRepository
	tenantRepo     entity.TenantRepository
	roomRepo       entity.RoomRepository
	midtransRepo   entity.MidtransRepository
	snapClient     snap.Client
	coreAPIClient  coreapi.Client
	midtransConfig *config.MidtransConfig
}

// NewPaymentService creates a new payment service instance
func NewPaymentService(
	paymentRepo entity.PaymentRepository,
	invoiceRepo entity.InvoiceRepository,
	bookingRepo entity.BookingRepository,
	tenantRepo entity.TenantRepository,
	roomRepo entity.RoomRepository,
	midtransRepo entity.MidtransRepository,
	midtransConfig *config.MidtransConfig,
) *PaymentService {
	// Initialize Midtrans clients
	var snapClient snap.Client
	var coreClient coreapi.Client

	// Configure Midtrans environment
	if midtransConfig.IsProduction() {
		snapClient.New(midtransConfig.ServerKey, midtrans.Production)
		coreClient.New(midtransConfig.ServerKey, midtrans.Production)
	} else {
		snapClient.New(midtransConfig.ServerKey, midtrans.Sandbox)
		coreClient.New(midtransConfig.ServerKey, midtrans.Sandbox)
	}

	return &PaymentService{
		paymentRepo:    paymentRepo,
		invoiceRepo:    invoiceRepo,
		bookingRepo:    bookingRepo,
		tenantRepo:     tenantRepo,
		roomRepo:       roomRepo,
		midtransRepo:   midtransRepo,
		snapClient:     snapClient,
		coreAPIClient:  coreClient,
		midtransConfig: midtransConfig,
	}
}

// CalculateRoomAmount calculates the payment amount based on room type and rental period
func (s *PaymentService) CalculateRoomAmount(ctx context.Context, roomID int, checkIn, checkOut time.Time) (float64, error) {
	// Get room details
	room, err := s.roomRepo.GetByID(ctx, roomID) // Use room repository
	if err != nil {
		return 0, fmt.Errorf("failed to get room details: %w", err)
	}

	// Calculate duration
	duration := checkOut.Sub(checkIn)
	days := int(duration.Hours() / 24)
	if days < 1 {
		days = 1 // Minimum 1 day
	}

	// Determine if this is monthly or daily rental
	isMonthly := days >= 30 // 30 days or more is considered monthly

	var amount float64

	// Calculate based on room classification and rental type
	switch room.Classification {
	case "mahasiswa", "laki_laki": // Kamar Mahasiswa (Male Students)
		if isMonthly {
			months := float64(days) / 30.0
			amount = 300000 * months // Rp. 300,000/month per person
		} else {
			amount = 100000 * float64(days) // Rp. 100,000/day per person
		}

	case "mahasiswi", "perempuan": // Kamar Mahasiswi (Female Students)
		if isMonthly {
			months := float64(days) / 30.0
			amount = 350000 * months // Rp. 350,000/month per person
		} else {
			amount = 100000 * float64(days) // Rp. 100,000/day per person
		}

	case "non_mahasiswa", "pihak_luar": // Kamar untuk Pihak Luar (Non-students)
		if isMonthly {
			months := float64(days) / 30.0
			amount = 500000 * months // Rp. 500,000/month per person
		} else {
			amount = 150000 * float64(days) // Rp. 150,000/day per person
		}

	case "ruang_rapat", "VIP": // Ruang Rapat (Meeting Room)
		// Meeting rooms only have daily rates, no monthly rates
		amount = 500000 * float64(days) // Rp. 500,000/day

	default:
		// Default to non-student rates if classification is unknown
		if isMonthly {
			months := float64(days) / 30.0
			amount = 500000 * months
		} else {
			amount = 150000 * float64(days)
		}
	}

	return amount, nil
}

// CreatePaymentWithMidtrans creates a payment with Midtrans integration
func (s *PaymentService) CreatePaymentWithMidtrans(ctx context.Context, req CreateMidtransPaymentRequest) (*entity.Payment, error) {
	// Validate request
	if req.BookingID <= 0 || req.TenantID <= 0 {
		return nil, fmt.Errorf("invalid request parameters")
	}

	// Get booking details
	booking, err := s.bookingRepo.GetByID(ctx, req.BookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Verify booking belongs to tenant
	if booking.TenantID != req.TenantID {
		return nil, fmt.Errorf("booking does not belong to tenant")
	}

	// Calculate amount based on room type and booking duration if not provided
	var amount float64
	if req.Amount > 0 {
		amount = req.Amount
	} else {
		calculatedAmount, err := s.CalculateRoomAmount(ctx, booking.RoomID, booking.CheckIn, booking.CheckOut)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate payment amount: %w", err)
		}
		amount = calculatedAmount
	}

	// Get tenant details for customer information
	tenant, err := s.tenantRepo.GetByID(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Generate unique order ID
	orderID := s.GenerateOrderID()

	// Create payment record
	payment := &entity.Payment{
		BookingID:      req.BookingID,
		TenantID:       req.TenantID,
		InvoiceID:      req.InvoiceID,
		Amount:         amount,
		Status:         entity.PaymentPending,
		PaymentMethod:  entity.PaymentMethodMidtrans,
		PaymentChannel: req.PaymentChannel,
		TransactionID:  orderID,
		Notes:          req.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment to database
	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to create payment record: %w", err)
	}

	// Prepare customer details
	customerDetails := &entity.CustomerDetails{
		FirstName:  tenant.Name,
		LastName:   "",
		Email:      tenant.Email,
		Phone:      tenant.Phone,
		Address:    tenant.Address,
		City:       "Jakarta", // Default city
		PostalCode: "12345",   // Default postal code
		Country:    "ID",
	}

	// If custom customer details provided, use them
	if req.CustomerDetails.FirstName != "" {
		customerDetails = &req.CustomerDetails
	}

	// Create payment items with room description
	roomDescription := s.generateRoomDescription(booking.Room, booking.CheckIn, booking.CheckOut)
	items := []entity.PaymentItem{
		{
			ID:       fmt.Sprintf("BOOKING-%d", req.BookingID),
			Name:     roomDescription,
			Price:    amount,
			Quantity: 1,
		},
	}

	// Create Midtrans transaction
	snapToken, redirectURL, err := s.CreateSnapTransaction(ctx, orderID, amount, customerDetails, items)
	if err != nil {
		// Update payment status to failed
		payment.Status = entity.PaymentFailed
		payment.Notes = fmt.Sprintf("%s. Midtrans error: %s", req.Notes, err.Error())
		s.paymentRepo.Update(ctx, payment)
		return nil, fmt.Errorf("failed to create Midtrans transaction: %w", err)
	}

	// Update payment with Midtrans details
	payment.PaymentURL = redirectURL
	// Remove these lines as fields don't exist:
	// payment.MidtransToken = snapToken
	// payment.RedirectURL = redirectURL

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		log.Printf("Warning: Failed to update payment with Midtrans details: %v", err)
	}

	// Save Snap token
	snapTokenRecord := &entity.MidtransSnapToken{
		BookingID:   req.BookingID,
		InvoiceID:   req.InvoiceID,
		Token:       snapToken,
		RedirectURL: redirectURL,
		ExpiryTime:  func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
		CreatedAt:   time.Now(),
	}

	if err := s.midtransRepo.SaveSnapToken(ctx, snapTokenRecord); err != nil {
		log.Printf("Warning: Failed to save Snap token: %v", err)
	}

	return payment, nil
}

// CreateSnapTransaction creates a Snap transaction with Midtrans
func (s *PaymentService) CreateSnapTransaction(ctx context.Context, orderID string, amount float64, customer *entity.CustomerDetails, items []entity.PaymentItem) (string, string, error) {
	// Prepare Snap request
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(amount),
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: customer.FirstName,
			LName: customer.LastName,
			Email: customer.Email,
			Phone: customer.Phone,
			BillAddr: &midtrans.CustomerAddress{
				FName:       customer.FirstName,
				LName:       customer.LastName,
				Phone:       customer.Phone,
				Address:     customer.Address,
				City:        customer.City,
				Postcode:    customer.PostalCode,
				CountryCode: customer.Country,
			},
		},
	}

	// Add items
	if len(items) > 0 {
		itemDetails := make([]midtrans.ItemDetails, len(items))
		for i, item := range items {
			itemDetails[i] = midtrans.ItemDetails{
				ID:    item.ID,
				Name:  item.Name,
				Price: int64(item.Price),
				Qty:   int32(item.Quantity),
			}
		}
		snapReq.Items = &itemDetails
	}

	// Set payment configuration
	snapReq.EnabledPayments = snap.AllSnapPaymentType
	snapReq.Callbacks = &snap.Callbacks{
		Finish: fmt.Sprintf("%s/payment/finish", s.midtransConfig.CallbackBaseURL),
	}

	// Set expiry
	snapReq.Expiry = &snap.ExpiryDetails{
		StartTime: time.Now().Format("2006-01-02 15:04:05 +0700"),
		Unit:      "hour",
		Duration:  24,
	}

	// Create transaction
	snapResp, err := s.snapClient.CreateTransaction(snapReq)
	if err != nil {
		return "", "", fmt.Errorf("failed to create Snap transaction: %w", err)
	}

	return snapResp.Token, snapResp.RedirectURL, nil
}

// CreateManualPayment creates a manual payment with proof upload
func (s *PaymentService) CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error) {
	// Validate parameters
	if params.BookingID <= 0 || params.TenantID <= 0 || params.Amount <= 0 {
		return nil, nil, fmt.Errorf("invalid payment parameters")
	}

	// Get booking to validate
	booking, err := s.bookingRepo.GetByID(ctx, params.BookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get booking: %w", err)
	}

	if booking.TenantID != params.TenantID {
		return nil, nil, fmt.Errorf("booking does not belong to tenant")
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
		TransactionID:  s.GenerateTransactionID("MANUAL"),
		Notes:          params.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment
	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Create payment proof if file provided
	var proof *entity.PaymentProof
	if len(params.Content) > 0 {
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
			// Remove ContentEncoding field as it doesn't exist
		}

		// Handle file content based on encoding
		if params.ContentEncoding == "base64" {
			// Content is already base64 encoded
			proof.FileURL = fmt.Sprintf("data:%s;base64,%s", params.FileType, string(params.Content))
		} else {
			// Store binary content
			// In production, you would upload to cloud storage and store URL
			proof.FileURL = fmt.Sprintf("/uploads/payment-proofs/%d_%s", payment.ID, params.FileName)
		}

		// Save proof (implementation depends on your storage strategy)
		if err := s.SavePaymentProof(ctx, proof, params.Content); err != nil {
			log.Printf("Warning: Failed to save payment proof: %v", err)
		}
	}

	return payment, proof, nil
}

// HandleMidtransCallback processes Midtrans payment notifications
func (s *PaymentService) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	// Log callback for debugging
	if s.midtransConfig.Debug {
		log.Printf("Received Midtrans callback: OrderID=%s, Status=%s, Amount=%.2f",
			callback.OrderID, callback.TransactionStatus, callback.GrossAmount)
	}

	// Validate signature
	if !s.ValidateSignature(callback) {
		return nil, nil, fmt.Errorf("invalid signature")
	}

	// Find payment by transaction ID (order ID)
	payment, err := s.paymentRepo.GetByTransactionID(ctx, callback.OrderID)
	if err != nil {
		return nil, nil, fmt.Errorf("payment not found for order ID %s: %w", callback.OrderID, err)
	}

	// Save transaction log
	transaction := &entity.MidtransTransaction{
		OrderID:           callback.OrderID,
		TransactionID:     callback.TransactionID,
		PaymentID:         payment.ID,
		StatusCode:        callback.StatusCode,
		TransactionStatus: entity.MidtransTransactionStatus(callback.TransactionStatus),
		PaymentType:       callback.PaymentType,
		GrossAmount:       callback.GrossAmount,
		TransactionTime:   callback.TransactionTime,
		RawResponse:       map[string]interface{}{"callback": callback},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.midtransRepo.SaveTransaction(ctx, transaction); err != nil {
		log.Printf("Warning: Failed to save transaction log: %v", err)
	}

	// Update payment status based on transaction status
	oldStatus := payment.Status
	switch callback.TransactionStatus {
	case "capture", "settlement":
		payment.Status = entity.PaymentVerified
		payment.PaymentDate = &callback.TransactionTime
		payment.VerifiedAt = &callback.TransactionTime
	case "pending":
		payment.Status = entity.PaymentPending
	case "deny", "cancel":
		payment.Status = entity.PaymentFailed
	case "expire":
		payment.Status = entity.PaymentExpired
	case "failure":
		payment.Status = entity.PaymentFailed
	default:
		log.Printf("Unknown transaction status: %s", callback.TransactionStatus)
		return payment, nil, nil
	}

	payment.UpdatedAt = time.Now()

	// Update payment in database
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, nil, fmt.Errorf("failed to update payment: %w", err)
	}

	// Update invoice if payment is verified and status changed
	var invoice *entity.Invoice
	if payment.Status == entity.PaymentVerified && oldStatus != entity.PaymentVerified {
		if payment.InvoiceID > 0 {
			invoice, err = s.UpdateInvoiceStatus(ctx, payment.InvoiceID, payment.Amount)
			if err != nil {
				log.Printf("Warning: Failed to update invoice status: %v", err)
			}
		}
	}

	return payment, invoice, nil
}

// UpdateInvoiceStatus updates invoice status based on payment
func (s *PaymentService) UpdateInvoiceStatus(ctx context.Context, invoiceID int, paidAmount float64) (*entity.Invoice, error) {
	invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Calculate total paid amount for this invoice
	payments, err := s.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	totalPaid := 0.0
	for _, payment := range payments {
		if payment.Status == entity.PaymentVerified {
			totalPaid += payment.Amount
		}
	}

	// Update invoice status
	if totalPaid >= invoice.TotalAmount {
		invoice.Status = entity.InvoicePaid
		now := time.Now()
		invoice.PaidDate = &now
	} else if totalPaid > 0 {
		invoice.Status = entity.InvoicePartiallyPaid
	}

	invoice.UpdatedAt = time.Now()

	if err := s.invoiceRepo.UpdateInvoice(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to update invoice: %w", err)
	}

	return invoice, nil
}

// GetPaymentMethods returns available payment methods
func (s *PaymentService) GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]*entity.PaymentMethodEntity, error) {
	// This is a static implementation - in production you might store this in database
	methods := []*entity.PaymentMethodEntity{
		{
			ID:                1,
			Name:              "midtrans",
			DisplayName:       "Online Payment",
			Description:       "Pay online using credit card, bank transfer, or e-wallet",
			Enabled:           true,
			Category:          "online",
			Type:              "midtrans",
			SupportedChannels: []string{"credit_card", "bank_transfer", "gopay", "shopeepay", "qris"},
			Config: &entity.PaymentMethodConfig{
				MinAmount:            10000,
				MaxAmount:            50000000,
				Currency:             "IDR",
				RequiresVerification: false,
				ProcessingTimeHours:  0,
				Instructions:         "Complete payment through secure Midtrans payment gateway",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:                2,
			Name:              "manual_transfer",
			DisplayName:       "Manual Bank Transfer",
			Description:       "Transfer manually to our bank account and upload proof",
			Enabled:           true,
			Category:          "manual",
			Type:              "manual_transfer",
			SupportedChannels: []string{"bca", "mandiri", "bni", "bri"},
			Config: &entity.PaymentMethodConfig{
				MinAmount:            10000,
				MaxAmount:            100000000,
				Currency:             "IDR",
				RequiresVerification: true,
				ProcessingTimeHours:  24,
				Instructions:         "Transfer to our bank account and upload proof of payment",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	// Filter based on criteria
	var filtered []*entity.PaymentMethodEntity
	for _, method := range methods {
		if enabledOnly && !method.Enabled {
			continue
		}
		if category != "" && category != "all" && method.Category != category {
			continue
		}
		filtered = append(filtered, method)
	}

	return filtered, nil
}

// CheckPaymentStatus checks status from Midtrans
func (s *PaymentService) CheckPaymentStatus(ctx context.Context, orderID string) (*entity.MidtransTransaction, error) {
	// Query Midtrans API for current status
	transactionStatusResp, err := s.coreAPIClient.CheckTransaction(orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to check transaction status: %w", err)
	}

	// Convert response to our entity
	grossAmount, _ := strconv.ParseFloat(transactionStatusResp.GrossAmount, 64)

	transaction := &entity.MidtransTransaction{
		OrderID:           transactionStatusResp.OrderID,
		TransactionID:     transactionStatusResp.TransactionID,
		StatusCode:        transactionStatusResp.StatusCode,
		TransactionStatus: entity.MidtransTransactionStatus(transactionStatusResp.TransactionStatus),
		FraudStatus:       transactionStatusResp.FraudStatus,
		PaymentType:       transactionStatusResp.PaymentType,
		GrossAmount:       grossAmount,
		RawResponse:       map[string]interface{}{"midtrans_response": transactionStatusResp},
		UpdatedAt:         time.Now(),
	}
	// Save/update in database - fix the type assertion issue
	existingTransaction, getErr := s.midtransRepo.GetTransactionByOrderID(ctx, orderID)
	if getErr == nil && existingTransaction != nil {
		transaction.ID = existingTransaction.ID
		transaction.CreatedAt = existingTransaction.CreatedAt
		if err := s.midtransRepo.UpdateTransaction(ctx, transaction); err != nil {
			log.Printf("Warning: Failed to update transaction: %v", err)
		}
	} else {
		transaction.CreatedAt = time.Now()
		if err := s.midtransRepo.SaveTransaction(ctx, transaction); err != nil {
			log.Printf("Warning: Failed to save transaction: %v", err)
		}
	}

	return transaction, nil
}

// ValidateSignature validates Midtrans callback signature
func (s *PaymentService) ValidateSignature(callback entity.MidtransCallback) bool {
	// Construct signature string
	signatureString := fmt.Sprintf("%s%s%s%s",
		callback.OrderID,
		callback.StatusCode,
		fmt.Sprintf("%.2f", callback.GrossAmount),
		s.midtransConfig.ServerKey,
	)

	// Calculate SHA512 hash
	hash := sha256.Sum256([]byte(signatureString))
	calculatedSignature := hex.EncodeToString(hash[:])

	return calculatedSignature == callback.SignatureKey
}

// SavePaymentProof saves payment proof file
func (s *PaymentService) SavePaymentProof(ctx context.Context, proof *entity.PaymentProof, content []byte) error {
	// This is a simplified implementation
	// In production, you would:
	// 1. Upload file to cloud storage (S3, GCS, etc.)
	// 2. Generate thumbnails for images
	// 3. Store file metadata in database

	// For now, just save metadata (assuming file is already uploaded)
	return s.paymentRepo.SavePaymentProof(ctx, proof)
}

// Request/Response types
type CreateMidtransPaymentRequest struct {
	BookingID       int                    `json:"booking_id"`
	TenantID        int                    `json:"tenant_id"`
	InvoiceID       int                    `json:"invoice_id"`
	Amount          float64                `json:"amount"`
	PaymentChannel  string                 `json:"payment_channel"`
	Notes           string                 `json:"notes"`
	CustomerDetails entity.CustomerDetails `json:"customer_details"`
}

// GenerateOrderID generates a unique order ID for Midtrans
func (s *PaymentService) GenerateOrderID() string {
	timestamp := time.Now().Format("20060102150405")
	randomPart := strings.ReplaceAll(uuid.New().String()[:8], "-", "")
	return fmt.Sprintf("RUSUNAWA-%s-%s", timestamp, strings.ToUpper(randomPart))
}

// GenerateTransactionID generates a transaction ID
func (s *PaymentService) GenerateTransactionID(prefix string) string {
	timestamp := time.Now().Format("20060102150405")
	randomPart := strings.ReplaceAll(uuid.New().String()[:8], "-", "")
	return fmt.Sprintf("%s-%s-%s", prefix, timestamp, strings.ToUpper(randomPart))
}

// generateRoomDescription creates a descriptive name for the payment item
func (s *PaymentService) generateRoomDescription(room *entity.Room, checkIn, checkOut time.Time) string {
	duration := checkOut.Sub(checkIn)
	days := int(duration.Hours() / 24)
	if days < 1 {
		days = 1
	}

	var roomTypeDesc string
	switch room.Classification {
	case "mahasiswa", "laki_laki":
		roomTypeDesc = "Kamar Mahasiswa (Laki-laki)"
	case "mahasiswi", "perempuan":
		roomTypeDesc = "Kamar Mahasiswi (Perempuan)"
	case "non_mahasiswa", "pihak_luar":
		roomTypeDesc = "Kamar Non-Mahasiswa"
	case "ruang_rapat", "VIP":
		roomTypeDesc = "Ruang Rapat"
	default:
		roomTypeDesc = "Kamar"
	}

	var periodDesc string
	if days >= 30 {
		months := float64(days) / 30.0
		if months == float64(int(months)) {
			periodDesc = fmt.Sprintf("%.0f bulan", months)
		} else {
			periodDesc = fmt.Sprintf("%.1f bulan", months)
		}
	} else {
		periodDesc = fmt.Sprintf("%d hari", days)
	}

	return fmt.Sprintf("%s - %s (%s)", roomTypeDesc, room.Name, periodDesc)
}
