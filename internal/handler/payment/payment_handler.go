package payment

import (
	"context"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PaymentUsecase defines the interface that payment usecase must implement
type PaymentUsecase interface {
	CreateMidtransPayment(ctx context.Context, bookingID int, amount float64) (*entity.Payment, error)
	CreateManualPayment(ctx context.Context, bookingID int, amount float64) (*entity.Payment, error)
	GetPaymentByID(ctx context.Context, paymentID int) (*entity.Payment, error)
	GetPayments(ctx context.Context, filter entity.PaymentFilter, page, limit int) ([]*entity.Payment, int, error)
	GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Payment, int, error)
	UpdatePaymentStatus(ctx context.Context, paymentID int, status entity.PaymentStatus, notes string, verifierID *int) error
	UploadPaymentProof(ctx context.Context, proof *entity.PaymentProof) error
	GetBookingPayments(ctx context.Context, bookingID int, status string) ([]*entity.Payment, error)
	GetPaymentStatistics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.PaymentStatisticData, error)
	HandleMidtransCallback(ctx context.Context, callback *entity.MidtransCallback) error
	CheckMidtransStatus(ctx context.Context, transactionID string) (*entity.MidtransStatus, error)
	CreateMidtransPaymentWithLink(ctx context.Context, bookingID int, amount float64) (*entity.Payment, string, error)
}

// PaymentHandler handles payment-related gRPC requests
type PaymentHandler struct {
	paymentUsecase PaymentUsecase
	base.UnimplementedPaymentServiceServer
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentUsecase PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{
		paymentUsecase: paymentUsecase,
	}
}

