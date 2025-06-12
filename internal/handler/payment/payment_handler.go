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
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PaymentGRPCHandler implements the PaymentHandler interface for gRPC
type PaymentGRPCHandler struct {
	proto.UnimplementedPaymentServiceServer
	useCase         paymentUC.PaymentUseCase
	storageProvider StorageProvider
}

// StorageProvider interface for file operations


// NewPaymentGRPCHandler creates a new payment handler for gRPC
func NewPaymentGRPCHandler(useCase paymentUC.PaymentUseCase, storageProvider StorageProvider) *PaymentGRPCHandler {
	return &PaymentGRPCHandler{
		useCase:         useCase,
		storageProvider: storageProvider,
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

// CreateManualPayment creates a manual payment with proof upload and enhanced image content support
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
		Content:           req.ImageContent, // Image content for binary storage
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

	// Enhanced content encoding detection and handling
	params.ContentEncoding = "binary" // Default to binary
	if len(req.ImageContent) > 0 {
		// Check if content is base64 encoded by attempting to decode
		if isBase64Encoded(req.ImageContent) {
			params.ContentEncoding = "base64"
		}
	}

	// Create the payment with enhanced proof handling
	payment, proof, err := h.useCase.CreateManualPayment(ctx, params)
	if err != nil {
		return &proto.CreateManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to create manual payment: %v", err),
			},
		}, nil
	}

	// Build the enhanced response with image content support
	response := &proto.CreateManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Manual payment with image content created successfully",
		},
	}

	// Enhanced: Include proof information in the response for web preview
	if proof != nil {
		// Convert payment proof to proto and attach enhanced fields
		paymentProto := payment.ToProto()
		if paymentProto != nil {
			// Note: The proof details are handled internally
			// Image content is stored and can be retrieved via GetPaymentProofImage
		}
		response.Payment = paymentProto
	}

	return response, nil
}

// VerifyManualPayment verifies a manual payment and updates invoice status
func (h *PaymentGRPCHandler) VerifyManualPayment(ctx context.Context, req *proto.VerifyManualPaymentRequest) (*proto.VerifyManualPaymentResponse, error) {
	payment, invoice, err := h.useCase.VerifyManualPayment(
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

	// Use the invoice variable to avoid unused variable warning
	_ = invoice // Invoice data is available but not included in the proto response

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

	// Convert invoices to proto and ensure amount field is populated
	protoInvoices := make([]*proto.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		protoInvoice := invoice.ToProto()
		// Ensure amount field is set correctly from totalAmount if amount is 0
		if protoInvoice.Amount == 0 && protoInvoice.TotalAmount > 0 {
			protoInvoice.Amount = protoInvoice.TotalAmount
		}
		protoInvoices = append(protoInvoices, protoInvoice)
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

	// Convert invoices to proto and ensure amount field is populated
	protoInvoices := make([]*proto.Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		protoInvoice := invoice.ToProto()
		// Ensure amount field is set correctly from totalAmount if amount is 0
		if protoInvoice.Amount == 0 && protoInvoice.TotalAmount > 0 {
			protoInvoice.Amount = protoInvoice.TotalAmount
		}
		protoInvoices = append(protoInvoices, protoInvoice)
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
	// Use the variables to avoid unused variable warnings
	// Payment and invoice data are available but not included in the proto response
	_ = payment
	_ = invoice

	return response, nil
}

// GenerateSnapToken generates a Midtrans Snap token for frontend integration
func (h *PaymentGRPCHandler) GenerateSnapToken(ctx context.Context, req *proto.GenerateSnapTokenRequest) (*proto.GenerateSnapTokenResponse, error) {
	// Validate request
	if req.BookingId <= 0 && req.InvoiceId <= 0 {
		return &proto.GenerateSnapTokenResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Either booking_id or invoice_id must be provided",
			},
		}, nil
	}

	// Generate snap token using the usecase
	// The customer details will be automatically extracted from the tenant context
	snapToken, err := h.useCase.GenerateSnapToken(ctx, int(req.BookingId), int(req.InvoiceId))
	if err != nil {
		return &proto.GenerateSnapTokenResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to generate snap token: %v", err),
			},
		}, nil
	}

	// Build the response
	response := &proto.GenerateSnapTokenResponse{
		Token:       snapToken.Token,
		RedirectUrl: snapToken.RedirectURL,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Snap token generated successfully",
		},
	}

	// Set expiry time if available
	if snapToken.ExpiryTime != nil {
		response.ExpiryTime = timestamppb.New(*snapToken.ExpiryTime)
	}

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

