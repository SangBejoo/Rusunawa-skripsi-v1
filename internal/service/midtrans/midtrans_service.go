package midtrans

import (
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransService handles integration with Midtrans payment gateway
type MidtransService struct {
	client     *coreapi.Client
	snap       snap.Client
	env        string
	config     *config.MidtransConfig
	merchantID string
}

// NewMidtransService creates a new Midtrans service
func NewMidtransService(config *config.MidtransConfig) *MidtransService {
	// Set environment
	var environment midtrans.EnvironmentType
	if config.Environment == "production" {
		environment = midtrans.Production
	} else {
		environment = midtrans.Sandbox
	}

	// Initialize coreapi client
	client := coreapi.Client{}
	client.New(config.ServerKey, environment)

	// Initialize snap client
	snapClient := snap.Client{}
	snapClient.New(config.ServerKey, environment)

	return &MidtransService{
		client:     &client,
		snap:       snapClient,
		env:        config.Environment,
		config:     config,
		merchantID: config.MerchantID,
	}
}

// MidtransResponse represents the response from Midtrans API
type MidtransResponse struct {
	TransactionID         string                 `json:"transaction_id"`
	OrderID               string                 `json:"order_id"`
	GrossAmount           string                 `json:"gross_amount"`
	PaymentType           string                 `json:"payment_type"`
	TransactionTime       string                 `json:"transaction_time"`
	TransactionStatus     string                 `json:"transaction_status"`
	FraudStatus           string                 `json:"fraud_status"`
	Currency              string                 `json:"currency"`
	RedirectURL           string                 `json:"redirect_url"`
	Actions               []map[string]string    `json:"actions"`
	VirtualAccountNumbers []VirtualAccountDetail `json:"va_numbers"`
}

// VirtualAccountDetail represents a virtual account detail from Midtrans response
type VirtualAccountDetail struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

// CreateTransaction creates a payment transaction in Midtrans
func (s *MidtransService) CreateTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	// Create unique order ID
	orderID := fmt.Sprintf("PAY-%d-%d", payment.PaymentID, time.Now().Unix())

	// Set up payment details based on payment method
	switch payment.PaymentMethod {
	case "bank_transfer":
		return s.createBankTransferTransaction(orderID, payment, invoice)
	case "e_wallet":
		return s.createEWalletTransaction(orderID, payment, invoice)
	case "credit_card":
		return s.createCreditCardTransaction(orderID, payment, invoice)
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", payment.PaymentMethod)
	}
}

// createBankTransferTransaction creates a bank transfer transaction
func (s *MidtransService) createBankTransferTransaction(orderID string, payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	// Set up bank transfer details
	req := &coreapi.ChargeReq{
		PaymentType: coreapi.PaymentTypeBankTransfer,
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(payment.Amount),
		},
		BankTransfer: &coreapi.BankTransferDetails{
			Bank: midtrans.Bank(payment.PaymentChannel),
		},
		CustomExpiry: &coreapi.CustomExpiry{
			ExpiryDuration: 24,
			Unit:           "hour",
		},
	}

	// Set customer details if available
	if invoice.Tenant != nil {
		req.CustomerDetails = &midtrans.CustomerDetails{
			FName: invoice.Tenant.Name,
			Email: invoice.Tenant.Email,
			Phone: invoice.Tenant.Phone,
		}
	}

	// Make API call
	chargeResp, err := s.client.ChargeTransaction(req)
	if err != nil {
		return nil, fmt.Errorf("midtrans charge transaction failed: %w", err)
	}

	// Parse response
	response := &MidtransResponse{
		TransactionID:     chargeResp.TransactionID,
		OrderID:           chargeResp.OrderID,
		GrossAmount:       chargeResp.GrossAmount,
		PaymentType:       chargeResp.PaymentType,
		TransactionTime:   chargeResp.TransactionTime,
		TransactionStatus: chargeResp.TransactionStatus,
		FraudStatus:       chargeResp.FraudStatus,
		Currency:          string(chargeResp.Currency),
	}

	// Extract virtual account details
	if va := chargeResp.VaNumbers; len(va) > 0 {
		vaDetails := make([]VirtualAccountDetail, len(va))
		for i, v := range va {
			vaDetails[i] = VirtualAccountDetail{
				Bank:     v.Bank,
				VANumber: v.VANumber,
			}
		}
		response.VirtualAccountNumbers = vaDetails
	}

	return response, nil
}

