package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/handler/payment"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	usecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	"github.com/google/uuid"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

// Adapter to satisfy usecase.PaymentRepository interface for webhook usecase
type webhookPaymentRepoAdapter struct {
	inner *paymentRepo.PaymentRepository
}

func (a *webhookPaymentRepoAdapter) GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	payment, err := a.inner.FindByTransactionIDPattern(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}
	return payment, nil
}

func (a *webhookPaymentRepoAdapter) UpdatePaymentStatusByTransaction(ctx context.Context, transactionID, status string, paidAt *time.Time) error {
	payment, err := a.inner.FindByTransactionIDPattern(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}
	return a.inner.UpdateStatus(ctx, payment.PaymentID, status, paidAt)
}

func (a *webhookPaymentRepoAdapter) GetByID(ctx context.Context, paymentID string) (*entity.Payment, error) {
	// Convert string to int
	id, err := strconv.Atoi(paymentID)
	if err != nil {
		return nil, fmt.Errorf("invalid paymentID: %w", err)
	}
	return a.inner.GetByID(ctx, id)
}

// Adapter to satisfy usecase.InvoiceRepository interface for webhook usecase
type webhookInvoiceRepoAdapter struct {
	inner *paymentRepo.InvoiceRepository
}

func (a *webhookInvoiceRepoAdapter) UpdateStatus(ctx context.Context, invoiceID, status, transactionID string, paidAt *time.Time) error {
	// Convert string to int
	id, err := strconv.Atoi(invoiceID)
	if err != nil {
		return fmt.Errorf("invalid invoiceID: %w", err)
	}
	return a.inner.UpdateStatus(ctx, id, status, transactionID, paidAt)
}

// PaymentService manages payment operations
type PaymentService struct {
	db              *sql.DB
	config          *config.AppConfig
	paymentHandler  *payment.PaymentHandler
	paymentRepo     *paymentRepo.PaymentRepository
	invoiceRepo     *paymentRepo.InvoiceRepository
	paymentLinkRepo *paymentRepo.PaymentLinkRepository
	roomRepo        *roomRepo.RoomRepository
}

// NewPaymentService creates a new payment service
func NewPaymentService(
	db *sql.DB,
	config *config.AppConfig,
	paymentRepository *paymentRepo.PaymentRepository,
	invoiceRepository *paymentRepo.InvoiceRepository,
	paymentLinkRepository *paymentRepo.PaymentLinkRepository,
	roomRepository *roomRepo.RoomRepository,
	paymentUsecase usecase.PaymentUsecase,
	invoiceUsecase usecase.InvoiceUsecase,
) *PaymentService {
	// Create adapters to satisfy the webhook usecase interfaces
	paymentAdapter := &webhookPaymentRepoAdapter{inner: paymentRepository}
	invoiceAdapter := &webhookInvoiceRepoAdapter{inner: invoiceRepository}

	// Initialize webhook usecase with adapted repositories
	webhookUsecase := usecase.NewWebhookUsecase(
		paymentAdapter,
		invoiceAdapter,
	)

	// Use interface conversion with an explicit check to ensure interface compliance
	var webhookUsecaseIface usecase.WebhookUsecase
	webhookUsecaseIface, ok := interface{}(webhookUsecase).(usecase.WebhookUsecase)
	if !ok {
		panic("webhookUsecase does not implement usecase.WebhookUsecase interface")
	}

	paymentHandler := payment.NewPaymentHandler(paymentUsecase, invoiceUsecase, paymentUsecase, webhookUsecaseIface)

	// Assert to *payment.PaymentHandler if NewPaymentHandler returns an interface
	actualHandler, ok := paymentHandler.(*payment.PaymentHandler)
	if !ok {
		panic("paymentHandler is not of type *payment.PaymentHandler")
	}

	return &PaymentService{
		db:              db,
		config:          config,
		paymentHandler:  actualHandler,
		paymentRepo:     paymentRepository,
		invoiceRepo:     invoiceRepository,
		paymentLinkRepo: paymentLinkRepository,
		roomRepo:        roomRepository,
	}
}

// RegisterGRPCService registers the payment service with a gRPC server
func (s *PaymentService) RegisterGRPCService(server *grpc.Server) {
	// Implementation depends on your proto definition
	// base.RegisterPaymentServiceServer(server, s.paymentHandler)
}

// RegisterHTTPHandlers registers the payment service with a gRPC-Gateway mux
func (s *PaymentService) RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error {
	// Create a context if not provided
	if ctx == nil {
		ctx = context.Background()
	}

	// Now call with the correct argument count
	return s.paymentHandler.RegisterHTTPHandlers(ctx, mux)
}

// GetPaymentHandler returns the payment handler for use in other services
func (s *PaymentService) GetPaymentHandler() *payment.PaymentHandler {
	return s.paymentHandler
}

