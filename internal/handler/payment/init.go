package payment

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	paymentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Handler interface for payment operations
type Handler interface {
	// Invoice management
	CreateInvoice(context.Context, *base.CreateInvoiceRequest) (*base.CreateInvoiceResponse, error)
	GetInvoice(context.Context, *base.GetInvoiceRequest) (*base.GetInvoiceResponse, error)
	GetInvoices(context.Context, *base.GetInvoicesRequest) (*base.GetInvoicesResponse, error)
	GetTenantInvoices(context.Context, *base.GetTenantInvoicesRequest) (*base.GetInvoicesResponse, error)
	UpdateInvoiceStatus(context.Context, *base.UpdateInvoiceStatusRequest) (*base.UpdateInvoiceStatusResponse, error)

	// Payment management
	UploadPaymentReceipt(context.Context, *base.UploadPaymentReceiptRequest) (*base.UploadPaymentReceiptResponse, error)
	ApproveManualPayment(context.Context, *base.ApproveManualPaymentRequest) (*base.ApproveManualPaymentResponse, error)
	GetPaymentReceiptImage(context.Context, *base.GetPaymentReceiptRequest) (*base.PaymentReceiptImageResponse, error)
	GeneratePaymentReceiptThumbnail(context.Context, *base.GenerateReceiptThumbnailRequest) (*base.ReceiptThumbnailResponse, error)

	// Midtrans integration
	GetPaymentLinkByRoom(context.Context, *base.GetPaymentLinkByRoomRequest) (*base.GetPaymentLinkResponse, error)
	GenerateInvoiceWithPaymentLink(context.Context, *base.GenerateInvoiceWithPaymentLinkRequest) (*base.GenerateInvoiceWithPaymentLinkResponse, error)
	RejectManualPayment(context.Context, *base.RejectManualPaymentRequest) (*base.RejectManualPaymentResponse, error)
	GetPaymentMethods(context.Context, *emptypb.Empty) (*base.GetPaymentMethodsResponse, error)
	HandlePaymentCallback(context.Context, *base.PaymentCallbackRequest) (*base.MessageStatusResponse, error)

	// HTTP webhook handler registration
	RegisterWebhookHandler(*runtime.ServeMux)
}

// PaymentHandler implements the payment handler interface
type PaymentHandler struct {
	base.UnimplementedPaymentServiceServer
	paymentUsecase paymentUsecase.PaymentUsecase
	invoiceUsecase paymentUsecase.InvoiceUsecase
	uploadUsecase  paymentUsecase.PaymentUsecase // Changed from UploadUsecase to PaymentUsecase
	webhookUsecase paymentUsecase.WebhookUsecase
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(
	paymentUsecase paymentUsecase.PaymentUsecase,
	invoiceUsecase paymentUsecase.InvoiceUsecase,
	uploadUsecase paymentUsecase.PaymentUsecase, // Changed from UploadUsecase to PaymentUsecase
	webhookUsecase paymentUsecase.WebhookUsecase,
) base.PaymentServiceServer {
	return &PaymentHandler{
		paymentUsecase: paymentUsecase,
		invoiceUsecase: invoiceUsecase,
		uploadUsecase:  uploadUsecase,
		webhookUsecase: webhookUsecase,
	}
}
