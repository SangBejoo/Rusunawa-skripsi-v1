package payment

import (
	"context"
	"strconv"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RegisterHTTPHandlers registers the payment handler with a gRPC-Gateway mux
func (h *PaymentHandler) RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error {
	// Register payment service handlers
	// This is a placeholder - actual implementation depends on your proto definition
	// return base.RegisterPaymentServiceHandlerServer(ctx, mux, h)
	return nil
}

// CreatePayment handles the creation of a new payment
func (h *PaymentHandler) CreatePayment(ctx context.Context, req *base.CreatePaymentRequest) (*base.CreatePaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreatePayment", "handler")
	defer span.End()

	// Validate request
	if req.InvoiceId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invoice ID is required")
	}

	// Use the method_id for payment method
	if req.MethodId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "method_id is required")
	}

	// Convert the method_id to string for the usecase
	paymentMethod := strconv.Itoa(int(req.MethodId))

	// Create the payment
	payment, err := h.paymentUsecase.CreatePayment(
		ctx,
		int(req.InvoiceId),
		paymentMethod,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to create payment: %v", err)
	}

	return &base.CreatePaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment initiated successfully",
		},
	}, nil
}

// GetPayment retrieves a payment by ID
func (h *PaymentHandler) GetPayment(ctx context.Context, req *base.GetPaymentRequest) (*base.GetPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetPayment", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}

	// Get the payment
	payment, err := h.paymentUsecase.GetPayment(ctx, int(req.PaymentId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get payment: %v", err)
	}

	return &base.GetPaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment retrieved successfully",
		},
	}, nil
}

// GetPaymentByInvoice retrieves a payment by invoice ID
func (h *PaymentHandler) GetPaymentByInvoice(ctx context.Context, req *base.GetPaymentByInvoiceRequest) (*base.GetPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetPaymentByInvoice", "handler")
	defer span.End()

	// Validate request
	if req.InvoiceId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invoice ID is required")
	}

	// Get the payment
	payment, err := h.paymentUsecase.GetPaymentByInvoice(ctx, int(req.InvoiceId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get payment: %v", err)
	}

	return &base.GetPaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment retrieved successfully",
		},
	}, nil
}

// UpdatePaymentStatus updates the status of a payment
func (h *PaymentHandler) UpdatePaymentStatus(ctx context.Context, req *base.UpdatePaymentStatusRequest) (*base.UpdatePaymentStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdatePaymentStatus", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if req.Status == "" {
		return nil, status.Error(codes.InvalidArgument, "status is required")
	}

	// Update the payment status
	payment, err := h.paymentUsecase.UpdatePaymentStatus(
		ctx,
		int(req.PaymentId),
		req.Status,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to update payment status: %v", err)
	}

	return &base.UpdatePaymentStatusResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment status updated successfully",
		},
	}, nil
}

// HandlePaymentCallback handles payment gateway callbacks
func (h *PaymentHandler) HandlePaymentCallback(ctx context.Context, req *base.PaymentCallbackRequest) (*base.PaymentCallbackResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.HandlePaymentCallback", "handler")
	defer span.End()

	// Validate request
	if req.TransactionId == "" {
		return nil, status.Error(codes.InvalidArgument, "transaction ID is required")
	}
	if req.Status == "" {
		return nil, status.Error(codes.InvalidArgument, "status is required")
	}

	// Process the callback
	payment, err := h.paymentUsecase.HandlePaymentCallback(
		ctx,
		req.TransactionId,
		req.Status,
		req.Amount,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to process payment callback: %v", err)
	}

	return &base.PaymentCallbackResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment callback processed successfully",
		},
	}, nil
}

// GetTenantPayments retrieves payments for a specific tenant
func (h *PaymentHandler) GetTenantPayments(ctx context.Context, req *base.GetTenantPaymentsRequest) (*base.GetPaymentsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenantPayments", "handler")
	defer span.End()

	// Validate request - change string check to int32 check
	if req.TenantId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}

	// Convert tenant ID from int32 to string
	tenantIDStr := strconv.Itoa(int(req.TenantId))

	// Get tenant payments with converted ID
	payments, total, err := h.paymentUsecase.GetTenantPayments(
		ctx,
		tenantIDStr,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get tenant payments: %v", err)
	}

	// Convert to proto
	paymentList := entity.PaymentList(payments)

	return &base.GetPaymentsResponse{
		Payments:   paymentList.ToProto(),
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant payments retrieved successfully",
		},
	}, nil
}

// UploadManualPaymentReceipt uploads a receipt for manual payment
func (h *PaymentHandler) UploadManualPaymentReceipt(ctx context.Context, req *base.UploadManualPaymentReceiptRequest) (*base.UploadManualPaymentReceiptResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UploadManualPaymentReceipt", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if len(req.ReceiptImage) == 0 {
		return nil, status.Error(codes.InvalidArgument, "receipt image is required")
	}
	if req.FileType == "" {
		return nil, status.Error(codes.InvalidArgument, "file type is required")
	}

	// Upload receipt
	payment, err := h.paymentUsecase.UploadManualPaymentReceipt(
		ctx,
		int(req.PaymentId),
		req.ReceiptImage,
		req.FileType,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to upload receipt: %v", err)
	}

	return &base.UploadManualPaymentReceiptResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Receipt uploaded successfully and waiting for admin approval",
		},
	}, nil
}

