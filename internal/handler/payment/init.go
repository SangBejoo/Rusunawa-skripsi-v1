package payment

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	paymentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
)

// PaymentHandler implements the PaymentService
type PaymentHandler struct {
	base.UnimplementedPaymentServiceServer
	invoiceUsecase *paymentUsecase.InvoiceUsecase
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(invoiceUsecase *paymentUsecase.InvoiceUsecase) *PaymentHandler {
	return &PaymentHandler{
		invoiceUsecase: invoiceUsecase,
	}
}
