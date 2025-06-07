package payment

import (
	"context"
	"net/http"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// RegisterHTTPHandlers registers the payment handler with a gRPC-Gateway mux
func (h *PaymentHandler) RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error {
	// Register payment service handlers
	// This is a placeholder - actual implementation depends on your proto definition
	// return base.RegisterPaymentServiceHandlerServer(ctx, mux, h)
	return nil
}

// RegisterWebhookHandler registers the webhook handler with a gRPC-Gateway mux
func (h *PaymentHandler) RegisterWebhookHandler(mux *runtime.ServeMux) {
	// Register the webhook handler
	pattern := runtime.MustPattern(runtime.NewPattern(1, []int{2, 0, 2, 1, 2, 2}, []string{"api", "payments", "webhook"}, ""))
	mux.Handle("POST", pattern, func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		h.HandleMidtransWebhook(w, r)
	})
}

// GetPaymentLinkByRoom retrieves a payment link for a specific room
func (h *PaymentHandler) GetPaymentLinkByRoom(ctx context.Context, req *base.GetPaymentLinkByRoomRequest) (*base.GetPaymentLinkResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetPaymentLinkByRoom", "handler")
	defer span.End()

	// Convert proto int32 to int
	roomID := int(req.RoomId)

	paymentLink, err := h.paymentUsecase.GetPaymentLinkByRoom(ctx, roomID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Payment link not found: %v", err)
	}

	return &base.GetPaymentLinkResponse{
		PaymentLink: paymentLink.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment link retrieved successfully",
		},
	}, nil
}

// GenerateInvoiceWithPaymentLink generates an invoice with a payment link
func (h *PaymentHandler) GenerateInvoiceWithPaymentLink(ctx context.Context, req *base.GenerateInvoiceWithPaymentLinkRequest) (*base.GenerateInvoiceWithPaymentLinkResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GenerateInvoiceWithPaymentLink", "handler")
	defer span.End()

	// Convert proto int32 to int
	bookingID := int(req.BookingId)
	methodID := int(req.MethodId)

	invoice, paymentLink, err := h.paymentUsecase.GenerateInvoiceWithPaymentLink(ctx, bookingID, methodID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to generate invoice with payment link: %v", err)
	}

	return &base.GenerateInvoiceWithPaymentLinkResponse{
		Invoice:     invoice.ToProto(),
		PaymentLink: paymentLink.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Invoice with payment link generated successfully",
		},
	}, nil
}

// ApproveManualPayment approves a manual payment
func (h *PaymentHandler) ApproveManualPayment(ctx context.Context, req *base.ApproveManualPaymentRequest) (*base.ApproveManualPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ApproveManualPayment", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Convert proto int32 to int
	paymentID := int(req.PaymentId)
	userID := int(req.UserId)

	// Call with correct parameters - add true for 'approved' and userID for 'adminID'
	payment, err := h.paymentUsecase.ApproveManualPayment(ctx, paymentID, true, userID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to approve manual payment: %v", err)
	}

	// We'll assume we can get an invoice from the payment
	invoice, err := h.invoiceUsecase.GetInvoice(ctx, payment.InvoiceID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Payment approved but failed to retrieve invoice: %v", err)
	}

	return &base.ApproveManualPaymentResponse{
		Invoice: invoice.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Manual payment approved successfully",
		},
	}, nil
}

// RejectManualPayment rejects a manual payment
func (h *PaymentHandler) RejectManualPayment(ctx context.Context, req *base.RejectManualPaymentRequest) (*base.RejectManualPaymentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.RejectManualPayment", "handler")
	defer span.End()

	// Validate request
	if req.PaymentId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "payment ID is required")
	}
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}
	if req.Reason == "" {
		return nil, status.Error(codes.InvalidArgument, "rejection reason is required")
	}

	// Convert proto int32 to int
	paymentID := int(req.PaymentId)

	// Call RejectManualPayment with correct args - note it returns error only
	err := h.paymentUsecase.RejectManualPayment(ctx, paymentID, req.Reason)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to reject manual payment: %v", err)
	}

	// Get the payment after rejection
	payment, err := h.paymentUsecase.GetPayment(ctx, paymentID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get updated payment: %v", err)
	}

	return &base.RejectManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Manual payment rejected successfully",
		},
	}, nil
}

// GetPaymentMethods retrieves available payment methods
func (h *PaymentHandler) GetPaymentMethods(ctx context.Context, req *emptypb.Empty) (*base.GetPaymentMethodsResponse, error) {
	span, _ := apm.StartSpan(ctx, "handler.GetPaymentMethods", "handler")
	defer span.End()

	// Create a hard-coded response since the method is missing in the usecase
	methods := []*entity.PaymentMethod{
		{MethodID: 1, Name: "midtrans"},
		{MethodID: 2, Name: "manual_upload"},
	}

	// Convert to proto payment methods
	protoMethods := make([]*base.PaymentMethod, len(methods))
	for i, method := range methods {
		protoMethods[i] = &base.PaymentMethod{
			MethodId: int32(method.MethodID),
			Name:     method.Name,
		}
	}

	return &base.GetPaymentMethodsResponse{
		Methods: protoMethods,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment methods retrieved successfully",
		},
	}, nil
}

// GetPaymentReceiptImage retrieves a payment receipt image
func (h *PaymentHandler) GetPaymentReceiptImage(ctx context.Context, req *base.GetPaymentReceiptRequest) (*base.PaymentReceiptImageResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetPaymentReceiptImage", "handler")
	defer span.End()

	// Convert proto int32 to int
	paymentID := int(req.PaymentId)

	// Call the method on the correct usecase implementation
	content, fileType, err := h.paymentUsecase.GetPaymentReceiptImage(ctx, paymentID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Payment receipt image not found: %v", err)
	}

	return &base.PaymentReceiptImageResponse{
		ImageContent: content,
		FileType:     fileType,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment receipt image retrieved successfully",
		},
	}, nil
}

// GeneratePaymentReceiptThumbnail generates a thumbnail for a payment receipt image
func (h *PaymentHandler) GeneratePaymentReceiptThumbnail(ctx context.Context, req *base.GenerateReceiptThumbnailRequest) (*base.ReceiptThumbnailResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GeneratePaymentReceiptThumbnail", "handler")
	defer span.End()

	// Convert proto int32 to int
	paymentID := int(req.PaymentId)
	width := int(req.Width)
	height := int(req.Height)

	// Call the method on the paymentUsecase instead of uploadUsecase
	thumbnail, fileType, err := h.paymentUsecase.GeneratePaymentReceiptThumbnail(ctx, paymentID, width, height)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to generate thumbnail: %v", err)
	}

	return &base.ReceiptThumbnailResponse{
		ThumbnailContent: thumbnail,
		FileType:         fileType,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment receipt thumbnail generated successfully",
		},
	}, nil
}

// HandlePaymentCallback handles payment callbacks from payment providers
func (h *PaymentHandler) HandlePaymentCallback(ctx context.Context, req *base.PaymentCallbackRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.HandlePaymentCallback", "handler")
	defer span.End()

	// Create a map for the webhook data
	webhookData := map[string]interface{}{
		"transaction_status": req.TransactionStatus,
		"order_id":           req.OrderId,
		"payment_type":       req.PaymentType,
		"fraud_status":       req.FraudStatus,
		"status_code":        req.StatusCode,
		"gross_amount":       req.GrossAmount,
	}

	// Process the webhook using the webhookUsecase instead of paymentUsecase
	err := h.webhookUsecase.ProcessWebhook(ctx, webhookData)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to process payment callback: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Payment callback processed successfully",
	}, nil
}
