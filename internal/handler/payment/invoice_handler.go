package payment

import (
	"context"
	"strconv" // Add strconv import for int to string conversion
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CreateInvoice implements the CreateInvoice RPC method
func (h *PaymentHandler) CreateInvoice(ctx context.Context, req *base.CreateInvoiceRequest) (*base.CreateInvoiceResponse, error) {
	// Parse timestamps
	dueDate := req.DueDate.AsTime()

	// Call usecase with individual parameters instead of entity
	createdInvoice, err := h.invoiceUsecase.CreateInvoice(
		ctx,
		int(req.BookingId),
		req.PaymentMethod,
		req.Amount,
		dueDate,
	)
	if err != nil {
		return &base.CreateInvoiceResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	invoiceProto := entityToProtoInvoice(createdInvoice)

	return &base.CreateInvoiceResponse{
		Invoice: invoiceProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice created successfully",
		},
	}, nil
}

// GetInvoice implements the GetInvoice RPC method
func (h *PaymentHandler) GetInvoice(ctx context.Context, req *base.GetInvoiceRequest) (*base.GetInvoiceResponse, error) {
	// Call usecase
	invoice, err := h.invoiceUsecase.GetInvoice(ctx, int(req.InvoiceId))
	if err != nil {
		return &base.GetInvoiceResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	invoiceProto := entityToProtoInvoice(invoice)

	return &base.GetInvoiceResponse{
		Invoice: invoiceProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice retrieved successfully",
		},
	}, nil
}

// GetInvoices implements the GetInvoices RPC method
func (h *PaymentHandler) GetInvoices(ctx context.Context, req *base.GetInvoicesRequest) (*base.GetInvoicesResponse, error) {
	// Call usecase
	invoices, totalCount, err := h.invoiceUsecase.GetInvoices(
		ctx,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetInvoicesResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	invoicesProto := make([]*base.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		invoicesProto = append(invoicesProto, entityToProtoInvoice(invoice))
	}

	return &base.GetInvoicesResponse{
		Invoices:   invoicesProto,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoices retrieved successfully",
		},
	}, nil
}

// GetTenantInvoices implements the GetTenantInvoices RPC method
func (h *PaymentHandler) GetTenantInvoices(ctx context.Context, req *base.GetTenantInvoicesRequest) (*base.GetInvoicesResponse, error) {
	// Convert tenant ID from int32 to string
	tenantIDStr := strconv.Itoa(int(req.TenantId))

	// Call usecase
	invoices, totalCount, err := h.invoiceUsecase.GetTenantInvoices(
		ctx,
		tenantIDStr, // Using the converted string ID now
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetInvoicesResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	invoicesProto := make([]*base.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		invoicesProto = append(invoicesProto, entityToProtoInvoice(invoice))
	}

	return &base.GetInvoicesResponse{
		Invoices:   invoicesProto,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant invoices retrieved successfully",
		},
	}, nil
}

// UpdateInvoiceStatus implements the UpdateInvoiceStatus RPC method
func (h *PaymentHandler) UpdateInvoiceStatus(ctx context.Context, req *base.UpdateInvoiceStatusRequest) (*base.UpdateInvoiceStatusResponse, error) {
	// Parse optional fields
	var paidAt *time.Time
	var midtransPaymentID *string

	if req.PaidAt != nil {
		t := req.PaidAt.AsTime()
		paidAt = &t
	}

	if req.MidtransPaymentId != "" {
		mid := req.MidtransPaymentId
		midtransPaymentID = &mid
	}

	// Call usecase with proper parameter types
	invoice, err := h.invoiceUsecase.UpdateInvoiceStatus(
		ctx,
		int(req.InvoiceId),
		req.Status,
		midtransPaymentID,
		paidAt,
	)
	if err != nil {
		return &base.UpdateInvoiceStatusResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	invoiceProto := entityToProtoInvoice(invoice)

	return &base.UpdateInvoiceStatusResponse{
		Invoice: invoiceProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice status updated successfully",
		},
	}, nil
}

// UploadPaymentReceipt implements the UploadPaymentReceipt RPC method
func (h *PaymentHandler) UploadPaymentReceipt(ctx context.Context, req *base.UploadPaymentReceiptRequest) (*base.UploadPaymentReceiptResponse, error) {
	// Call usecase with proper parameters
	receiptURL, err := h.invoiceUsecase.UploadPaymentReceipt(
		ctx,
		int(req.InvoiceId),
		req.ReceiptImage,
		req.FileType,
	)
	if err != nil {
		return &base.UploadPaymentReceiptResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.UploadPaymentReceiptResponse{
		ReceiptUrl: receiptURL,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment receipt uploaded successfully",
		},
	}, nil
}

// Helper function to convert entity invoice to proto invoice
func entityToProtoInvoice(invoice *entity.Invoice) *base.Invoice {
	invoiceProto := &base.Invoice{
		InvoiceId:         int32(invoice.ID),
		BookingId:         int32(invoice.BookingID),
		PaymentMethod:     invoice.PaymentMethod,
		InvoiceNo:         invoice.InvoiceNo,
		IssuedAt:          timestamppb.New(invoice.IssuedAt),
		DueDate:           timestamppb.New(invoice.DueDate),
		Amount:            invoice.Amount,
		Status:            invoice.Status,
		MidtransPaymentId: invoice.MidtransPaymentID,
		ReceiptUrl:        invoice.ReceiptURL,
		UpdatedAt:         timestamppb.New(invoice.UpdatedAt),
	}

	if !invoice.PaidAt.IsZero() {
		invoiceProto.PaidAt = timestamppb.New(invoice.PaidAt)
	}

	return invoiceProto
}
