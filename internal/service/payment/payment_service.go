package payment

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

type paymentService struct {
	invoiceRepo *paymentRepo.InvoiceRepository
	paymentRepo *paymentRepo.PaymentRepository
	// other dependencies
}

// NewPaymentService creates a new paymentService instance
func NewPaymentService(invoiceRepo *paymentRepo.InvoiceRepository, paymentRepo *paymentRepo.PaymentRepository) *paymentService {
	return &paymentService{
		invoiceRepo: invoiceRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *paymentService) CreatePaymentWithMidtrans(ctx context.Context, bookingID int, paymentType string) (entity.Payment, entity.PaymentLink, error) {
	// Generate a unique order ID for Midtrans
	orderID := fmt.Sprintf("ORDER-%d-%s", bookingID, uuid.NewString()[:8])

	// Create PaymentLink (use only fields defined in entity.PaymentLink)
	now := time.Now()
	paymentLink := entity.PaymentLink{
		PaymentLink: orderID, // or set to URL if available
		LinkCode:    uuid.NewString()[:8],
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	payment := entity.Payment{
		BookingID:     bookingID,
		Amount:        0, // Set if available
		PaymentMethod: entity.PaymentMethod(paymentType),
		Status:        entity.PaymentStatus("pending"),
		TransactionID: fmt.Sprintf("TRANS-%s-%s", orderID, uuid.NewString()),
		PaymentDate:   &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Save payment to database
	if err := s.paymentRepo.Create(ctx, &payment); err != nil {
		return entity.Payment{}, entity.PaymentLink{}, fmt.Errorf("failed to create payment: %w", err)
	}
	// ...existing code to save paymentLink to database...

	return payment, paymentLink, nil
}

func (s *paymentService) CreateManualPayment(ctx context.Context, invoiceID int, amount float64, paymentMethod string) (entity.Payment, error) {
	invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return entity.Payment{}, fmt.Errorf("failed to get invoice: %w", err)
	}

	now := time.Now()
	payment := entity.Payment{
		InvoiceID:     invoiceID,
		TenantID:      invoice.TenantID,
		Amount:        invoice.TotalAmount, // Use amount from invoice
		PaymentMethod: entity.PaymentMethod(paymentMethod),
		Status:        entity.PaymentStatus("pending"),
		TransactionID: fmt.Sprintf("MANUAL-%s-%d", uuid.NewString(), invoiceID),
		PaymentDate:   nil, // PaymentDate can be updated upon confirmation
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	// Save payment to database
	if err := s.paymentRepo.Create(ctx, &payment); err != nil {
		return entity.Payment{}, fmt.Errorf("failed to create payment: %w", err)
	}
	return payment, nil
}

// Example usage (integrate in handler/usecase):
// func main() {
// 	db := ... // your *sql.DB instance
// 	invoiceRepo := paymentRepo.NewInvoiceRepository(db)
// 	paymentSvc := NewPaymentService(invoiceRepo)
// 	// Use paymentSvc.CreatePaymentWithMidtrans(...)
// }

// ...existing methods and logic...
