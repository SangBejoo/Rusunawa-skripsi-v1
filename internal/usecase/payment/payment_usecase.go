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
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	midtransService "github.com/SangBejoo/Rusunawa/internal/service/midtrans"
)

// PaymentUsecase handles payment business logic
type PaymentUsecase struct {
	paymentRepo *paymentRepo.PaymentRepository
	invoiceRepo *paymentRepo.InvoiceRepository
	bookingRepo *bookingRepo.BookingRepository
	roomRepo    *roomRepo.RoomRepository
	midtrans    *midtransService.MidtransService
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(
	paymentRepo *paymentRepo.PaymentRepository,
	invoiceRepo *paymentRepo.InvoiceRepository,
	bookingRepo *bookingRepo.BookingRepository,
	roomRepo *roomRepo.RoomRepository,
) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
		bookingRepo: bookingRepo,
		roomRepo:    roomRepo,
		midtrans:    midtransService.NewMidtransService(),
	}
}

// CreatePayment initiates a payment for an invoice
func (u *PaymentUsecase) CreatePayment(ctx context.Context, invoiceID int, paymentMethod string) (*entity.Payment, error) {
	// Get invoice to validate and get amount
	invoice, err := u.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("invoice not found: %w", err)
	}

	// Check if invoice is already paid
	if invoice.Status == string(entity.InvoiceStatusPaid) {
		return nil, errors.New("invoice is already paid")
	}

	// Check if there's an existing payment
	existingPayment, err := u.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err == nil && existingPayment.Status == string(entity.PaymentStatusSuccess) {
		return nil, errors.New("invoice already has a successful payment")
	}

	// Check if payment method is an integer (method_id) or string (method name)
	var methodID int
	methodName := paymentMethod

	// If paymentMethod is a number, treat it as method_id
	if id, err := strconv.Atoi(paymentMethod); err == nil {
		methodID = id
		// We need to get the method name for later use
		if methodID == 1 {
			methodName = "midtrans"
		} else if methodID == 2 {
			methodName = "manual_upload"
		} else {
			return nil, errors.New("invalid payment method ID")
		}
	} else {
		// It's a string, get the method_id from the name
		id, err := u.paymentRepo.GetMethodIDByName(ctx, paymentMethod)
		if err != nil {
			return nil, fmt.Errorf("invalid payment method: %w", err)
		}
		methodID = id
	}

	// Create payment record
	payment := &entity.Payment{
		InvoiceID:     invoiceID,
		Amount:        invoice.Amount,
		MethodID:      methodID,
		PaymentMethod: methodName,
		Status:        string(entity.PaymentStatusPending),
		ExpiryTime:    time.Now().Add(24 * time.Hour), // 24 hour expiry by default
	}

	// Handle different payment methods
	if methodName == "manual_upload" {
		// For manual payments, simply create a pending payment that will be approved by admin
		payment.TransactionID = fmt.Sprintf("MAN-%d-%d", invoiceID, time.Now().Unix())
		payment.PaymentChannel = "Manual Transfer"
		payment.Provider = "manual"
	} else if methodName == "midtrans" {
		// For Midtrans payments, use pre-generated payment links based on room classification and rental type
		payment.Provider = "midtrans"

		// Get booking info to determine room classification and rental type
		booking, err := u.bookingRepo.GetByID(ctx, invoice.BookingID)
		if err != nil {
			return nil, fmt.Errorf("failed to get booking information: %w", err)
		}

		// Get room details to determine classification and rental type
		room, err := u.roomRepo.GetRoomByID(ctx, booking.RoomID)
		if err != nil {
			return nil, fmt.Errorf("failed to get room information: %w", err)
		}

		// Get classification and rental type names
		// Get room classification name
		var classification string
		switch room.ClassificationID {
		case 1:
			classification = "perempuan"
		case 2:
			classification = "laki_laki"
		case 3:
			classification = "VIP"
		case 4:
			classification = "ruang_rapat"
		default:
			return nil, fmt.Errorf("unknown room classification ID: %d", room.ClassificationID)
		}

		// Get room rental type name
		var rentalType string
		switch room.RentalTypeID {
		case 1:
			rentalType = "harian"
		case 2:
			rentalType = "bulanan"
		default:
			return nil, fmt.Errorf("unknown rental type ID: %d", room.RentalTypeID)
		}

		// Get pre-generated payment link
		paymentLink, found := midtransService.GetPaymentLink(classification, rentalType)
		if !found {
			return nil, fmt.Errorf("no pre-generated payment link found for %s %s", classification, rentalType)
		}

		// Set payment details using the pre-generated link
		payment.TransactionID = fmt.Sprintf("%s-%d", paymentLink.OrderID, invoiceID)
		payment.PaymentURL = paymentLink.URL
		payment.PaymentChannel = "midtrans_link"
	} else {
		return nil, errors.New("unsupported payment method")
	}

	// Save payment to database
	err = u.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	return payment, nil
}