// CreatePayment implements the CreatePayment RPC method
func (h *PaymentHandler) CreatePayment(ctx context.Context, req *base.CreatePaymentRequest) (*base.CreatePaymentResponse, error) {
	// Validate required fields
	if req.BookingId == 0 {
		return nil, fmt.Errorf("booking ID is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}
	if req.PaymentMethod == "" {
		return nil, fmt.Errorf("payment method is required")
	}

	var payment *entity.Payment
	var err error
	var paymentURL string

	// Handle different payment methods
	switch req.PaymentMethod {
	case "midtrans":
		// CreateMidtransPaymentWithLink will:
		// 1. Create payment record
		// 2. Generate Midtrans payment link
		// 3. Update payment record with payment URL
		payment, paymentURL, err = h.paymentUsecase.CreateMidtransPaymentWithLink(ctx, int(req.BookingId), req.Amount)
		if err != nil {
			return nil, fmt.Errorf("failed to create Midtrans payment: %v", err)
		}

	case "manual":
		payment, err = h.paymentUsecase.CreateManualPayment(ctx, int(req.BookingId), req.Amount)
		if err != nil {
			return nil, fmt.Errorf("failed to create manual payment: %v", err)
		}

	default:
		return nil, fmt.Errorf("unsupported payment method: %s", req.PaymentMethod)
	}

	// Convert entity to proto response
	paymentProto := &base.Payment{
		PaymentId:      int32(payment.PaymentID),
		BookingId:      int32(payment.BookingID),
		TenantId:       int32(payment.TenantID),
		InvoiceId:      int32(*payment.InvoiceID),
		Amount:         payment.Amount,
		Status:         string(payment.Status),
		PaymentMethod:  string(payment.PaymentMethod),
		PaymentChannel: payment.PaymentChannel,
		TransactionId:  payment.TransactionID,
		PaymentUrl:     payment.PaymentURL,
		Notes:          payment.Notes,
		CreatedAt:      timestamppb.New(payment.CreatedAt),
		UpdatedAt:      timestamppb.New(payment.UpdatedAt),
	}

	if payment.PaymentDate != nil {
		paymentProto.PaymentDate = timestamppb.New(*payment.PaymentDate)
	}

	if payment.VerifiedAt != nil {
		paymentProto.VerifiedAt = timestamppb.New(*payment.VerifiedAt)
	}

	if payment.VerifiedBy != nil {
		paymentProto.VerifiedBy = int32(*payment.VerifiedBy)
	}

	return &base.CreatePaymentResponse{
		Payment:    paymentProto,
		PaymentUrl: paymentURL, // URL halaman pembayaran Midtrans
		Status: &base.MessageStatusResponse{
			Message: "Payment created successfully",
			Status:  "success",
		},
	}, nil
}

// GetPayment implements the GetPayment RPC method
func (h *PaymentHandler) GetPayment(ctx context.Context, req *base.GetPaymentRequest) (*base.GetPaymentResponse, error) {
	// Validate request
	if req.PaymentId == 0 {
		return nil, fmt.Errorf("payment ID is required")
	}

	// Get payment details
	payment, err := h.paymentUsecase.GetPaymentByID(ctx, int(req.PaymentId))
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %v", err)
	}

	if payment == nil {
		return nil, fmt.Errorf("payment not found")
	}

	// Convert entity to proto response
	paymentProto := &base.Payment{
		PaymentId:      int32(payment.PaymentID),
		BookingId:      int32(payment.BookingID),
		TenantId:       int32(payment.TenantID),
		Amount:         payment.Amount,
		Status:         string(payment.Status),
		PaymentMethod:  string(payment.PaymentMethod),
		PaymentChannel: payment.PaymentChannel,
		TransactionId:  payment.TransactionID,
		PaymentUrl:     payment.PaymentURL,
		Notes:          payment.Notes,
		CreatedAt:      timestamppb.New(payment.CreatedAt),
		UpdatedAt:      timestamppb.New(payment.UpdatedAt),
	}

	if payment.PaymentDate != nil {
		paymentProto.PaymentDate = timestamppb.New(*payment.PaymentDate)
	}

	if payment.VerifiedAt != nil {
		paymentProto.VerifiedAt = timestamppb.New(*payment.VerifiedAt)
	}

	if payment.VerifiedBy != nil {
		paymentProto.VerifiedBy = int32(*payment.VerifiedBy)
	}

	return &base.GetPaymentResponse{
		Payment: paymentProto,
		Status: &base.MessageStatusResponse{
			Message: "Payment retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetPayments implements the GetPayments RPC method
func (h *PaymentHandler) GetPayments(ctx context.Context, req *base.GetPaymentsRequest) (*base.GetPaymentsResponse, error) {
	// Build payment filter
	filter := entity.PaymentFilter{
		Status:        req.Status,
		PaymentMethod: req.PaymentMethod,
	}

	if req.StartDate != nil {
		startDate := req.StartDate.AsTime()
		filter.StartDate = &startDate
	}

	if req.EndDate != nil {
		endDate := req.EndDate.AsTime()
		filter.EndDate = &endDate
	}

	// Get payments with pagination
	payments, totalCount, err := h.paymentUsecase.GetPayments(ctx, filter, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %v", err)
	}

	// Convert entities to proto messages
	paymentProtos := make([]*base.Payment, len(payments))
	for i, payment := range payments {
		paymentProtos[i] = &base.Payment{
			PaymentId:      int32(payment.PaymentID),
			BookingId:      int32(payment.BookingID),
			TenantId:       int32(payment.TenantID),
			Amount:         payment.Amount,
			Status:         string(payment.Status),
			PaymentMethod:  string(payment.PaymentMethod),
			PaymentChannel: payment.PaymentChannel,
			TransactionId:  payment.TransactionID,
			PaymentUrl:     payment.PaymentURL,
			Notes:          payment.Notes,
			CreatedAt:      timestamppb.New(payment.CreatedAt),
			UpdatedAt:      timestamppb.New(payment.UpdatedAt),
		}

		if payment.PaymentDate != nil {
			paymentProtos[i].PaymentDate = timestamppb.New(*payment.PaymentDate)
		}

		if payment.VerifiedAt != nil {
			paymentProtos[i].VerifiedAt = timestamppb.New(*payment.VerifiedAt)
		}

		if payment.VerifiedBy != nil {
			paymentProtos[i].VerifiedBy = int32(*payment.VerifiedBy)
		}
	}

	return &base.GetPaymentsResponse{
		Payments:   paymentProtos,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Message: "Payments retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetTenantPayments implements the GetTenantPayments RPC method
func (h *PaymentHandler) GetTenantPayments(ctx context.Context, req *base.GetTenantPaymentsRequest) (*base.GetPaymentsResponse, error) {
	// Validate request
	if req.TenantId == 0 {
		return nil, fmt.Errorf("tenant ID is required")
	}

	// Get tenant payments with pagination
	payments, totalCount, err := h.paymentUsecase.GetTenantPayments(
		ctx,
		int(req.TenantId),
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant payments: %v", err)
	}

	// Convert entities to proto messages
	paymentProtos := make([]*base.Payment, len(payments))
	for i, payment := range payments {
		paymentProtos[i] = &base.Payment{
			PaymentId:      int32(payment.PaymentID),
			BookingId:      int32(payment.BookingID),
			TenantId:       int32(payment.TenantID),
			Amount:         payment.Amount,
			Status:         string(payment.Status),
			PaymentMethod:  string(payment.PaymentMethod),
			PaymentChannel: payment.PaymentChannel,
			TransactionId:  payment.TransactionID,
			PaymentUrl:     payment.PaymentURL,
			Notes:          payment.Notes,
			CreatedAt:      timestamppb.New(payment.CreatedAt),
			UpdatedAt:      timestamppb.New(payment.UpdatedAt),
		}

		if payment.PaymentDate != nil {
			paymentProtos[i].PaymentDate = timestamppb.New(*payment.PaymentDate)
		}

		if payment.VerifiedAt != nil {
			paymentProtos[i].VerifiedAt = timestamppb.New(*payment.VerifiedAt)
		}

		if payment.VerifiedBy != nil {
			paymentProtos[i].VerifiedBy = int32(*payment.VerifiedBy)
		}
	}

	return &base.GetPaymentsResponse{
		Payments:   paymentProtos,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Message: "Tenant payments retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// UploadPaymentProof implements the UploadPaymentProof RPC method
func (h *PaymentHandler) UploadPaymentProof(ctx context.Context, req *base.UploadPaymentProofRequest) (*base.UploadPaymentProofResponse, error) {
	// Validate request
	if req.PaymentId == 0 {
		return nil, fmt.Errorf("payment ID is required")
	}
	if len(req.Content) == 0 {
		return nil, fmt.Errorf("file content is required")
	}
	if req.FileType == "" {
		return nil, fmt.Errorf("file type is required")
	}

	// Create payment proof entity
	proof := &entity.PaymentProof{
		PaymentID:         int(req.PaymentId),
		FileType:          req.FileType,
		FileName:          req.FileName,
		ImageContent:      req.Content,
		BankName:          req.BankName,
		AccountNumber:     req.AccountNumber,
		AccountHolderName: req.AccountHolderName,
		Notes:             req.Notes,
		UploadedAt:        time.Now(), // Set current time as upload time
	}

	if req.TransferDate != nil {
		transferDate := req.TransferDate.AsTime()
		proof.TransferDate = &transferDate
	}

	// Upload payment proof
	err := h.paymentUsecase.UploadPaymentProof(ctx, proof)
	if err != nil {
		return nil, fmt.Errorf("failed to upload payment proof: %v", err)
	}

	// Convert entity to proto message
	proofProto := &base.PaymentProof{
		ProofId:           int32(proof.ProofID),
		PaymentId:         int32(proof.PaymentID),
		FileUrl:           proof.FileURL,
		FileName:          proof.FileName,
		FileType:          proof.FileType,
		ImageContent:      proof.ImageContent,
		ThumbnailUrl:      proof.ThumbnailURL,
		BankName:          proof.BankName,
		AccountNumber:     proof.AccountNumber,
		AccountHolderName: proof.AccountHolderName,
		Notes:             proof.Notes,
		UploadedAt:        timestamppb.New(proof.UploadedAt),
	}

	if proof.TransferDate != nil {
		proofProto.TransferDate = timestamppb.New(*proof.TransferDate)
	}

	return &base.UploadPaymentProofResponse{
		PaymentProof: proofProto,
		Status: &base.MessageStatusResponse{
			Message: "Payment proof uploaded successfully",
			Status:  "success",
		},
	}, nil
}

// UpdatePaymentStatus implements the UpdatePaymentStatus RPC method
func (h *PaymentHandler) UpdatePaymentStatus(ctx context.Context, req *base.UpdatePaymentStatusRequest) (*base.UpdatePaymentStatusResponse, error) {
	// Validate request
	if req.PaymentId == 0 {
		return nil, fmt.Errorf("payment ID is required")
	}
	if req.Status == "" {
		return nil, fmt.Errorf("status is required")
	}

	// If verifier ID is provided and status is verified, include it
	var verifierID *int
	if req.VerifiedBy != 0 && req.Status == "verified" {
		id := int(req.VerifiedBy)
		verifierID = &id
	}

	// Update payment status
	err := h.paymentUsecase.UpdatePaymentStatus(
		ctx,
		int(req.PaymentId),
		entity.PaymentStatus(req.Status),
		req.Notes,
		verifierID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment status: %v", err)
	}

	return &base.UpdatePaymentStatusResponse{
		Status: &base.MessageStatusResponse{
			Message: "Payment status updated successfully",
			Status:  "success",
		},
	}, nil
}

// GetBookingPayments implements the GetBookingPayments RPC method
func (h *PaymentHandler) GetBookingPayments(ctx context.Context, req *base.GetBookingPaymentsRequest) (*base.GetPaymentsResponse, error) {
	// Validate request
	if req.BookingId == 0 {
		return nil, fmt.Errorf("booking ID is required")
	}

	// Get booking payments
	payments, err := h.paymentUsecase.GetBookingPayments(ctx, int(req.BookingId), req.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking payments: %v", err)
	}

	// Convert entities to proto messages
	paymentProtos := make([]*base.Payment, len(payments))
	for i, payment := range payments {
		paymentProtos[i] = &base.Payment{
			PaymentId:      int32(payment.PaymentID),
			BookingId:      int32(payment.BookingID),
			TenantId:       int32(payment.TenantID),
			Amount:         payment.Amount,
			Status:         string(payment.Status),
			PaymentMethod:  string(payment.PaymentMethod),
			PaymentChannel: payment.PaymentChannel,
			TransactionId:  payment.TransactionID,
			PaymentUrl:     payment.PaymentURL,
			Notes:          payment.Notes,
			CreatedAt:      timestamppb.New(payment.CreatedAt),
			UpdatedAt:      timestamppb.New(payment.UpdatedAt),
		}

		if payment.PaymentDate != nil {
			paymentProtos[i].PaymentDate = timestamppb.New(*payment.PaymentDate)
		}

		if payment.VerifiedAt != nil {
			paymentProtos[i].VerifiedAt = timestamppb.New(*payment.VerifiedAt)
		}

		if payment.VerifiedBy != nil {
			paymentProtos[i].VerifiedBy = int32(*payment.VerifiedBy)
		}
	}

	return &base.GetPaymentsResponse{
		Payments:   paymentProtos,
		TotalCount: int32(len(payments)),
		Status: &base.MessageStatusResponse{
			Message: "Booking payments retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetPaymentStatistics implements the GetPaymentStatistics RPC method
func (h *PaymentHandler) GetPaymentStatistics(ctx context.Context, req *base.PaymentStatisticsRequest) (*base.PaymentStatisticsResponse, error) {
	// Get start and end dates from request
	var startDate, endDate time.Time
	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	} else {
		// Default to first day of current month if not provided
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	} else {
		// Default to current time if not provided
		endDate = time.Now()
	}

	// Set default group by if not provided
	groupBy := req.GroupBy
	if groupBy == "" {
		groupBy = "daily"
	}

	// Get payment statistics
	stats, err := h.paymentUsecase.GetPaymentStatistics(ctx, startDate, endDate, groupBy)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment statistics: %v", err)
	}

	// Calculate totals
	var (
		totalAmount       float64
		verifiedAmount    float64
		pendingAmount     float64
		totalTransactions int
	)

	// Convert entities to proto messages
	statProtos := make([]*base.PaymentStatisticData, len(stats))
	for i, stat := range stats {
		statProtos[i] = &base.PaymentStatisticData{
			Period:           stat.Period,
			TotalAmount:      stat.TotalAmount,
			VerifiedAmount:   stat.VerifiedAmount,
			PendingAmount:    stat.PendingAmount,
			TransactionCount: int32(stat.TransactionCount),
			PaymentMethod:    stat.PaymentMethod,
		}

		totalAmount += stat.TotalAmount
		verifiedAmount += stat.VerifiedAmount
		pendingAmount += stat.PendingAmount
		totalTransactions += stat.TransactionCount
	}

	return &base.PaymentStatisticsResponse{
		Statistics:        statProtos,
		TotalAmount:       totalAmount,
		VerifiedAmount:    verifiedAmount,
		PendingAmount:     pendingAmount,
		TotalTransactions: int32(totalTransactions),
		Status: &base.MessageStatusResponse{
			Message: "Payment statistics retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// CheckMidtransPaymentStatus implements the CheckMidtransPaymentStatus RPC method
func (h *PaymentHandler) CheckMidtransPaymentStatus(ctx context.Context, req *base.CheckMidtransStatusRequest) (*base.CheckMidtransStatusResponse, error) {
	// Validate request
	if req.TransactionId == "" {
		return nil, fmt.Errorf("transaction ID is required")
	}

	// Check payment status with Midtrans
	status, err := h.paymentUsecase.CheckMidtransStatus(ctx, req.TransactionId)
	if err != nil {
		return nil, fmt.Errorf("failed to check Midtrans status: %v", err)
	}

	// Create payment detail proto message
	paymentDetail := &base.MidtransPaymentDetail{
		PaymentType: status.PaymentType,
		Bank:        status.Bank,
		VaNumber:    status.VANumber,
		BillKey:     status.BillKey,
		BillerCode:  status.BillerCode,
		CardType:    status.CardType,
	}

	return &base.CheckMidtransStatusResponse{
		Status:          status.Status,
		PaymentType:     status.PaymentType,
		TransactionTime: timestamppb.New(status.TransactionTime),
		GrossAmount:     status.GrossAmount,
		PaymentDetail:   paymentDetail,
		ResponseStatus: &base.MessageStatusResponse{
			Message: "Midtrans status checked successfully",
			Status:  "success",
		},
	}, nil
}

// HandleMidtransCallback implements the HandleMidtransCallback RPC method
func (h *PaymentHandler) HandleMidtransCallback(ctx context.Context, req *base.MidtransCallbackRequest) (*base.MessageStatusResponse, error) {
	// Convert request to callback entity
	callback := &entity.MidtransCallback{
		TransactionID:     req.TransactionId,
		OrderID:           req.OrderId,
		StatusCode:        req.StatusCode,
		StatusMessage:     req.StatusMessage,
		TransactionStatus: req.TransactionStatus,
		FraudStatus:       req.FraudStatus,
		PaymentType:       req.PaymentType,
		GrossAmount:       req.GrossAmount,
		SignatureKey:      req.SignatureKey,
	}

	if req.TransactionTime != nil {
		callback.TransactionTime = req.TransactionTime.AsTime()
	}

	// Handle Midtrans callback
	err := h.paymentUsecase.HandleMidtransCallback(ctx, callback)
	if err != nil {
		return nil, fmt.Errorf("failed to handle Midtrans callback: %v", err)
	}

	return &base.MessageStatusResponse{
		Message: "Midtrans callback processed successfully",
		Status:  "success",
	}, nil
}
