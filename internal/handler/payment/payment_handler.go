package payment

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreatePayment handles the creation of a new payment
func (h *PaymentHandler) CreatePayment(ctx context.Context, req *base.CreatePaymentRequest) (*base.CreatePaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreatePayment", "handler")
	defer span.End()

	// Validate request
	if req.InvoiceId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invoice ID is required")
	}
	if req.PaymentMethod == "" {
		return nil, status.Error(codes.InvalidArgument, "payment method is required")
	}

	// Create the payment
	payment, err := h.paymentUsecase.CreatePayment(
		ctx,
		int(req.InvoiceId),
		req.PaymentMethod,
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

	// Validate request
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}

	// Get tenant payments
	payments, total, err := h.paymentUsecase.GetTenantPayments(
		ctx,
		req.TenantId,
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
