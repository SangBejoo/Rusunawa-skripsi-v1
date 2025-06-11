package payment

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	proto "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentUC "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
)

// PaymentGRPCHandler implements the PaymentHandler interface for gRPC
type PaymentGRPCHandler struct {
	proto.UnimplementedPaymentServiceServer
	useCase PaymentUseCase
}

// NewPaymentGRPCHandler creates a new payment handler for gRPC
func NewPaymentGRPCHandler(useCase PaymentUseCase) *PaymentGRPCHandler {
	return &PaymentGRPCHandler{
		useCase: useCase,
	}
}

// GetPayment retrieves a payment by ID
func (h *PaymentGRPCHandler) GetPayment(ctx context.Context, req *proto.GetPaymentRequest) (*proto.GetPaymentResponse, error) {
	payment, err := h.useCase.GetPayment(ctx, int(req.PaymentId))
	if err != nil {
		return &proto.GetPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get payment: %v", err),
			},
		}, nil
	}

	return &proto.GetPaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Payment retrieved successfully",
		},
	}, nil
}

// GetPayments retrieves payments with filtering
func (h *PaymentGRPCHandler) GetPayments(ctx context.Context, req *proto.GetPaymentsRequest) (*proto.GetPaymentsResponse, error) {
	var startDate, endDate *time.Time
	// Remove date filters since they don't exist in the proto
	// Just use default nil values for these parameters

	payments, total, err := h.useCase.GetPayments(ctx, req.Status, startDate, endDate, int(req.Page), int(req.Limit))
	if err != nil {
		return &proto.GetPaymentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get payments: %v", err),
			},
		}, nil
	}

	// Convert payments to proto
	protoPayments := make([]*proto.Payment, 0, len(payments))
	for _, payment := range payments {
		protoPayments = append(protoPayments, payment.ToProto())
	}

	return &proto.GetPaymentsResponse{
		Payments:   protoPayments,
		TotalCount: int32(total),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d payments", len(payments)),
		},
	}, nil
}

// GetTenantPayments retrieves payments for a specific tenant
func (h *PaymentGRPCHandler) GetTenantPayments(ctx context.Context, req *proto.GetTenantPaymentsRequest) (*proto.GetPaymentsResponse, error) {
	payments, total, err := h.useCase.GetTenantPayments(ctx, int(req.TenantId), req.Status, int(req.Page), int(req.Limit))
	if err != nil {
		return &proto.GetPaymentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get tenant payments: %v", err),
			},
		}, nil
	}

	// Convert payments to proto
	protoPayments := make([]*proto.Payment, 0, len(payments))
	for _, payment := range payments {
		protoPayments = append(protoPayments, payment.ToProto())
	}

	return &proto.GetPaymentsResponse{
		Payments:   protoPayments,
		TotalCount: int32(total),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d payments for tenant %d", len(payments), req.TenantId),
		},
	}, nil
}

// GenerateInvoiceWithMidtrans creates an invoice with optional Midtrans token
func (h *PaymentGRPCHandler) GenerateInvoiceWithMidtrans(ctx context.Context, req *proto.GenerateInvoiceWithMidtransRequest) (*proto.GenerateInvoiceWithMidtransResponse, error) {
	// Convert proto items to entity items
	items := make([]entity.InvoiceItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, entity.InvoiceItem{
			// Use Description instead of Name (which doesn't exist)
			Description: item.Description,
			Quantity:    int(item.Quantity),
			UnitPrice:   item.UnitPrice,
			Total:       item.UnitPrice * float64(item.Quantity),
		})
	}

	// Call use case
	invoice, midtransToken, err := h.useCase.GenerateInvoiceWithMidtrans(
		ctx,
		int(req.BookingId),
		int(req.TenantId),
		req.DueDate.AsTime(),
		req.Notes,
		items,
		req.EnableMidtrans,
	)
	if err != nil {
		return &proto.GenerateInvoiceWithMidtransResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to generate invoice: %v", err),
			},
		}, nil
	}

	// Build response
	response := &proto.GenerateInvoiceWithMidtransResponse{
		Invoice: invoice.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice generated successfully",
		},
		// PaymentStatus field doesn't exist in the proto, so remove it
	}

	// Include Midtrans token if available
	if midtransToken != nil {
		response.MidtransToken = midtransToken.Token
		response.MidtransRedirectUrl = midtransToken.RedirectURL
	}

	return response, nil
}

