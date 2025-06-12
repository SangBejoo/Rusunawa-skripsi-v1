package payment

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// PaymentServiceAdapter wraps the PaymentGRPCHandler
type PaymentServiceAdapter struct {
	base.UnimplementedPaymentServiceServer
	handler *PaymentGRPCHandler
}

// NewPaymentServiceAdapter creates a new payment service adapter
func NewPaymentServiceAdapter(handler *PaymentGRPCHandler) *PaymentServiceAdapter {
	return &PaymentServiceAdapter{
		handler: handler,
	}
}

// GetPayment delegates to the handler
func (a *PaymentServiceAdapter) GetPayment(ctx context.Context, req *base.GetPaymentRequest) (*base.GetPaymentResponse, error) {
	return a.handler.GetPayment(ctx, req)
}

// GetPayments delegates to the handler
func (a *PaymentServiceAdapter) GetPayments(ctx context.Context, req *base.GetPaymentsRequest) (*base.GetPaymentsResponse, error) {
	return a.handler.GetPayments(ctx, req)
}

// GetTenantPayments delegates to the handler
func (a *PaymentServiceAdapter) GetTenantPayments(ctx context.Context, req *base.GetTenantPaymentsRequest) (*base.GetPaymentsResponse, error) {
	return a.handler.GetTenantPayments(ctx, req)
}

// GenerateInvoiceWithMidtrans delegates to the handler
func (a *PaymentServiceAdapter) GenerateInvoiceWithMidtrans(ctx context.Context, req *base.GenerateInvoiceWithMidtransRequest) (*base.GenerateInvoiceWithMidtransResponse, error) {
	return a.handler.GenerateInvoiceWithMidtrans(ctx, req)
}

// CreateManualPayment delegates to the handler
func (a *PaymentServiceAdapter) CreateManualPayment(ctx context.Context, req *base.CreateManualPaymentRequest) (*base.CreateManualPaymentResponse, error) {
	return a.handler.CreateManualPayment(ctx, req)
}

// VerifyManualPayment delegates to the handler
func (a *PaymentServiceAdapter) VerifyManualPayment(ctx context.Context, req *base.VerifyManualPaymentRequest) (*base.VerifyManualPaymentResponse, error) {
	return a.handler.VerifyManualPayment(ctx, req)
}

// GetInvoice delegates to the handler
func (a *PaymentServiceAdapter) GetInvoice(ctx context.Context, req *base.GetInvoiceRequest) (*base.GetInvoiceResponse, error) {
	return a.handler.GetInvoice(ctx, req)
}

// GetInvoices delegates to the handler
func (a *PaymentServiceAdapter) GetInvoices(ctx context.Context, req *base.GetInvoicesRequest) (*base.GetInvoicesResponse, error) {
	return a.handler.GetInvoices(ctx, req)
}

// GetTenantInvoices delegates to the handler
func (a *PaymentServiceAdapter) GetTenantInvoices(ctx context.Context, req *base.GetTenantInvoicesRequest) (*base.GetInvoicesResponse, error) {
	return a.handler.GetTenantInvoices(ctx, req)
}

// GetTenantInvoiceById delegates to the handler
func (a *PaymentServiceAdapter) GetTenantInvoiceById(ctx context.Context, req *base.GetTenantInvoiceByIdRequest) (*base.GetInvoiceResponse, error) {
	return a.handler.GetTenantInvoiceById(ctx, req)
}

// HandleMidtransCallback delegates to the handler
func (a *PaymentServiceAdapter) HandleMidtransCallback(ctx context.Context, req *base.HandleMidtransCallbackRequest) (*base.HandleMidtransCallbackResponse, error) {
	return a.handler.HandleMidtransCallback(ctx, req)
}

// CreateMidtransPayment delegates to the handler
func (a *PaymentServiceAdapter) CreateMidtransPayment(ctx context.Context, req *base.CreatePaymentRequest) (*base.CreatePaymentResponse, error) {
	return a.handler.CreateMidtransPayment(ctx, req)
}

// GetPaymentMethods delegates to the handler
func (a *PaymentServiceAdapter) GetPaymentMethods(ctx context.Context, req *base.GetPaymentMethodsRequest) (*base.GetPaymentMethodsResponse, error) {
	return a.handler.GetPaymentMethods(ctx, req)
}

// GetPaymentProofImage delegates to the handler
func (a *PaymentServiceAdapter) GetPaymentProofImage(ctx context.Context, req *base.GetPaymentProofImageRequest) (*base.GetPaymentProofImageResponse, error) {
	return a.handler.GetPaymentProofImage(ctx, req)
}

// GenerateSnapToken delegates to the handler
func (a *PaymentServiceAdapter) GenerateSnapToken(ctx context.Context, req *base.GenerateSnapTokenRequest) (*base.GenerateSnapTokenResponse, error) {
	return a.handler.GenerateSnapToken(ctx, req)
}