// GetPayment retrieves a payment by ID
func (u *PaymentUsecase) GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error) {
	if paymentID <= 0 {
		return nil, errors.New("invalid payment ID")
	}

	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// GetPaymentByInvoice retrieves a payment by invoice ID
func (u *PaymentUsecase) GetPaymentByInvoice(ctx context.Context, invoiceID int) (*entity.Payment, error) {
	if invoiceID <= 0 {
		return nil, errors.New("invalid invoice ID")
	}

	payment, err := u.paymentRepo.GetByInvoiceID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// UpdatePaymentStatus updates the status of a payment
func (u *PaymentUsecase) UpdatePaymentStatus(ctx context.Context, paymentID int, status string) (*entity.Payment, error) {
	if paymentID <= 0 {
		return nil, errors.New("invalid payment ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		string(entity.PaymentStatusPending):  true,
		string(entity.PaymentStatusSuccess):  true,
		string(entity.PaymentStatusFailed):   true,
		"expired":                            true, // PaymentStatusExpired
		string(entity.PaymentStatusRefunded): true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Get payment to check if it exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Only allow certain state transitions
	if payment.Status == string(entity.PaymentStatusSuccess) && status != string(entity.PaymentStatusRefunded) {
		return nil, errors.New("cannot change status of a successful payment except to refunded")
	}

	var paidAt *time.Time
	if status == string(entity.PaymentStatusSuccess) {
		now := time.Now()
		paidAt = &now
	}

	// Update status
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, status, paidAt); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// If payment is successful, update invoice status too
	if status == string(entity.PaymentStatusSuccess) {
		transactionID := payment.TransactionID
		var paidAtValue time.Time
		if paidAt != nil {
			paidAtValue = *paidAt
		}
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, string(entity.InvoiceStatusPaid), transactionID, &paidAtValue); err != nil {
			return nil, fmt.Errorf("failed to update invoice status: %w", err)
		}
	} else if status == string(entity.PaymentStatusFailed) || status == "expired" {
		// Reset invoice status if payment failed or expired
		emptyTime := time.Time{} // Use empty time.Time instead of nil
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, string(entity.InvoiceStatusPending), "", &emptyTime); err != nil {
			return nil, fmt.Errorf("failed to reset invoice status: %w", err)
		}
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// HandlePaymentCallback processes payment callbacks from payment gateway
func (u *PaymentUsecase) HandlePaymentCallback(ctx context.Context, transactionID string, status string, amount float64) (*entity.Payment, error) {
	// Extract the original payment ID from the transaction ID
	// Format is "{ORDER_ID}-{INVOICE_ID}"

	// Find payment by transaction ID pattern
	payment, err := u.paymentRepo.FindByTransactionIDPattern(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Verify amount
	if payment.Amount != amount {
		return nil, errors.New("payment amount mismatch")
	}

	// Map payment gateway status to our status
	var ourStatus string
	switch status {
	case "settlement", "capture":
		ourStatus = string(entity.PaymentStatusSuccess)
	case "pending":
		ourStatus = string(entity.PaymentStatusPending)
	case "deny", "cancel", "failure":
		ourStatus = string(entity.PaymentStatusFailed)
	case "expire":
		ourStatus = "expired" // Use string instead of entity.PaymentStatusExpired
	case "refund":
		ourStatus = string(entity.PaymentStatusRefunded)
	default:
		return nil, errors.New("unknown payment status from gateway")
	}

	// Update payment status
	return u.UpdatePaymentStatus(ctx, payment.PaymentID, ourStatus)
}

// GetTenantPayments retrieves payments for a specific tenant
func (u *PaymentUsecase) GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Payment, int, error) {
	if tenantID <= 0 {
		return nil, 0, errors.New("tenant ID is required")
	}

	return u.paymentRepo.GetByTenantID(ctx, tenantID, status, page, limit)
}

// UploadManualPaymentReceipt uploads a receipt for a manual payment
func (u *PaymentUsecase) UploadManualPaymentReceipt(ctx context.Context, paymentID int, content []byte, fileType string, uploadedByID int) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual
	if payment.PaymentMethod != "manual" {
		return nil, errors.New("receipt upload is only available for manual payments")
	}

	// Check if payment is pending
	if payment.Status != string(entity.PaymentStatusPending) {
		return nil, errors.New("receipt can only be uploaded for pending payments")
	}

	// Generate receipt ID
	receiptID := fmt.Sprintf("RECEIPT-%d-%d", paymentID, time.Now().Unix())

	// Save receipt to database
	if err := u.paymentRepo.SavePaymentReceipt(ctx, paymentID, content, receiptID, fileType); err != nil {
		return nil, fmt.Errorf("failed to save payment receipt: %w", err)
	}

	// Update payment status to waiting for admin approval
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, "waiting_approval", nil); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// ApproveManualPayment approves a manual payment by an admin
func (u *PaymentUsecase) ApproveManualPayment(ctx context.Context, paymentID int, approved bool, adminID int) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual and waiting for approval
	if payment.PaymentMethod != "manual" || payment.Status != "waiting_approval" {
		return nil, errors.New("only manual payments waiting for approval can be approved")
	}

	// Set status based on approval
	var status string
	var paidAt *time.Time

	if approved {
		now := time.Now()
		paidAt = &now
		status = string(entity.PaymentStatusSuccess)
	} else {
		status = string(entity.PaymentStatusFailed)
	}

	// Update payment status
	if err := u.paymentRepo.UpdateStatus(ctx, paymentID, status, paidAt); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// If approved, update invoice status too
	if approved {
		transactionID := payment.TransactionID
		paidAtValue := *paidAt
		if err := u.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, string(entity.InvoiceStatusPaid), transactionID, &paidAtValue); err != nil {
			return nil, fmt.Errorf("failed to update invoice status: %w", err)
		}
	}

	// Get updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// RejectManualPayment rejects a manual payment
func (u *PaymentUsecase) RejectManualPayment(ctx context.Context, paymentID int, reason string) error {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	// Check if payment is manual and waiting for approval
	if payment.PaymentMethod != "manual_upload" || payment.Status != "waiting_approval" {
		return errors.New("only manual payments waiting for approval can be rejected")
	}

	// Update payment status and add rejection reason
	if err := u.paymentRepo.UpdateStatusWithNotes(ctx, paymentID, string(entity.PaymentStatusFailed), nil, reason); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}

// GeneratePaymentAnalytics generates analytics data for payments
func (u *PaymentUsecase) GeneratePaymentAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.PaymentAnalytics, error) {
	return u.paymentRepo.GetPaymentAnalytics(ctx, startDate, endDate, groupBy)
}

