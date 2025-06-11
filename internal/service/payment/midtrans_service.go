package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransService handles Midtrans-specific operations
type MidtransService struct {
	midtransRepo  entity.MidtransRepository
	paymentRepo   entity.PaymentRepository
	snapClient    snap.Client
	coreAPIClient coreapi.Client
	config        *config.MidtransConfig
}

// NewMidtransService creates a new Midtrans service
func NewMidtransService(
	midtransRepo entity.MidtransRepository,
	paymentRepo entity.PaymentRepository,
	config *config.MidtransConfig,
) *MidtransService {
	service := &MidtransService{
		midtransRepo: midtransRepo,
		paymentRepo:  paymentRepo,
		config:       config,
	}

	// Initialize Midtrans clients
	if config.IsProduction() {
		service.snapClient.New(config.ServerKey, midtrans.Production)
		service.coreAPIClient.New(config.ServerKey, midtrans.Production)
	} else {
		service.snapClient.New(config.ServerKey, midtrans.Sandbox)
		service.coreAPIClient.New(config.ServerKey, midtrans.Sandbox)
	}

	return service
}

// GenerateSnapToken generates a Snap token for frontend integration
func (s *MidtransService) GenerateSnapToken(ctx context.Context, bookingID, invoiceID int, customerDetails *entity.CustomerDetails) (*entity.MidtransSnapToken, error) {
	var amount float64
	var orderID string

	if invoiceID > 0 {
		// Get invoice details to determine amount
		invoice, err := s.GetInvoiceDetails(ctx, invoiceID)
		if err != nil {
			return nil, fmt.Errorf("failed to get invoice details: %w", err)
		}
		amount = invoice.TotalAmount
		orderID = fmt.Sprintf("INV-%d-%d", invoiceID, time.Now().Unix())
	} else if bookingID > 0 {
		// Get booking details to calculate amount
		booking, err := s.GetBookingDetails(ctx, bookingID)
		if err != nil {
			return nil, fmt.Errorf("failed to get booking details: %w", err)
		}

		// Calculate amount based on room type and duration
		amount = s.CalculateBookingAmount(booking)
		orderID = fmt.Sprintf("BOOK-%d-%d", bookingID, time.Now().Unix())
	} else {
		return nil, fmt.Errorf("either booking_id or invoice_id must be provided")
	}

	// Create Snap request
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(amount),
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: customerDetails.FirstName,
			LName: customerDetails.LastName,
			Email: customerDetails.Email,
			Phone: customerDetails.Phone,
		},
	}

	// Generate token
	snapResp, err := s.snapClient.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate Snap token: %w", err)
	}

	// Create token record
	tokenRecord := &entity.MidtransSnapToken{
		BookingID:   bookingID,
		InvoiceID:   invoiceID,
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
		ExpiryTime:  func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
		CreatedAt:   time.Now(),
	}

	// Save token
	if err := s.midtransRepo.SaveSnapToken(ctx, tokenRecord); err != nil {
		log.Printf("Warning: Failed to save Snap token: %v", err)
	}

	return tokenRecord, nil
}

// CalculateBookingAmount calculates amount based on room type and booking duration
func (s *MidtransService) CalculateBookingAmount(booking *entity.Booking) float64 {
	duration := booking.CheckOut.Sub(booking.CheckIn)
	days := int(duration.Hours() / 24)
	if days < 1 {
		days = 1
	}

	isMonthly := days >= 30
	var amount float64

	switch booking.Room.Classification {
	case "mahasiswa", "laki_laki":
		if isMonthly {
			months := float64(days) / 30.0
			amount = 300000 * months
		} else {
			amount = 100000 * float64(days)
		}
	case "mahasiswi", "perempuan":
		if isMonthly {
			months := float64(days) / 30.0
			amount = 350000 * months
		} else {
			amount = 100000 * float64(days)
		}
	case "non_mahasiswa", "pihak_luar":
		if isMonthly {
			months := float64(days) / 30.0
			amount = 500000 * months
		} else {
			amount = 150000 * float64(days)
		}
	case "ruang_rapat", "VIP":
		amount = 500000 * float64(days)
	default:
		if isMonthly {
			months := float64(days) / 30.0
			amount = 500000 * months
		} else {
			amount = 150000 * float64(days)
		}
	}

	return amount
}

// Helper methods to get booking and invoice details
func (s *MidtransService) GetBookingDetails(ctx context.Context, bookingID int) (*entity.Booking, error) {
	// This would typically call a booking repository
	// For now, return an error indicating this needs to be implemented
	return nil, fmt.Errorf("booking details retrieval not implemented - need booking repository")
}

func (s *MidtransService) GetInvoiceDetails(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	// This would typically call an invoice repository
	// For now, return an error indicating this needs to be implemented
	return nil, fmt.Errorf("invoice details retrieval not implemented - need invoice repository")
}

// GetPaymentLinks retrieves configured payment links
func (s *MidtransService) GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	return s.midtransRepo.GetPaymentLinks(ctx, tenantType, rentalType)
}

// CreatePaymentLink creates a new payment link configuration
func (s *MidtransService) CreatePaymentLink(ctx context.Context, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error) {
	link := &entity.PaymentLink{
		TenantType:  tenantType,
		RentalType:  rentalType,
		PaymentLink: paymentURL,
		LinkCode:    linkCode,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.midtransRepo.CreatePaymentLink(ctx, link)
}

// UpdatePaymentLink updates an existing payment link
func (s *MidtransService) UpdatePaymentLink(ctx context.Context, id int, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error) {
	link := &entity.PaymentLink{
		ID:          id,
		TenantType:  tenantType,
		RentalType:  rentalType,
		PaymentLink: paymentURL,
		LinkCode:    linkCode,
		UpdatedAt:   time.Now(),
	}

	return s.midtransRepo.UpdatePaymentLink(ctx, link)
}