// CreatePaymentWithMidtrans creates a payment using Midtrans payment link
func (s *PaymentService) CreatePaymentWithMidtrans(ctx context.Context, invoiceID int, roomID int) (*entity.Payment, *entity.PaymentLink, error) {
	// Get room to determine classification and rental type
	room, err := s.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get room details: %w", err)
	}

	// Get payment link based on room classification and rental type
	paymentLink, err := s.paymentLinkRepo.GetByClassificationAndRentalType(
		ctx,
		room.ClassificationID,
		room.RentalTypeID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get payment link: %w", err)
	}

	// Get invoice to verify amount
	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Create payment record
	payment := &entity.Payment{
		InvoiceID:      invoiceID,
		Amount:         invoice.Amount,
		MethodID:       1, // Assuming 1 is Midtrans
		PaymentMethod:  "midtrans",
		PaymentChannel: "payment_link",
		TransactionID:  fmt.Sprintf("TRANS-%s-%s", paymentLink.OrderID, uuid.NewString()[:8]),
		Status:         "pending",
		PaymentURL:     paymentLink.URL,
		Provider:       "midtrans",
		ExpiryTime:     time.Now().Add(24 * time.Hour), // 24-hour expiration
	}

	// Save payment to database
	err = s.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Update invoice with payment link
	err = s.invoiceRepo.UpdatePaymentLink(ctx, invoiceID, paymentLink.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update invoice with payment link: %w", err)
	}

	// Update the last payment ID for the invoice
	err = s.invoiceRepo.UpdateLastPaymentID(ctx, invoiceID, payment.PaymentID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update last payment ID: %w", err)
	}

	return payment, paymentLink, nil
}