// CreateManualPayment creates a manual payment with proof upload
func (h *PaymentGRPCHandler) CreateManualPayment(ctx context.Context, req *proto.CreateManualPaymentRequest) (*proto.CreateManualPaymentResponse, error) {
	// Prepare manual payment parameters
	params := entity.ManualPaymentParams{
		BookingID:         int(req.BookingId),
		TenantID:          int(req.TenantId),
		InvoiceID:         int(req.InvoiceId),
		Amount:            req.Amount,
		PaymentChannel:    req.PaymentChannel,
		Notes:             req.Notes,
		FileName:          req.FileName,
		FileType:          req.FileType,
		Content:           []byte(req.Content), // Convert string to []byte
		BankName:          req.BankName,
		AccountNumber:     req.AccountNumber,
		AccountHolderName: req.AccountHolderName,
	}

	// Set transfer date if provided
	if req.TransferDate != nil {
		params.TransferDate = req.TransferDate.AsTime()
	} else {
		params.TransferDate = time.Now()
	}

	// Handle content encoding - remove since field doesn't exist
	params.ContentEncoding = "binary" // Default to binary
	if len(req.Content) > 0 && isBase64Encoded([]byte(req.Content)) {
		params.ContentEncoding = "base64"
	}

	// Create the payment
	payment, _, err := h.useCase.CreateManualPayment(ctx, params)
	if err != nil {
		return &proto.CreateManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to create manual payment: %v", err),
			},
		}, nil
	}

	// Build the response
	response := &proto.CreateManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Manual payment created successfully",
		},
	}

	// Add proof if available - but since Proof field doesn't exist in proto, handle it differently
	// We could potentially set it to a custom field or ignore it

	return response, nil
}

// VerifyManualPayment verifies a manual payment and updates invoice status
func (h *PaymentGRPCHandler) VerifyManualPayment(ctx context.Context, req *proto.VerifyManualPaymentRequest) (*proto.VerifyManualPaymentResponse, error) {
	payment, err := h.useCase.VerifyManualPayment(
		ctx,
		int(req.PaymentId),
		req.Approved,
		int(req.VerifierId),   // Changed from VerifiedBy to VerifierId to match proto
		req.VerificationNotes, // Changed from Notes to VerificationNotes to match proto
	)
	if err != nil {
		return &proto.VerifyManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to verify payment: %v", err),
			},
		}, nil
	}

	// Build the response
	var statusMsg string
	if req.Approved {
		statusMsg = "verified"
	} else {
		statusMsg = "rejected"
	}

	response := &proto.VerifyManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Payment %s successfully", statusMsg),
		},
	}

	// UpdatedInvoice field doesn't exist, so we don't set it

	return response, nil
}

// GetInvoice retrieves an invoice by ID
func (h *PaymentGRPCHandler) GetInvoice(ctx context.Context, req *proto.GetInvoiceRequest) (*proto.GetInvoiceResponse, error) {
	invoice, err := h.useCase.GetInvoice(ctx, int(req.InvoiceId))
	if err != nil {
		return &proto.GetInvoiceResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get invoice: %v", err),
			},
		}, nil
	}

	return &proto.GetInvoiceResponse{
		Invoice: invoice.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice retrieved successfully",
		},
	}, nil
}

// GetInvoices retrieves invoices with filtering
func (h *PaymentGRPCHandler) GetInvoices(ctx context.Context, req *proto.GetInvoicesRequest) (*proto.GetInvoicesResponse, error) {
	var startDate, endDate *time.Time
	// Remove date filters since they don't exist in the proto
	// Just use default nil values

	invoices, total, err := h.useCase.GetInvoices(ctx, req.Status, startDate, endDate, int(req.Page), int(req.Limit))
	if err != nil {
		return &proto.GetInvoicesResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get invoices: %v", err),
			},
		}, nil
	}

	// Convert invoices to proto
	protoInvoices := make([]*proto.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		protoInvoices = append(protoInvoices, invoice.ToProto())
	}

	return &proto.GetInvoicesResponse{
		Invoices:   protoInvoices,
		TotalCount: int32(total),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d invoices", len(invoices)),
		},
	}, nil
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (h *PaymentGRPCHandler) GetTenantInvoices(ctx context.Context, req *proto.GetTenantInvoicesRequest) (*proto.GetInvoicesResponse, error) {
	invoices, total, err := h.useCase.GetTenantInvoices(ctx, int(req.TenantId), req.Status, int(req.Page), int(req.Limit))
	if err != nil {
		return &proto.GetInvoicesResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get tenant invoices: %v", err),
			},
		}, nil
	}

	// Convert invoices to proto
	protoInvoices := make([]*proto.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		protoInvoices = append(protoInvoices, invoice.ToProto())
	}

	return &proto.GetInvoicesResponse{
		Invoices:   protoInvoices,
		TotalCount: int32(total),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d invoices for tenant %d", len(invoices), req.TenantId),
		},
	}, nil
}

