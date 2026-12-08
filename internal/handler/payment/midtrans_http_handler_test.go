package payment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	paymentUC "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
)

type stubUseCase struct {
	invoice *entity.Invoice
}

func (s *stubUseCase) GetInvoice(_ context.Context, _ int) (*entity.Invoice, error) {
	return s.invoice, nil
}
func (s *stubUseCase) GetPayment(_ context.Context, _ int) (*entity.Payment, error) { return nil, nil }
func (s *stubUseCase) GetPayments(_ context.Context, _ string, _, _ *time.Time, _, _ int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}
func (s *stubUseCase) GetTenantPayments(_ context.Context, _ int, _ string, _, _ int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}
func (s *stubUseCase) GetPendingManualPayments(_ context.Context, _, _ int) ([]entity.PendingManualPayment, int, error) {
	return nil, 0, nil
}
func (s *stubUseCase) GenerateInvoiceWithMidtrans(_ context.Context, _, _ int, _ time.Time, _ string, _ []entity.InvoiceItem, _ bool) (*entity.Invoice, *entity.MidtransToken, error) {
	return nil, nil, nil
}
func (s *stubUseCase) CreateManualPayment(_ context.Context, _ entity.ManualPaymentParams) (*entity.Payment, *entity.PaymentProof, error) {
	return nil, nil, nil
}
func (s *stubUseCase) VerifyManualPayment(_ context.Context, _ int, _ bool, _ int, _ string, _ string) (*entity.Payment, *entity.Invoice, error) {
	return nil, nil, nil
}
func (s *stubUseCase) CreateMidtransPayment(_ context.Context, _ paymentUC.CreateMidtransPaymentRequest) (*entity.Payment, error) {
	return nil, nil
}
func (s *stubUseCase) GetInvoices(_ context.Context, _ string, _, _ *time.Time, _, _ int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (s *stubUseCase) GetTenantInvoices(_ context.Context, _ int, _ string, _, _ int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (s *stubUseCase) GetPaymentMethods(_ context.Context, _ bool, _ string) ([]entity.PaymentMethod, error) {
	return nil, nil
}
func (s *stubUseCase) GetPaymentProofMetadata(_ context.Context, _ int) (*entity.PaymentProofMetadata, error) {
	return nil, nil
}
func (s *stubUseCase) HandleMidtransCallback(_ context.Context, _ entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
	return nil, nil, nil
}

type stubClient struct{ called bool }

func (s *stubClient) GenerateSnapToken(orderID string, amount float64, description string, cd midtrans.CustomerDetails, items []midtrans.Item) (string, string, error) {
	s.called = true
	return "tok", "https://midtrans.example/tok", nil
}
func (s *stubClient) VerifyCallback(_ *entity.MidtransCallback) bool { return true }
func (s *stubClient) GetTransactionStatus(_ string) (*entity.MidtransTransaction, error) {
	return &entity.MidtransTransaction{}, nil
}

const snapBody = `{"invoiceId":5,"customerDetails":{"email":"a@b.c","firstName":"A"}}`

func TestSnapTokenUnauthorized(t *testing.T) {
	client := &stubClient{}
	h := NewMidtransHTTPHandler(&stubUseCase{}, client)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/midtrans/snap-token", strings.NewReader(snapBody))
	h.HandleSnapTokenGeneration(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if client.called {
		t.Fatalf("midtrans client must not be called for anonymous callers")
	}
}

func TestSnapTokenInvoiceOwnershipMismatch(t *testing.T) {
	client := &stubClient{}
	h := NewMidtransHTTPHandler(&stubUseCase{invoice: &entity.Invoice{
		ID: 5, TenantID: 99, InvoiceNumber: "INV-5", TotalAmount: 100,
	}}, client)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/midtrans/snap-token", strings.NewReader(snapBody))
	req = req.WithContext(context.WithValue(req.Context(), jwt.CtxTenantID, 7))
	h.HandleSnapTokenGeneration(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status: got %d, want 404; body=%s", rec.Code, rec.Body.String())
	}
	if client.called {
		t.Fatalf("midtrans client must not be called on ownership mismatch")
	}
}