// CheckPaymentStatus checks the status of a payment (either Midtrans or manual)
func (u *PaymentUsecase) CheckPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error) {
	// Get payment to validate
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Provider == "midtrans" {
		// For Midtrans payments, check with webhook if status has been updated
		// This is now simplified since we're using payment links
		// We rely on webhooks to update the status

		// If payment is still pending and past expiry time, mark as expired
		if payment.Status == string(entity.PaymentStatusPending) && time.Now().After(payment.ExpiryTime) {
			return u.UpdatePaymentStatus(ctx, paymentID, "expired")
		}
	}

	// Return current payment status
	return payment, nil
}

// For backward compatibility, rename the old function to CheckMidtransPaymentStatus
// and have it call CheckPaymentStatus instead
func (u *PaymentUsecase) CheckMidtransPaymentStatus(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return u.CheckPaymentStatus(ctx, paymentID)
}

// GetPaymentLinkByRoom gets a payment link for a specific room
func (u *PaymentUsecase) GetPaymentLinkByRoom(ctx context.Context, roomID int) (*entity.PaymentLink, error) {
	// Get room details to determine classification and rental type
	room, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room information: %w", err)
	}

	// Get classification and rental type names
	var classification string
	switch room.ClassificationID {
	case 1:
		classification = "perempuan"
	case 2:
		classification = "laki_laki"
	case 3:
		classification = "VIP"
	case 4:
		classification = "ruang_rapat"
	default:
		return nil, fmt.Errorf("unknown room classification ID: %d", room.ClassificationID)
	}

	// Get room rental type name
	var rentalType string
	switch room.RentalTypeID {
	case 1:
		rentalType = "harian"
	case 2:
		rentalType = "bulanan"
	default:
		return nil, fmt.Errorf("unknown rental type ID: %d", room.RentalTypeID)
	}

	// Get pre-generated payment link
	paymentLink, found := midtransService.GetPaymentLink(classification, rentalType)
	if !found {
		return nil, fmt.Errorf("no pre-generated payment link found for %s %s", classification, rentalType)
	}

	// Convert to entity.PaymentLink
	result := &entity.PaymentLink{
		OrderID:          paymentLink.OrderID,
		PaymentLinkID:    paymentLink.PaymentLinkID,
		URL:              paymentLink.URL,
		ClassificationID: room.ClassificationID,
		RentalTypeID:     room.RentalTypeID,
	}

	return result, nil
}