// HandleMidtransCallback processes a callback from Midtrans payment gateway
func (h *PaymentGRPCHandler) HandleMidtransCallback(ctx context.Context, req *proto.HandleMidtransCallbackRequest) (*proto.HandleMidtransCallbackResponse, error) {
	// Create callback data from the request
	callback := entity.MidtransCallback{
		OrderID:           req.OrderId,
		TransactionID:     req.TransactionId,
		StatusCode:        req.StatusCode,
		TransactionStatus: req.TransactionStatus,
		PaymentType:       req.PaymentType,
		GrossAmount:       req.GrossAmount,
		// RawNotification field doesn't exist in proto
		RawNotification: "", // Use empty string as default
	}

	// Set transaction time if provided
	if req.TransactionTime != nil {
		callback.TransactionTime = req.TransactionTime.AsTime()
	} else {
		callback.TransactionTime = time.Now()
	}

	// Process the callback
	payment, invoice, err := h.useCase.HandleMidtransCallback(ctx, callback)
	if err != nil {
		return &proto.HandleMidtransCallbackResponse{
			Success: false,
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to process Midtrans callback: %v", err),
			},
		}, nil
	}

	// Build the response
	response := &proto.HandleMidtransCallbackResponse{
		Success: true,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Successfully processed Midtrans callback for order %s with status %s", req.OrderId, req.TransactionStatus),
		},
	}

	// UpdatedPayment and UpdatedInvoice fields don't exist in proto
	// We just return the success status without the details

	return response, nil
}

// CreateMidtransPayment creates a payment using enhanced Midtrans with validation and error handling
func (h *PaymentGRPCHandler) CreateMidtransPayment(ctx context.Context, req *proto.CreatePaymentRequest) (*proto.CreatePaymentResponse, error) {
	// Convert proto request to our enhanced request format
	createReq := paymentUC.CreateMidtransPaymentRequest{
		BookingID: int(req.BookingId),
		TenantID:  int(req.TenantId),
		// InvoiceId field doesn't exist in proto
		InvoiceID: 0, // Use default value
		Amount:    req.Amount,
		// PaymentChannel field doesn't exist in proto
		PaymentChannel: "", // Use default value
		Notes:          req.Notes,
		// For now, use default customer details - in production this should come from the tenant data
		CustomerDetails: struct {
			FirstName  string `json:"first_name"`
			LastName   string `json:"last_name"`
			Email      string `json:"email"`
			Phone      string `json:"phone"`
			Address    string `json:"address"`
			City       string `json:"city"`
			PostalCode string `json:"postal_code"`
			Country    string `json:"country"`
		}{
			FirstName:  "Customer", // This should be populated from tenant data
			LastName:   "Default",
			Email:      "customer@example.com",
			Phone:      "+62123456789",
			Address:    "Default Address",
			City:       "Jakarta",
			PostalCode: "12345",
			Country:    "ID",
		},
	}

	// Create payment using enhanced usecase
	payment, err := h.useCase.CreateMidtransPayment(ctx, createReq)
	if err != nil {
		return &proto.CreatePaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to create Midtrans payment: %v", err),
			},
		}, nil
	}

	return &proto.CreatePaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Midtrans payment created successfully",
		},
	}, nil
}

// Helper function to check if content is likely base64 encoded
func isBase64Encoded(data []byte) bool {
	// Check if the content looks like base64
	s := string(data)
	if len(s) == 0 {
		return false
	}

	// Base64 strings typically consist of certain characters
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	for _, c := range s {
		if !strings.ContainsRune(validChars, c) {
			return false
		}
	}

	// Try decoding a small part to validate
	sample := s
	if len(s) > 100 {
		sample = s[:100]
	}

	_, err := base64.StdEncoding.DecodeString(sample)
	return err == nil
}
