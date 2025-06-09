package handler

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MidtransServiceAdapter adapts the HTTP midtrans handler for gRPC
type MidtransServiceAdapter struct {
	base.UnimplementedMidtransServiceServer
	handler *MidtransHandler
}

// NewMidtransServiceAdapter creates a new midtrans service adapter
func NewMidtransServiceAdapter(handler *MidtransHandler) *MidtransServiceAdapter {
	return &MidtransServiceAdapter{
		handler: handler,
	}
}

// InitiatePayment handles request to initiate a payment using Midtrans
func (a *MidtransServiceAdapter) InitiatePayment(ctx context.Context, req *base.InitiatePaymentRequest) (*base.InitiatePaymentResponse, error) {
	if req.BookingId <= 0 && req.InvoiceId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Missing required fields: booking_id or invoice_id")
	}

	if req.Amount <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid amount")
	}

	// Parse the customer details from JSON string
	customerDetails := &entity.CustomerDetails{}
	// In a real implementation, you'd parse req.CustomerDetails to customerDetails

	// Convert items
	items := []entity.PaymentItem{}
	for _, item := range req.Items {
		items = append(items, entity.PaymentItem{
			ID:       item.Id,
			Name:     item.Name,
			Price:    item.Price,
			Quantity: int(item.Quantity),
		})
	}

	// Initiate payment through Midtrans usecase
	payment, err := a.handler.midtransUsecase.InitiatePayment(
		ctx,
		int(req.BookingId),
		int(req.InvoiceId),
		req.Amount,
		req.PaymentType,
		customerDetails,
		req.OrderId,
		items,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to initiate payment: %v", err)
	}

	// Return response
	return &base.InitiatePaymentResponse{
		TransactionId: payment.TransactionID,
		PaymentUrl:    payment.PaymentURL,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment initiated successfully",
		},
	}, nil
}

// HandleCallback processes the callback from Midtrans payment notification
func (a *MidtransServiceAdapter) HandleCallback(ctx context.Context, req *base.HandleCallbackRequest) (*base.HandleCallbackResponse, error) {
	// Parse transaction time
	var transactionTime time.Time
	if req.TransactionTime != nil {
		transactionTime = req.TransactionTime.AsTime()
	} else {
		transactionTime = time.Now()
	}

	// Process callback
	payment, err := a.handler.midtransUsecase.HandleCallback(
		ctx,
		req.TransactionId,
		req.OrderId,
		req.StatusCode,
		req.TransactionStatus,
		req.PaymentType,
		req.GrossAmount,
		transactionTime,
		req.SignatureKey,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to process callback: %v", err)
	}

	// Return success response
	return &base.HandleCallbackResponse{
		Success:        true,
		UpdatedPayment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Callback processed successfully",
		},
	}, nil
}

// CheckPaymentStatus checks the status of a payment using Midtrans
func (a *MidtransServiceAdapter) CheckPaymentStatus(ctx context.Context, req *base.CheckPaymentStatusRequest) (*base.CheckPaymentStatusResponse, error) {
	if req.OrderId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Missing order ID")
	}

	// Check payment status
	transaction, err := a.handler.midtransUsecase.CheckPaymentStatus(ctx, req.OrderId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to check payment status: %v", err)
	}

	// Return response
	return &base.CheckPaymentStatusResponse{
		TransactionStatus: string(transaction.TransactionStatus),
		FraudStatus:       transaction.FraudStatus,
		Amount:            transaction.GrossAmount,
		PaymentType:       transaction.PaymentType,
		TransactionTime:   timestamppb.New(transaction.TransactionTime),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment status retrieved successfully",
		},
	}, nil
}