// ApproveManualPayment approves or rejects a manual payment
func (h *PaymentHandler) ApproveManualPayment(ctx context.Context, req *base.ApproveManualPaymentRequest) (*base.ApproveManualPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ApproveManualPayment", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if req.AdminId == "" {
		return nil, status.Error(codes.InvalidArgument, "admin ID is required")
	}

	// Approve payment
	payment, err := h.paymentUsecase.ApproveManualPayment(
		ctx,
		int(req.PaymentId),
		req.Approved,
		req.AdminId,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to approve payment: %v", err)
	}

	statusMsg := "Payment rejected"
	if req.Approved {
		statusMsg = "Payment approved successfully"
	}

	return &base.ApproveManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: statusMsg,
		},
	}, nil
}

// RejectManualPayment handles the rejection of a manual payment
func (h *PaymentHandler) RejectManualPayment(ctx context.Context, req *base.RejectManualPaymentRequest) (*base.RejectManualPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.RejectManualPayment", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if req.AdminId == "" {
		return nil, status.Error(codes.InvalidArgument, "admin ID is required")
	}
	if req.Reason == "" {
		return nil, status.Error(codes.InvalidArgument, "rejection reason is required")
	}

	// Reject payment
	err := h.paymentUsecase.RejectManualPayment(
		ctx,
		int(req.PaymentId),
		req.Reason,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to reject payment: %v", err)
	}

	return &base.RejectManualPaymentResponse{
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment rejected successfully",
		},
	}, nil
}

// CheckMidtransPaymentStatus checks the status of a Midtrans payment
func (h *PaymentHandler) CheckMidtransPaymentStatus(ctx context.Context, req *base.CheckMidtransPaymentStatusRequest) (*base.CheckMidtransPaymentStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CheckMidtransPaymentStatus", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}

	// Check payment status
	payment, err := h.paymentUsecase.CheckMidtransPaymentStatus(
		ctx,
		int(req.PaymentId),
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to check payment status: %v", err)
	}

	return &base.CheckMidtransPaymentStatusResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment status checked successfully",
		},
	}, nil
}

// CheckPaymentStatus checks the status of any payment (Midtrans or manual)
func (h *PaymentHandler) CheckPaymentStatus(ctx context.Context, req *base.CheckMidtransPaymentStatusRequest) (*base.CheckMidtransPaymentStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CheckPaymentStatus", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}

	// Check payment status
	payment, err := h.paymentUsecase.CheckPaymentStatus(
		ctx,
		int(req.PaymentId),
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to check payment status: %v", err)
	}

	return &base.CheckMidtransPaymentStatusResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment status checked successfully",
		},
	}, nil
}

// GetRevenueAnalytics returns payment analytics data for the dashboard
func (h *PaymentHandler) GetRevenueAnalytics(ctx context.Context, req *base.RevenueAnalyticsRequest) (*base.RevenueAnalyticsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRevenueAnalytics", "handler")
	defer span.End()

	// Set default grouping if not provided
	groupBy := req.GroupBy
	if groupBy == "" {
		groupBy = "monthly"
	}

	// Set default dates if not provided
	startDate := time.Now().AddDate(0, -6, 0) // Default to 6 months ago
	endDate := time.Now()

	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	}

	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	}

	// Get analytics data
	analytics, err := h.paymentUsecase.GeneratePaymentAnalytics(
		ctx,
		startDate,
		endDate,
		groupBy,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to generate revenue analytics: %v", err)
	}

	// Calculate totals and averages
	var totalRevenue float64
	for _, data := range analytics {
		totalRevenue += data.PaidAmount
	}

	var averageRevenue float64
	if len(analytics) > 0 {
		averageRevenue = totalRevenue / float64(len(analytics))
	}

	// Calculate growth rate (comparing to previous period)
	var growthRate float64
	if len(analytics) >= 2 {
		currentPeriodRevenue := analytics[len(analytics)-1].PaidAmount
		previousPeriodRevenue := analytics[len(analytics)-2].PaidAmount

		if previousPeriodRevenue > 0 {
			growthRate = (currentPeriodRevenue - previousPeriodRevenue) / previousPeriodRevenue * 100
		}
	}

	return &base.RevenueAnalyticsResponse{
		RevenueData:    entity.PaymentAnalyticsList(analytics).ToProto(),
		TotalRevenue:   totalRevenue,
		AverageRevenue: averageRevenue,
		GrowthRate:     growthRate,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Revenue analytics retrieved successfully",
		},
	}, nil
}