// GenerateInvoiceWithPaymentLink creates an invoice with a payment link
func (u *PaymentUsecase) GenerateInvoiceWithPaymentLink(ctx context.Context, bookingID int, methodID int) (*entity.Invoice, *entity.PaymentLink, error) {
	// Get booking details
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("booking not found: %w", err)
	}

	// Get room details to determine classification and rental type
	room, err := u.roomRepo.GetRoomByID(ctx, booking.RoomID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get room information: %w", err)
	}

	// Create invoice
	var paymentMethod string
	if methodID == 1 {
		paymentMethod = "midtrans"
	} else {
		paymentMethod = "manual_upload"
	}

	// Generate invoice number with date and booking ID
	invoiceNo := fmt.Sprintf("INV-%d-%s", bookingID, strconv.FormatInt(time.Now().Unix(), 10))

	invoice := &entity.Invoice{
		BookingID:     bookingID,
		MethodID:      methodID,
		PaymentMethod: paymentMethod,
		InvoiceNo:     invoiceNo,
		IssuedAt:      time.Now(),
		DueDate:       time.Now().Add(7 * 24 * time.Hour), // 7 days due date
		Amount:        booking.TotalAmount,
		Status:        string(entity.InvoiceStatusPending),
	}

	// Save invoice to database (this would be implemented in your repository)

	var paymentLink *entity.PaymentLink
	if methodID == 1 { // Midtrans
		// Get payment link for the room
		paymentLink, err = u.GetPaymentLinkByRoom(ctx, room.ID) // Fixed: Changed room.RoomID to room.ID
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get payment link: %w", err)
		}

		// Update invoice with payment link URL
		invoice.PaymentLinkURL = paymentLink.URL
	}

	return invoice, paymentLink, nil
}