// createEWalletTransaction creates an e-wallet transaction
func (s *MidtransService) createEWalletTransaction(orderID string, payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(payment.Amount),
		},
		EnabledPayments: []snap.SnapPaymentType{
			snap.PaymentTypeGopay,
			snap.PaymentTypeShopeepay,
		},
		Callbacks: &snap.Callbacks{
			Finish: fmt.Sprintf("%s/payments/%s/complete", s.config.CallbackBaseURL, orderID),
		},
	}

	if invoice.Tenant != nil {
		snapReq.CustomerDetail = &midtrans.CustomerDetails{
			FName: invoice.Tenant.Name,
			Email: invoice.Tenant.Email,
			Phone: invoice.Tenant.Phone,
		}
	}

	snapResp, err := s.snap.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans create snap transaction failed: %w", err)
	}

	response := &MidtransResponse{
		TransactionID: orderID,
		OrderID:       orderID,
		GrossAmount:   fmt.Sprintf("%d", snapReq.TransactionDetails.GrossAmt),
		PaymentType:   "e_wallet",
		RedirectURL:   snapResp.RedirectURL,
	}

	actions := []map[string]string{
		{
			"name": "deeplink-redirect",
			"url":  snapResp.RedirectURL,
		},
	}

	if snapResp.Token != "" {
		actions = append(actions, map[string]string{
			"name": "generate-qr-code",
			"url":  fmt.Sprintf("https://api.midtrans.com/v2/qris/%s/qr-code", snapResp.Token),
		})
	}

	response.Actions = actions
	return response, nil
}

// createCreditCardTransaction creates a credit card transaction
func (s *MidtransService) createCreditCardTransaction(orderID string, payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(payment.Amount),
		},
		EnabledPayments: []snap.SnapPaymentType{
			snap.PaymentTypeCreditCard,
		},
		CreditCard: &snap.CreditCardDetails{
			Secure: true,
		},
	}

	if invoice.Tenant != nil {
		snapReq.CustomerDetail = &midtrans.CustomerDetails{
			FName: invoice.Tenant.Name,
			Email: invoice.Tenant.Email,
			Phone: invoice.Tenant.Phone,
		}
	}

	snapResp, err := s.snap.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans create snap transaction failed: %w", err)
	}

	response := &MidtransResponse{
		TransactionID: orderID,
		OrderID:       orderID,
		GrossAmount:   fmt.Sprintf("%d", snapReq.TransactionDetails.GrossAmt),
		PaymentType:   "credit_card",
		RedirectURL:   snapResp.RedirectURL,
	}

	return response, nil
}

// CheckTransactionStatus checks the status of a transaction in Midtrans
func (s *MidtransService) CheckTransactionStatus(transactionID string) (*MidtransResponse, error) {
	resp, err := s.client.CheckTransaction(transactionID)
	if err != nil {
		return nil, fmt.Errorf("midtrans check transaction failed: %w", err)
	}

	return &MidtransResponse{
		TransactionID:     resp.TransactionID,
		OrderID:           resp.OrderID,
		GrossAmount:       resp.GrossAmount,
		PaymentType:       resp.PaymentType,
		TransactionTime:   resp.TransactionTime,
		TransactionStatus: resp.TransactionStatus,
		FraudStatus:       resp.FraudStatus,
	}, nil
}

// ValidateCallback validates a callback payload from Midtrans
func (s *MidtransService) ValidateCallback(signatureKey string) bool {
	// Implement proper signature validation using Midtrans server key
	return signatureKey == s.config.ServerKey
}

// GetClientKey returns the Midtrans client key
func (s *MidtransService) GetClientKey() string {
	return s.config.ClientKey
}
