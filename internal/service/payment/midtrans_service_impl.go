package payment

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransServiceImpl concrete implementation of MidtransService
type MidtransServiceImpl struct {
	snapClient    snap.Client
	coreAPIClient coreapi.Client
	config        *config.MidtransConfig
}

// NewMidtransServiceImpl creates a new Midtrans service implementation
func NewMidtransServiceImpl(config *config.MidtransConfig) *MidtransServiceImpl {
	service := &MidtransServiceImpl{
		config: config,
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

// CreateTransaction creates a new Midtrans transaction
func (m *MidtransServiceImpl) CreateTransaction(ctx context.Context, flow *PaymentFlow, customerDetails *CustomerDetails) (*MidtransResponse, error) {
	// Generate unique order ID
	orderID := fmt.Sprintf("FLOW-%d-%d", flow.ID, time.Now().Unix())

	// Prepare transaction details
	transactionDetails := midtrans.TransactionDetails{
		OrderID:  orderID,
		GrossAmt: int64(flow.TotalAmount),
	}

	// Prepare customer details
	var midtransCustomer *midtrans.CustomerDetails
	if customerDetails != nil {
		midtransCustomer = &midtrans.CustomerDetails{
			FName: customerDetails.FirstName,
			LName: customerDetails.LastName,
			Email: customerDetails.Email,
			Phone: customerDetails.Phone,
		}
	}

	// Prepare items (simplified for now)
	items := []midtrans.ItemDetails{
		{
			ID:    fmt.Sprintf("BOOKING-%d", flow.BookingID),
			Name:  "Room Rental Payment",
			Price: int64(flow.TotalAmount),
			Qty:   1,
		},
	}
	// Create Snap request
	snapReq := &snap.Request{
		TransactionDetails: transactionDetails,
		CustomerDetail:     midtransCustomer,
		Items:              &items,
		EnabledPayments:    snap.AllSnapPaymentType,
		Callbacks: &snap.Callbacks{
			Finish: fmt.Sprintf("%s/payment/success", m.config.CallbackBaseURL),
		},
	}

	// Create transaction
	snapResp, err := m.snapClient.CreateTransaction(snapReq)
	if err != nil {
		log.Printf("Failed to create Midtrans transaction: %v", err)
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	log.Printf("Created Midtrans transaction %s for flow %d", orderID, flow.ID)
	return &MidtransResponse{
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
	}, nil
}

// GetTransactionStatus retrieves transaction status from Midtrans
func (m *MidtransServiceImpl) GetTransactionStatus(ctx context.Context, orderID string) (string, error) {
	// Get transaction status from Midtrans
	transactionStatusResp, err := m.coreAPIClient.CheckTransaction(orderID)
	if err != nil {
		log.Printf("Failed to check transaction status: %v", err)
		return "", fmt.Errorf("failed to check transaction status: %w", err)
	}

	return transactionStatusResp.TransactionStatus, nil
}

// CancelTransaction cancels a Midtrans transaction
func (m *MidtransServiceImpl) CancelTransaction(ctx context.Context, orderID string) error {
	// Cancel transaction in Midtrans
	_, err := m.coreAPIClient.CancelTransaction(orderID)
	if err != nil {
		log.Printf("Failed to cancel transaction %s: %v", orderID, err)
		return fmt.Errorf("failed to cancel transaction: %w", err)
	}

	log.Printf("Cancelled Midtrans transaction %s", orderID)
	return nil
}

// ValidateSignature validates Midtrans callback signature
func (m *MidtransServiceImpl) ValidateSignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	// Create the expected signature
	expectedSignature := fmt.Sprintf("%s%s%s%s", orderID, statusCode, grossAmount, m.config.ServerKey)

	// In production, use proper signature validation with SHA512
	// For now, just log for debugging
	log.Printf("Validating signature for order %s, expected: %s", orderID, expectedSignature)

	// TODO: Implement proper signature validation with SHA512 hash
	return true
}

// MapTransactionStatus maps Midtrans status to internal status
func (m *MidtransServiceImpl) MapTransactionStatus(midtransStatus string) string {
	switch midtransStatus {
	case "capture", "settlement":
		return "verified"
	case "pending":
		return "pending"
	case "deny", "cancel", "expire", "failure":
		return "failed"
	default:
		return "pending"
	}
}
