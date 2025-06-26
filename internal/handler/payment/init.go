package payment

import (
	"context"
	"time"

	proto "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentUC "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
)

// PaymentHandler defines the gRPC handler interface for the payment service
type PaymentHandler interface {
	// Core payment operations
	GetPayment(ctx context.Context, req *proto.GetPaymentRequest) (*proto.GetPaymentResponse, error)
	GetPayments(ctx context.Context, req *proto.GetPaymentsRequest) (*proto.GetPaymentsResponse, error)
	GetTenantPayments(ctx context.Context, req *proto.GetTenantPaymentsRequest) (*proto.GetPaymentsResponse, error)

	// Generate invoice with Midtrans integration
	GenerateInvoiceWithMidtrans(ctx context.Context, req *proto.GenerateInvoiceWithMidtransRequest) (*proto.GenerateInvoiceWithMidtransResponse, error)

	// Manual payment processing
	CreateManualPayment(ctx context.Context, req *proto.CreateManualPaymentRequest) (*proto.CreateManualPaymentResponse, error)
	VerifyManualPayment(ctx context.Context, req *proto.VerifyManualPaymentRequest) (*proto.VerifyManualPaymentResponse, error)
	// Get invoice details
	GetInvoice(ctx context.Context, req *proto.GetInvoiceRequest) (*proto.GetInvoiceResponse, error)
	GetInvoices(ctx context.Context, req *proto.GetInvoicesRequest) (*proto.GetInvoicesResponse, error)
	GetTenantInvoices(ctx context.Context, req *proto.GetTenantInvoicesRequest) (*proto.GetInvoicesResponse, error)

	// Payment methods
	GetPaymentMethods(ctx context.Context, req *proto.GetPaymentMethodsRequest) (*proto.GetPaymentMethodsResponse, error)

	// Midtrans callback handler
	HandleMidtransCallback(ctx context.Context, req *proto.HandleMidtransCallbackRequest) (*proto.HandleMidtransCallbackResponse, error)
}

// PaymentUseCase defines the business logic interface required by the handler
type PaymentUseCase interface {
	GetPayment(ctx context.Context, paymentID int) (*entity.Payment, error)
	GetPayments(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Payment, int, error)
	GetTenantPayments(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error)
	GetPendingManualPayments(ctx context.Context, page, limit int) ([]entity.PendingManualPayment, int, error)
	GenerateInvoiceWithMidtrans(ctx context.Context, bookingID, tenantID int, dueDate time.Time, notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error)
	CreateManualPayment(ctx context.Context, params entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error)
	VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifierID int, verifierRole string, notes string) (*entity.Payment, *entity.Invoice, error) // Enhanced Midtrans payment creation
	CreateMidtransPayment(ctx context.Context, req paymentUC.CreateMidtransPaymentRequest) (*entity.Payment, error)
	GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error)
	GetInvoices(ctx context.Context, status string, startDate, endDate *time.Time, page, limit int) ([]entity.Invoice, int, error)
	GetTenantInvoices(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error)
	GetPaymentMethods(ctx context.Context, enabledOnly bool, category string) ([]entity.PaymentMethod, error)
	GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error)
	HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error)
}
