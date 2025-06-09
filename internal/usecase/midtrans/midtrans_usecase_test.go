package midtrans

import (
	"context"
	"testing"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/stretchr/testify/assert"
)

type mockPaymentRepo struct {
	payment *entity.Payment
}

func (m *mockPaymentRepo) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	return m.payment, nil
}
func (m *mockPaymentRepo) Update(ctx context.Context, payment *entity.Payment) error {
	m.payment = payment
	return nil
}

// Update MidtransUsecase construction to use interface types, not concrete pointers
// Add stubs to mockPaymentRepo to satisfy entity.PaymentRepository
func (m *mockPaymentRepo) Create(ctx context.Context, payment *entity.Payment) error { return nil }
func (m *mockPaymentRepo) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	return nil, nil
}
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
func (m *mockPaymentRepo) CreateProof(ctx context.Context, proof *entity.PaymentProof) error {
	return nil
}
func (m *mockPaymentRepo) GetProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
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

type mockMidtransRepo struct {
	transaction *entity.MidtransTransaction
}

func (m *mockMidtransRepo) GetTransactionByOrderID(ctx context.Context, orderID string) (*entity.MidtransTransaction, error) {
	if m.transaction != nil {
		return m.transaction, nil
	}
	return &entity.MidtransTransaction{
		OrderID:           orderID,
		PaymentID:         1,
		StatusCode:        "200",
		TransactionStatus: entity.MidtransStatusPending,
	}, nil
}
func (m *mockMidtransRepo) SaveTransaction(ctx context.Context, tx *entity.MidtransTransaction) error {
	return nil
}
func (m *mockMidtransRepo) UpdateTransaction(ctx context.Context, tx *entity.MidtransTransaction) error {
	return nil
}

// Add stubs to mockMidtransRepo to satisfy entity.MidtransRepository
func (m *mockMidtransRepo) CreatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	return nil, nil
}
func (m *mockMidtransRepo) GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	return nil, nil
}
func (m *mockMidtransRepo) UpdatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	return nil, nil
}
func (m *mockMidtransRepo) DeletePaymentLink(ctx context.Context, id int) error { return nil }
func (m *mockMidtransRepo) GetTransactionByTransactionID(ctx context.Context, transactionID string) (*entity.MidtransTransaction, error) {
	return nil, nil
}
func (m *mockMidtransRepo) GetTransactionsByPaymentID(ctx context.Context, paymentID int) ([]entity.MidtransTransaction, error) {
	return nil, nil
}
func (m *mockMidtransRepo) LogCallback(ctx context.Context, log *entity.MidtransCallbackLog) error {
	return nil
}
func (m *mockMidtransRepo) SaveSnapToken(ctx context.Context, token *entity.MidtransSnapToken) error {
	return nil
}
func (m *mockMidtransRepo) GetSnapToken(ctx context.Context, token string) (*entity.MidtransSnapToken, error) {
	return nil, nil
}
func (m *mockMidtransRepo) GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error) {
	return nil, nil
}
func (m *mockMidtransRepo) MarkTokenAsUsed(ctx context.Context, tokenID int) error { return nil }

func TestHandleCallback_MidtransPayment(t *testing.T) {
	repo := &mockPaymentRepo{payment: &entity.Payment{
		ID:            1,
		PaymentMethod: entity.PaymentMethodMidtrans,
		Status:        entity.PaymentPending,
	}}
	uc := &MidtransUsecase{
		paymentRepo:  repo,
		midtransRepo: &mockMidtransRepo{},
	}
	ctx := context.Background()
	payment, err := uc.HandleCallback(ctx, "trxid", "orderid", "200", "settlement", "bank_transfer", 100000, time.Now(), "sig")
	assert.NoError(t, err)
	assert.Equal(t, entity.PaymentStatus("verified"), payment.Status)
}

func TestHandleCallback_ManualPaymentIgnored(t *testing.T) {
	repo := &mockPaymentRepo{payment: &entity.Payment{
		ID:            2,
		PaymentMethod: entity.PaymentMethodManual,
		Status:        entity.PaymentPending,
	}}
	uc := &MidtransUsecase{
		paymentRepo:  repo,
		midtransRepo: &mockMidtransRepo{},
	}
	ctx := context.Background()
	payment, err := uc.HandleCallback(ctx, "trxid", "orderid", "200", "settlement", "bank_transfer", 100000, time.Now(), "sig")
	assert.NoError(t, err)
	assert.Equal(t, entity.PaymentStatus("pending"), payment.Status, "Manual payment should not be updated by Midtrans callback")
}
