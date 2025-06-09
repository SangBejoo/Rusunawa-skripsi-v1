package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type mockPaymentRepo struct {
	payments          map[int]*entity.Payment
	proofs            map[int]*entity.PaymentProof
	updateCalled      bool
	createProofCalled bool
}

func (m *mockPaymentRepo) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	p, ok := m.payments[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return p, nil
}
func (m *mockPaymentRepo) Update(ctx context.Context, p *entity.Payment) error {
	m.payments[p.ID] = p
	m.updateCalled = true
	return nil
}
func (m *mockPaymentRepo) CreateProof(ctx context.Context, proof *entity.PaymentProof) error {
	m.proofs[proof.PaymentID] = proof
	m.createProofCalled = true
	return nil
}
func (m *mockPaymentRepo) GetProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	pr, ok := m.proofs[paymentID]
	if !ok {
		return nil, errors.New("not found")
	}
	return pr, nil
}

// Add stubs to satisfy entity.PaymentRepository
func (m *mockPaymentRepo) Create(ctx context.Context, payment *entity.Payment) error { return nil }
func (m *mockPaymentRepo) GetAll(ctx context.Context, page, limit int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetByStatus(ctx context.Context, status entity.PaymentStatus, page, limit int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) {
	return nil, nil
}
func (m *mockPaymentRepo) GetByInvoiceID(ctx context.Context, invoiceID int) ([]entity.Payment, error) {
	return nil, nil
}
func (m *mockPaymentRepo) Delete(ctx context.Context, id int) error { return nil }
func (m *mockPaymentRepo) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	return nil, nil
}
func (m *mockPaymentRepo) GetByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.PaymentStatus, page, limit int) ([]entity.Payment, int, error) {
	return nil, 0, nil
}

// Invoice-related stubs
func (m *mockPaymentRepo) CreateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	return nil
}
func (m *mockPaymentRepo) GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	return nil, nil
}
func (m *mockPaymentRepo) GetInvoices(ctx context.Context, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) GetInvoicesByStatus(ctx context.Context, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) UpdateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	return nil
}
func (m *mockPaymentRepo) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	return nil
}
func (m *mockPaymentRepo) GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error) {
	return nil, nil
}

type dummyInvoiceRepo struct{}

// Add stubs to satisfy entity.InvoiceRepository
func (d *dummyInvoiceRepo) CreateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	return nil
}
func (d *dummyInvoiceRepo) GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	return nil, nil
}
func (d *dummyInvoiceRepo) GetInvoices(ctx context.Context, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (d *dummyInvoiceRepo) GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (d *dummyInvoiceRepo) GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (d *dummyInvoiceRepo) GetInvoicesByStatus(ctx context.Context, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}
func (d *dummyInvoiceRepo) UpdateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	return nil
}
func (d *dummyInvoiceRepo) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	return nil
}
func (d *dummyInvoiceRepo) GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error) {
	return nil, nil
}

type dummyBookingRepo struct{}

// Add stubs to satisfy entity.BookingRepository
func (d *dummyBookingRepo) Create(ctx context.Context, booking *entity.Booking) error { return nil }
func (d *dummyBookingRepo) GetByID(ctx context.Context, id int) (*entity.Booking, error) {
	return nil, nil
}

func TestUploadPaymentProof(t *testing.T) {
	repo := &mockPaymentRepo{payments: map[int]*entity.Payment{1: {ID: 1}}, proofs: map[int]*entity.PaymentProof{}}
	uc := &PaymentUsecase{paymentRepo: repo}
	proof, err := uc.UploadPaymentProof(context.Background(), 1, "proof.jpg", "image/jpeg", []byte("data"), "Bank A", "123", "John Doe", nil, "Test proof")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if proof == nil || proof.FileName != "proof.jpg" {
		t.Errorf("proof not saved correctly")
	}
	if !repo.createProofCalled {
		t.Error("CreateProof was not called")
	}
}

func TestVerifyPayment_AdminApprove(t *testing.T) {
	p := &entity.Payment{ID: 2, Status: "pending"}
	repo := &mockPaymentRepo{payments: map[int]*entity.Payment{2: p}}
	uc := &PaymentUsecase{paymentRepo: repo, invoiceRepo: &dummyInvoiceRepo{}, bookingRepo: &dummyBookingRepo{}}
	payment, err := uc.VerifyPayment(context.Background(), 2, true, 99, "Admin approved")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payment.Status != "verified" {
		t.Errorf("expected status 'verified', got %v", payment.Status)
	}
	if !repo.updateCalled {
		t.Error("Update was not called")
	}
}

func TestVerifyPayment_AdminReject(t *testing.T) {
	p := &entity.Payment{ID: 3, Status: "pending"}
	repo := &mockPaymentRepo{payments: map[int]*entity.Payment{3: p}}
	uc := &PaymentUsecase{paymentRepo: repo, invoiceRepo: &dummyInvoiceRepo{}, bookingRepo: &dummyBookingRepo{}}
	payment, err := uc.VerifyPayment(context.Background(), 3, false, 99, "Admin rejected")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payment.Status != "failed" {
		t.Errorf("expected status 'failed', got %v", payment.Status)
	}
}
