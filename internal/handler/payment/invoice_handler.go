package payment

import (
	"context"
	"strconv"
	"time"

	// Add strconv import for int to string conversion
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PaymentHandler handles payment-related RPCs

// CreateInvoice implements the CreateInvoice RPC method
func (h *PaymentHandler) CreateInvoice(ctx context.Context, req *base.CreateInvoiceRequest) (*base.CreateInvoiceResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateInvoice", "handler")
	defer span.End()

	// Convert proto int32 to int
	bookingID := int(req.BookingId)

	var dueDate *time.Time
	if req.DueDate != nil {
		t := req.DueDate.AsTime()
		dueDate = &t
	}

	// Call the usecase
	var dueDateValue time.Time
	if dueDate != nil {
		dueDateValue = *dueDate
	}
	invoice, err := h.invoiceUsecase.CreateInvoice(ctx, bookingID, req.PaymentMethod, req.Amount, dueDateValue)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to create invoice: %v", err)
	}

	return &base.CreateInvoiceResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice created successfully",
		},
	}, nil
}

// GetInvoice implements the GetInvoice RPC method
func (h *PaymentHandler) GetInvoice(ctx context.Context, req *base.GetInvoiceRequest) (*base.GetInvoiceResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetInvoice", "handler")
	defer span.End()

	// Convert proto int32 to int
	invoiceID := int(req.InvoiceId)

	// Call the usecase
	invoice, err := h.invoiceUsecase.GetInvoice(ctx, invoiceID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Invoice not found: %v", err)
	}

	return &base.GetInvoiceResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice retrieved successfully",
		},
	}, nil
}

// GetInvoices implements the GetInvoices RPC method
func (h *PaymentHandler) GetInvoices(ctx context.Context, req *base.GetInvoicesRequest) (*base.GetInvoicesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetInvoices", "handler")
	defer span.End()

	// Call the usecase with proper pagination
	invoices, total, err := h.invoiceUsecase.GetInvoices(
		ctx,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve invoices: %v", err)
	}

	// Convert to proto invoices
	protoInvoices := make([]*base.Invoice, len(invoices))
	for i, invoice := range invoices {
		protoInvoices[i] = invoice.ToProto()
	}

	return &base.GetInvoicesResponse{
		Invoices:   protoInvoices,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoices retrieved successfully",
		},
	}, nil
}

// GetTenantInvoices implements the GetTenantInvoices RPC method
func (h *PaymentHandler) GetTenantInvoices(ctx context.Context, req *base.GetTenantInvoicesRequest) (*base.GetInvoicesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenantInvoices", "handler")
	defer span.End()

	// Convert proto int32 to int
	tenantID := int(req.TenantId)

	// Call the usecase
	invoices, total, err := h.invoiceUsecase.GetTenantInvoices(
		ctx,
		tenantID,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve tenant invoices: %v", err)
	}

	// Convert to proto invoices
	protoInvoices := make([]*base.Invoice, len(invoices))
	for i, invoice := range invoices {
		protoInvoices[i] = invoice.ToProto()
	}

	return &base.GetInvoicesResponse{
		Invoices:   protoInvoices,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant invoices retrieved successfully",
		},
	}, nil
}

// UpdateInvoiceStatus implements the UpdateInvoiceStatus RPC method
func (h *PaymentHandler) UpdateInvoiceStatus(ctx context.Context, req *base.UpdateInvoiceStatusRequest) (*base.UpdateInvoiceStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateInvoiceStatus", "handler")
	defer span.End()

	// Convert proto int32 to int
	invoiceID := int(req.InvoiceId)

	var paidAt *time.Time
	if req.PaidAt != nil {
		t := req.PaidAt.AsTime()
		paidAt = &t
	}

	// Call the usecase
	midtransPaymentId := req.MidtransPaymentId
	if midtransPaymentId == "" {
		midtransPaymentId = ""
	}
	invoice, err := h.invoiceUsecase.UpdateInvoiceStatus(
		ctx,
		invoiceID,
		req.Status,
		&midtransPaymentId,
		paidAt,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update invoice status: %v", err)
	}

	return &base.UpdateInvoiceStatusResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice status updated successfully",
		},
	}, nil
}

// UploadPaymentReceipt implements the UploadPaymentReceipt RPC method
func (h *PaymentHandler) UploadPaymentReceipt(ctx context.Context, req *base.UploadPaymentReceiptRequest) (*base.UploadPaymentReceiptResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UploadPaymentReceipt", "handler")
	defer span.End()

	// Convert uploaded_by_id to int if not empty
	if req.UploadedById != "" {
		if _, err := strconv.Atoi(req.UploadedById); err != nil {
			apm.CaptureError(ctx, err).Send()
			return nil, status.Errorf(codes.InvalidArgument, "Invalid uploader ID: %v", err)
		}
	}

	// You need to construct a *multipart.FileHeader from the request data.
	// This is a placeholder; in a real HTTP handler, you'd get this from the HTTP request.
	// Here, we'll return an error since we can't construct *multipart.FileHeader from proto request.
	apm.CaptureError(ctx, status.Errorf(codes.InvalidArgument, "Cannot construct *multipart.FileHeader from proto request")).Send()
	return nil, status.Errorf(codes.InvalidArgument, "Cannot construct *multipart.FileHeader from proto request")
}