// GetPaymentMethods retrieves available payment methods
func (h *PaymentGRPCHandler) GetPaymentMethods(ctx context.Context, req *proto.GetPaymentMethodsRequest) (*proto.GetPaymentMethodsResponse, error) {
	methods, err := h.useCase.GetPaymentMethods(ctx, req.EnabledOnly, req.Category)
	if err != nil {
		return &proto.GetPaymentMethodsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get payment methods: %v", err),
			},
		}, nil
	}

	// Convert methods to proto
	protoMethods := make([]*proto.PaymentMethod, 0, len(methods))
	for _, method := range methods {
		protoMethods = append(protoMethods, method.ToProto())
	}

	return &proto.GetPaymentMethodsResponse{
		Methods: protoMethods,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d payment methods", len(methods)),
		},
	}, nil
}

// GetPaymentProofImage retrieves a payment proof image by payment ID
func (h *PaymentGRPCHandler) GetPaymentProofImage(ctx context.Context, req *proto.GetPaymentProofImageRequest) (*proto.GetPaymentProofImageResponse, error) {
	// Get payment proof by payment ID
	proof, err := h.useCase.GetPaymentProofByPaymentID(ctx, int(req.PaymentId))
	if err != nil {
		return &proto.GetPaymentProofImageResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get payment proof: %v", err),
			},
		}, nil
	}

	if proof == nil {
		return &proto.GetPaymentProofImageResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Payment proof not found",
			},
		}, nil
	}

	// Default values for optional parameters
	format := req.Format
	if format == "" {
		format = "jpeg"
	}

	encoding := req.Encoding
	if encoding == "" {
		encoding = "binary"
	}

	// Get image content from storage
	var imageContent []byte
	var fileType string

	if proof.FileURL != "" {
		// Load from storage provider
		imageContent, err = h.storageProvider.GetFile(ctx, proof.FileURL)
		if err != nil {
			return &proto.GetPaymentProofImageResponse{
				Status: &proto.MessageStatusResponse{
					Status:  "error",
					Message: fmt.Sprintf("Failed to load image from storage: %v", err),
				},
			}, nil
		}
		fileType = proof.FileType
	} else {
		return &proto.GetPaymentProofImageResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Image file not available",
			},
		}, nil
	}

	// Apply format conversion if needed
	if format != "original" && fileType != "image/"+format {
		// Here you could add image format conversion logic
		// For now, we'll keep the original format
	}

	// Resize if requested
	if req.MaxWidth > 0 || req.MaxHeight > 0 {
		// Here you could add image resizing logic
		// For now, we'll keep the original size
	}

	// Build response based on encoding preference
	response := &proto.GetPaymentProofImageResponse{
		FileType:        fileType,
		ContentEncoding: encoding,
		Metadata: &proto.ImageMetadata{
			Format:    format,
			SizeBytes: int32(len(imageContent)),
		},
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Payment proof image retrieved successfully",
		},
	}

	if encoding == "base64" {
		// Return base64 encoded content
		base64Content := base64.StdEncoding.EncodeToString(imageContent)
		response.Base64Content = base64Content
	} else {
		// Return binary content
		response.ImageContent = imageContent
	}

	return response, nil
}

// GetTenantInvoiceById retrieves an enhanced invoice by ID for a specific tenant
func (h *PaymentGRPCHandler) GetTenantInvoiceById(ctx context.Context, req *proto.GetTenantInvoiceByIdRequest) (*proto.GetInvoiceResponse, error) {
	// Use enhanced invoice method to get complete information
	enhancedInvoice, err := h.useCase.GetEnhancedTenantInvoiceByID(
		ctx,
		int(req.TenantId),
		int(req.InvoiceId),
		req.IncludePayments,
		req.IncludeItems,
		req.IncludeProofMetadata,
	)
	if err != nil {
		return &proto.GetInvoiceResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get enhanced tenant invoice: %v", err),
			},
		}, nil
	}

	return &proto.GetInvoiceResponse{
		Invoice: enhancedInvoice.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Enhanced invoice retrieved successfully",
		},
	}, nil
}

// GetTenantPaymentsWithProof retrieves payments for a tenant with proof details

// GetPaymentProofThumbnail retrieves a payment proof thumbnail with enhanced options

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