// CreateManualPayment creates a manual payment record
func (s *PaymentService) CreateManualPayment(ctx context.Context, invoiceID int, methodID int, receiptID string, fileType string) (*entity.Payment, error) {
	// Get invoice to verify amount
	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// Create payment record
	payment := &entity.Payment{
		InvoiceID:       invoiceID,
		Amount:          invoice.Amount,
		MethodID:        methodID,
		PaymentMethod:   "manual_upload",
		TransactionID:   fmt.Sprintf("MANUAL-%s-%d", uuid.NewString()[:8], invoiceID),
		Status:          "waiting_approval",
		Provider:        "manual",
		ReceiptID:       receiptID,
		ReceiptFileType: fileType,
		Notes:           "Waiting for manual verification",
	}

	// Save payment to database
	err = s.paymentRepo.Create(ctx, payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Update the last payment ID for the invoice
	err = s.invoiceRepo.UpdateLastPaymentID(ctx, invoiceID, payment.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to update last payment ID: %w", err)
	}

	return payment, nil
}

// GetPaymentByID gets a payment by ID
func (s *PaymentService) GetPaymentByID(ctx context.Context, paymentID int) (*entity.Payment, error) {
	return s.paymentRepo.GetByID(ctx, paymentID)
}

// GetPaymentMethods gets all available payment methods
func (s *PaymentService) GetPaymentMethods(ctx context.Context) ([]*entity.PaymentMethod, error) {
	// This would typically call a repository method
	// For simplicity, we're hardcoding the values here
	return []*entity.PaymentMethod{
		{MethodID: 1, Name: "midtrans"},
		{MethodID: 2, Name: "manual_upload"},
	}, nil
}

// GetPaymentLinkByRoomID gets a payment link for a specific room
func (s *PaymentService) GetPaymentLinkByRoomID(ctx context.Context, roomID int) (*entity.PaymentLink, error) {
	return s.paymentLinkRepo.GetByRoomID(ctx, roomID)
}

// ApproveManualPayment approves a manual payment
func (s *PaymentService) ApproveManualPayment(ctx context.Context, paymentID int, notes string) (*entity.Payment, error) {
	// Get the payment
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	if payment.Status != "waiting_approval" {
		return nil, errors.New("only payments with 'waiting_approval' status can be approved")
	}

	// Set payment as successful
	now := time.Now()
	err = s.paymentRepo.UpdateStatusWithNotes(ctx, paymentID, "success", &now, notes)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Update the invoice status
	err = s.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, "paid", "", &now)
	if err != nil {
		return nil, fmt.Errorf("failed to update invoice status: %w", err)
	}

	// Get the updated payment
	updatedPayment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// RejectManualPayment rejects a manual payment
func (s *PaymentService) RejectManualPayment(ctx context.Context, paymentID int, reason string) (*entity.Payment, error) {
	// Get the payment
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	if payment.Status != "waiting_approval" {
		return nil, errors.New("only payments with 'waiting_approval' status can be rejected")
	}

	// Set payment as failed
	notes := fmt.Sprintf("Payment rejected: %s", reason)
	err = s.paymentRepo.UpdateStatusWithNotes(ctx, paymentID, "failed", nil, notes)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Get the updated payment
	updatedPayment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

// HandleMidtransCallback processes callbacks from Midtrans
func (s *PaymentService) HandleMidtransCallback(ctx context.Context, orderID, transactionStatus, fraudStatus string, grossAmount float64) error {
	// Find payment by matching transaction ID pattern (using the orderID part)
	payment, err := s.paymentRepo.FindByTransactionIDPattern(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to find payment with order ID %s: %w", orderID, err)
	}

	// Validate the amount
	if payment.Amount != grossAmount {
		return fmt.Errorf("amount mismatch: expected %f, got %f", payment.Amount, grossAmount)
	}

	now := time.Now()
	var paymentStatus string

	// Map Midtrans transaction status to our payment status
	switch transactionStatus {
	case "capture", "settlement":
		paymentStatus = "success"

		// Update invoice status as well
		err = s.invoiceRepo.UpdateStatus(ctx, payment.InvoiceID, "paid", orderID, &now)
		if err != nil {
			return fmt.Errorf("failed to update invoice status: %w", err)
		}

	case "pending":
		paymentStatus = "pending"
	case "deny", "cancel", "expire", "failure":
		paymentStatus = "failed"
	default:
		paymentStatus = "unknown"
	}

	// Update payment status
	notes := fmt.Sprintf("Midtrans callback: status=%s, fraud=%s", transactionStatus, fraudStatus)
	err = s.paymentRepo.UpdateStatusWithNotes(ctx, payment.PaymentID, paymentStatus, &now, notes)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}

// GenerateInvoiceWithPaymentLink creates an invoice and associates it with a payment link
func (s *PaymentService) GenerateInvoiceWithPaymentLink(ctx context.Context, bookingID int, methodID int) (*entity.Invoice, *entity.PaymentLink, error) {
	// Get booking details (includes room information)
	// This would typically call a booking repository
	// For now, we'll assume a method like this exists
	booking, err := s.getBookingWithRoom(ctx, bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Generate invoice number
	invoiceNo := fmt.Sprintf("INV-%s-%d", time.Now().Format("20060102"), bookingID)

	// Create invoice record
	var paymentMethod string
	if methodID == 1 {
		paymentMethod = "midtrans"
	} else {
		paymentMethod = "manual_upload"
	}
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		MethodID:      methodID,
		PaymentMethod: paymentMethod,
		InvoiceNo:     invoiceNo,
		IssuedAt:      time.Now(),
		DueDate:       time.Now().Add(7 * 24 * time.Hour), // 7 days due date
		Amount:        booking.TotalAmount,
		Status:        "pending",
	}

	// Save invoice
	err = s.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	// If using Midtrans, get payment link
	var paymentLink *entity.PaymentLink
	if methodID == 1 { // Midtrans
		paymentLink, err = s.paymentLinkRepo.GetByClassificationAndRentalType(
			ctx,
			booking.Room.ClassificationID,
			booking.Room.RentalTypeID,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get payment link: %w", err)
		}

		// Update invoice with payment link
		err = s.invoiceRepo.UpdatePaymentLink(ctx, invoice.InvoiceID, paymentLink.URL)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to update invoice with payment link: %w", err)
		}

		// Create initial payment record
		payment := &entity.Payment{
			InvoiceID:      invoice.InvoiceID,
			Amount:         invoice.Amount,
			MethodID:       methodID,
			PaymentMethod:  "midtrans",
			PaymentChannel: "payment_link",
			TransactionID:  fmt.Sprintf("TRANS-%s-%s", paymentLink.OrderID, uuid.NewString()[:8]),
			Status:         "pending",
			PaymentURL:     paymentLink.URL,
			Provider:       "midtrans",
			ExpiryTime:     time.Now().Add(24 * time.Hour), // 24-hour expiration
		}

		err = s.paymentRepo.Create(ctx, payment)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create payment: %w", err)
		}

		// Update the last payment ID for the invoice
		err = s.invoiceRepo.UpdateLastPaymentID(ctx, invoice.InvoiceID, payment.PaymentID)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to update last payment ID: %w", err)
		}
	}

	// Reload invoice to get all fields
	finalInvoice, err := s.invoiceRepo.GetByID(ctx, invoice.InvoiceID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to reload invoice: %w", err)
	}

	return finalInvoice, paymentLink, nil
}

// TODO: This method would be implemented to fetch booking with room details
func (s *PaymentService) getBookingWithRoom(_ context.Context, _ int) (*entity.Booking, error) {
	// This would be implemented with actual repository calls
	// For now, we'll return an error to indicate it's not implemented
	return nil, errors.New("getBookingWithRoom not implemented")
}