// GenerateSnapToken generates a SNAP token for frontend integration
func (a *MidtransServiceAdapter) GenerateSnapToken(ctx context.Context, req *base.GenerateSnapTokenRequest) (*base.GenerateSnapTokenResponse, error) {
	if req.BookingId <= 0 && req.InvoiceId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Missing required fields: booking_id or invoice_id")
	}

	// Convert proto customer details to entity
	customerDetails := &entity.CustomerDetails{}
	if req.CustomerDetails != nil {
		customerDetails = &entity.CustomerDetails{
			FirstName:  req.CustomerDetails.FirstName,
			LastName:   req.CustomerDetails.LastName,
			Email:      req.CustomerDetails.Email,
			Phone:      req.CustomerDetails.Phone,
			Address:    req.CustomerDetails.Address,
			City:       req.CustomerDetails.City,
			PostalCode: req.CustomerDetails.PostalCode,
			Country:    req.CustomerDetails.Country,
		}
	}

	// Generate token
	tokenResult, err := a.handler.midtransUsecase.GenerateSnapToken(
		ctx,
		int(req.BookingId),
		int(req.InvoiceId),
		customerDetails,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to generate SNAP token: %v", err)
	}

	return &base.GenerateSnapTokenResponse{
		Token:       tokenResult.Token,
		RedirectUrl: tokenResult.RedirectURL,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "SNAP token generated successfully",
		},
	}, nil
}

// GetPaymentLinks retrieves payment links for a specific tenant type and rental type
func (a *MidtransServiceAdapter) GetPaymentLinks(ctx context.Context, req *base.GetPaymentLinksRequest) (*base.GetPaymentLinksResponse, error) {
	// Get payment links
	links, err := a.handler.midtransUsecase.GetPaymentLinks(ctx, req.TenantType, req.RentalType)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get payment links: %v", err)
	}

	// Convert to proto
	protoLinks := make([]*base.PaymentLink, len(links))
	for i, link := range links {
		protoLinks[i] = &base.PaymentLink{
			LinkId:      int32(link.ID),
			TenantType:  link.TenantType,
			RentalType:  link.RentalType,
			PaymentLink: link.PaymentLink,
			LinkCode:    link.LinkCode,
			CreatedAt:   timestamppb.New(link.CreatedAt),
			UpdatedAt:   timestamppb.New(link.UpdatedAt),
		}
	}

	// Return response
	return &base.GetPaymentLinksResponse{
		PaymentLinks: protoLinks,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment links retrieved successfully",
		},
	}, nil
}

// CreatePaymentLink creates a new payment link
func (a *MidtransServiceAdapter) CreatePaymentLink(ctx context.Context, req *base.CreatePaymentLinkRequest) (*base.CreatePaymentLinkResponse, error) {
	// Validate required fields
	if req.TenantType == "" || req.RentalType == "" || req.PaymentLink == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Missing required fields")
	}

	// Create payment link
	link, err := a.handler.midtransUsecase.CreatePaymentLink(
		ctx,
		req.TenantType,
		req.RentalType,
		req.PaymentLink,
		req.LinkCode,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create payment link: %v", err)
	}

	// Convert to proto
	protoLink := &base.PaymentLink{
		LinkId:      int32(link.ID),
		TenantType:  link.TenantType,
		RentalType:  link.RentalType,
		PaymentLink: link.PaymentLink,
		LinkCode:    link.LinkCode,
		CreatedAt:   timestamppb.New(link.CreatedAt),
		UpdatedAt:   timestamppb.New(link.UpdatedAt),
	}

	// Return response
	return &base.CreatePaymentLinkResponse{
		PaymentLink: protoLink,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment link created successfully",
		},
	}, nil
}

// UpdatePaymentLink updates an existing payment link
func (a *MidtransServiceAdapter) UpdatePaymentLink(ctx context.Context, req *base.UpdatePaymentLinkRequest) (*base.UpdatePaymentLinkResponse, error) {
	// Validate required fields
	if req.LinkId <= 0 || req.TenantType == "" || req.RentalType == "" || req.PaymentLink == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Missing required fields")
	}

	// Update payment link
	link, err := a.handler.midtransUsecase.UpdatePaymentLink(
		ctx,
		int(req.LinkId),
		req.TenantType,
		req.RentalType,
		req.PaymentLink,
		req.LinkCode,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update payment link: %v", err)
	}

	// Convert to proto
	protoLink := &base.PaymentLink{
		LinkId:      int32(link.ID),
		TenantType:  link.TenantType,
		RentalType:  link.RentalType,
		PaymentLink: link.PaymentLink,
		LinkCode:    link.LinkCode,
		CreatedAt:   timestamppb.New(link.CreatedAt),
		UpdatedAt:   timestamppb.New(link.UpdatedAt),
	}

	// Return response
	return &base.UpdatePaymentLinkResponse{
		PaymentLink: protoLink,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment link updated successfully",
		},
	}, nil
}
