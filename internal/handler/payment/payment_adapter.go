package handler

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PaymentServiceAdapter adapts the HTTP payment handler for gRPC
type PaymentServiceAdapter struct {
	base.UnimplementedPaymentServiceServer
	handler *PaymentHandler
}

// NewPaymentServiceAdapter creates a new payment service adapter
func NewPaymentServiceAdapter(handler *PaymentHandler) *PaymentServiceAdapter {
	return &PaymentServiceAdapter{
		handler: handler,
	}
}

// CreatePayment handles request to create a new payment
func (a *PaymentServiceAdapter) CreatePayment(ctx context.Context, req *base.CreatePaymentRequest) (*base.CreatePaymentResponse, error) {
	if req.BookingId <= 0 || req.TenantId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Missing required fields: booking_id and tenant_id")
	}

	if req.Amount <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid amount")
	}

	paymentMethod := req.PaymentMethod
	if paymentMethod == "" {
		paymentMethod = "manual" // Default to manual payment
	}

	// Create payment via usecase
	payment, err := a.handler.paymentUsecase.CreatePayment(
		ctx,
		int(req.BookingId),
		int(req.TenantId),
		int(req.InvoiceId),
		req.Amount,
		paymentMethod,
		req.PaymentChannel,
		req.Notes,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create payment: %v", err)
	}

	// Convert to proto and return
	return &base.CreatePaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment created successfully",
		},
	}, nil
}

// GetPayment gets a payment by ID
func (a *PaymentServiceAdapter) GetPayment(ctx context.Context, req *base.GetPaymentRequest) (*base.GetPaymentResponse, error) {
	payment, err := a.handler.paymentUsecase.GetPayment(ctx, int(req.PaymentId))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get payment: %v", err)
	}

	return &base.GetPaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment retrieved successfully",
		},
	}, nil
}

// Additional methods to implement the interface would go here...
// For brevity, I've only implemented the essential methods

// Implementation example for GetPayments
func (a *PaymentServiceAdapter) GetPayments(ctx context.Context, req *base.GetPaymentsRequest) (*base.GetPaymentsResponse, error) {
	// We're not using the dates yet, but they could be used to filter payments
	// Commenting out for now to avoid unused variable warnings
	/*
		startDate, endDate := time.Time{}, time.Time{}
		if req.StartDate != nil {
			startDate = req.StartDate.AsTime()
		}
		if req.EndDate != nil {
			endDate = req.EndDate.AsTime()
		}
	*/

	// For now, ignoring date range and just using status
	payments, total, err := a.handler.paymentUsecase.GetPayments(
		ctx,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get payments: %v", err)
	}

	// Convert payments to proto
	protoPayments := make([]*base.Payment, len(payments))
	for i, payment := range payments {
		protoPayments[i] = payment.ToProto()
	}

	return &base.GetPaymentsResponse{
		Payments:   protoPayments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payments retrieved successfully",
		},
	}, nil
}

// A stub implementation - would need to implement all interface methods
func (a *PaymentServiceAdapter) GetTenantPayments(ctx context.Context, req *base.GetTenantPaymentsRequest) (*base.GetPaymentsResponse, error) {
	payments, total, err := a.handler.paymentUsecase.GetTenantPayments(
		ctx,
		int(req.TenantId),
		req.Status,
		int(req.Page),
		int(req.Limit),
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get tenant payments: %v", err)
	}

	// Convert payments to proto
	protoPayments := make([]*base.Payment, len(payments))
	for i, payment := range payments {
		protoPayments[i] = payment.ToProto()
	}

	return &base.GetPaymentsResponse{
		Payments:   protoPayments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant payments retrieved successfully",
		},
	}, nil
}

// UpdatePaymentStatus updates the status of a payment
func (a *PaymentServiceAdapter) UpdatePaymentStatus(ctx context.Context, req *base.UpdatePaymentStatusRequest) (*base.UpdatePaymentStatusResponse, error) {
	payment, err := a.handler.paymentUsecase.UpdatePaymentStatus(
		ctx,
		int(req.PaymentId),
		req.Status,
		int(req.VerifiedBy),
		req.Notes,
	)

	if err != nil {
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

// DeletePayment is not supported - stub implementation
func (a *PaymentServiceAdapter) DeletePayment(ctx context.Context, req *base.DeletePaymentRequest) (*base.MessageStatusResponse, error) {
	return &base.MessageStatusResponse{
		Status:  "error",
		Message: "Payment deletion is not supported",
	}, status.Errorf(codes.Unimplemented, "Payment deletion is not supported")
}

// GetInvoice retrieves an invoice by ID
func (a *PaymentServiceAdapter) GetInvoice(ctx context.Context, req *base.GetInvoiceRequest) (*base.GetInvoiceResponse, error) {
	invoice, err := a.handler.paymentUsecase.GetInvoice(ctx, int(req.InvoiceId))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get invoice: %v", err)
	}

	return &base.GetInvoiceResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice retrieved successfully",
		},
	}, nil
}

// GenerateInvoice generates a new invoice for a booking
func (a *PaymentServiceAdapter) GenerateInvoice(ctx context.Context, req *base.GenerateInvoiceRequest) (*base.GenerateInvoiceResponse, error) {
	var dueDate time.Time
	if req.DueDate != nil {
		dueDate = req.DueDate.AsTime()
	} else {
		dueDate = time.Now().AddDate(0, 0, 7) // Default to 7 days
	}

	invoice, err := a.handler.paymentUsecase.GenerateInvoice(
		ctx,
		int(req.BookingId),
		dueDate,
		req.Notes,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to generate invoice: %v", err)
	}

	return &base.GenerateInvoiceResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice generated successfully",
		},
	}, nil
}

// Other required method stubs would be implemented here
// For brevity, I've only shown key methods