// ProcessWebhook processes payment webhook data
func (u *PaymentUsecase) ProcessWebhook(ctx context.Context, webhookData map[string]interface{}) error {
	// Extract necessary data from the webhook
	var orderID, transactionStatus string
	var grossAmount float64

	// Extract order ID
	if val, ok := webhookData["order_id"]; ok {
		if str, ok := val.(string); ok {
			orderID = str
		}
	}

	// Extract transaction status
	if val, ok := webhookData["transaction_status"]; ok {
		if str, ok := val.(string); ok {
			transactionStatus = str
		}
	}

	// Extract fraud status - we'll use this to modify our status if needed
	var fraudStatus string
	if val, ok := webhookData["fraud_status"]; ok {
		if str, ok := val.(string); ok {
			fraudStatus = str
			// For fraud status "deny", we might want to set a different payment status
			if fraudStatus == "deny" && transactionStatus == "capture" {
				transactionStatus = "deny"
			}
		}
	}

	// Extract gross amount
	if val, ok := webhookData["gross_amount"]; ok {
		switch v := val.(type) {
		case float64:
			grossAmount = v
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				grossAmount = f
			}
		}
	}

	// Process the webhook
	_, err := u.HandlePaymentCallback(ctx, orderID, transactionStatus, grossAmount)
	return err
}

// GetPaymentReceiptImage retrieves a payment receipt image by ID
func (u *PaymentUsecase) GetPaymentReceiptImage(ctx context.Context, paymentID int) ([]byte, string, error) {
	// Get payment to validate it exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, "", fmt.Errorf("payment not found: %w", err)
	}

	if payment.ReceiptID == "" {
		return nil, "", errors.New("payment has no receipt")
	}

	// In a real implementation, we'd fetch the image from storage
	// For demonstration, we'll return dummy content or check for receipt_image in the database
	var content []byte
	var fileType string

	// Try to get receipt image from database if available
	receiptImage, receiptFileType, err := u.paymentRepo.GetReceiptImage(ctx, paymentID)
	if err == nil && len(receiptImage) > 0 {
		// Return the actual image from database
		return receiptImage, receiptFileType, nil
	}

	// Fallback to dummy content
	content = []byte("dummy receipt image content")
	fileType = payment.ReceiptFileType
	if fileType == "" {
		fileType = "image/jpeg" // Default if not specified
	}

	return content, fileType, nil
}

// GeneratePaymentReceiptThumbnail generates a thumbnail from a payment receipt
func (u *PaymentUsecase) GeneratePaymentReceiptThumbnail(ctx context.Context, paymentID int, width, height int) ([]byte, string, error) {
	// Get payment to validate it exists
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, "", fmt.Errorf("payment not found: %w", err)
	}

	if payment.ReceiptID == "" {
		return nil, "", errors.New("payment has no receipt")
	}

	// In a real implementation, we'd generate a thumbnail from the original image
	// For demonstration, we'll return dummy content or check for thumbnail in the database
	var thumbnail []byte
	var fileType string

	// Try to get thumbnail from database if available
	thumbnailImage, receiptFileType, err := u.paymentRepo.GetReceiptThumbnail(ctx, paymentID)
	if err == nil && len(thumbnailImage) > 0 {
		// Return the actual thumbnail from database
		return thumbnailImage, receiptFileType, nil
	}

	// Fallback to dummy content
	thumbnail = []byte("dummy thumbnail content")
	fileType = payment.ReceiptFileType
	if fileType == "" {
		fileType = "image/jpeg" // Default if not specified
	}

	return thumbnail, fileType, nil
}
