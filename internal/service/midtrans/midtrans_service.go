package midtrans

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransService handles integration with Midtrans payment gateway
type MidtransService struct {
	client *coreapi.Client
	snap   snap.Client
	env    string
}

// NewMidtransService creates a new Midtrans service
func NewMidtransService() *MidtransService {
	// Get environment variables
	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	if serverKey == "" {
		serverKey = "SB-Mid-server-pCFSYDFIxrBfY8WpAlZQ14TK" // Use the provided sandbox key
		log.Println("Warning: Using default sandbox server key")
	}

	clientKey := os.Getenv("MIDTRANS_CLIENT_KEY")
	if clientKey == "" {
		clientKey = "SB-Mid-client-jVvddRZnvmOL_WKc" // Use the provided sandbox key
		log.Println("Warning: Using default sandbox client key")
	}

	env := os.Getenv("MIDTRANS_ENVIRONMENT")
	if env == "" {
		env = "sandbox"
		log.Println("Warning: MIDTRANS_ENVIRONMENT not set, using sandbox environment")
	}

	// Set Midtrans environment
	var environment midtrans.EnvironmentType
	if env == "production" {
		environment = midtrans.Production
	} else {
		environment = midtrans.Sandbox
	}

	// Initialize coreapi client
	client := coreapi.Client{}
	client.New(serverKey, environment)

	// Initialize snap client
	snapClient := snap.Client{}
	snapClient.New(serverKey, environment)

	return &MidtransService{
		client: &client,
		snap:   snapClient,
		env:    env,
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

// Action represents a payment action in Midtrans
type Action struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// VirtualAccountDetail represents a virtual account detail from Midtrans response
type VirtualAccountDetail struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

// CreateTransaction creates a payment transaction in Midtrans
func (s *MidtransService) CreateTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	// Create unique order ID using invoice number and timestamp
	orderID := fmt.Sprintf("%s-%d", invoice.InvoiceNo, time.Now().Unix())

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
			Bank: midtrans.Bank(payment.PaymentChannel), // Convert string to midtrans.Bank type
		},
	}

	// Set expiry time if needed (using proper field names from the SDK)
	if !payment.ExpiryTime.IsZero() {
		// Use the correct structure for expiry
		req.CustomExpiry = &coreapi.CustomExpiry{
			ExpiryDuration: 24,
			Unit:           "hour",
		}
	}

	// Set customer details if available from booking
	if invoice.Booking != nil && invoice.Booking.Tenant != nil {
		tenant := invoice.Booking.Tenant

		// Access user info through proper entity fields - using our tenant structure
		req.CustomerDetails = &midtrans.CustomerDetails{
			FName: "Customer", // Default name if unavailable
			Email: "customer@example.com",
			Phone: tenant.Phone,
		}

		// Try to get name and email if available in the tenant
		// No type assertion needed since tenant is already *entity.Tenant
		if tenant.Name != "" {
			req.CustomerDetails.FName = tenant.Name
		}
		if tenant.Email != "" {
			req.CustomerDetails.Email = tenant.Email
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
	// Set up e-wallet transaction details
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(payment.Amount),
		},
		EnabledPayments: []snap.SnapPaymentType{
			snap.PaymentTypeGopay,
			snap.PaymentTypeShopeepay,
		},
	}

	// Set expiry time if supported by using Callbacks
	snapReq.Callbacks = &snap.Callbacks{
		Finish: fmt.Sprintf("https://rusunawa.com/payments/%s/complete", orderID),
	}

	// Set customer details if available from booking
	if invoice.Booking != nil && invoice.Booking.Tenant != nil {
		tenant := invoice.Booking.Tenant
		// Access user info through proper entity fields
		snapReq.CustomerDetail = &midtrans.CustomerDetails{
			FName: "Customer", // Default name if unavailable
			Email: "customer@example.com",
			Phone: tenant.Phone,
		}

		// Add user details if available through proper relationships
		// This will need to be adjusted based on your actual entity structure
	}

	// Create Snap transaction
	snapResp, err := s.snap.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans create snap transaction failed: %w", err)
	}

	// Convert response to our standardized format
	response := &MidtransResponse{
		TransactionID: orderID,
		OrderID:       orderID,
		GrossAmount:   fmt.Sprintf("%d", snapReq.TransactionDetails.GrossAmt),
		PaymentType:   "e_wallet",
		RedirectURL:   snapResp.RedirectURL,
	}

	// Extract actions manually if needed
	actions := []map[string]string{}

	// If there's token, add deeplink and QR code actions
	if snapResp.Token != "" {
		actions = append(actions, map[string]string{
			"name": "generate-qr-code",
			"url":  fmt.Sprintf("https://api.midtrans.com/v2/qris/%s/qr-code", snapResp.Token),
		})

		actions = append(actions, map[string]string{
			"name": "deeplink-redirect",
			"url":  snapResp.RedirectURL,
		})
	}

	response.Actions = actions

	return response, nil
}

// createCreditCardTransaction creates a credit card transaction
func (s *MidtransService) createCreditCardTransaction(orderID string, payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	// Set up credit card transaction details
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

	// Set customer details if available from booking
	if invoice.Booking != nil && invoice.Booking.Tenant != nil {
		tenant := invoice.Booking.Tenant
		// Access user info through proper entity fields
		snapReq.CustomerDetail = &midtrans.CustomerDetails{
			FName: "Customer", // Default name if unavailable
			Email: "customer@example.com",
			Phone: tenant.Phone,
		}

		// Add user details if available through proper relationships
		// This will need to be adjusted based on your actual entity structure
	}

	// Create Snap transaction
	snapResp, err := s.snap.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans create snap transaction failed: %w", err)
	}

	// Convert response to our standardized format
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
	// Make API call to get transaction status
	resp, err := s.client.CheckTransaction(transactionID)
	if err != nil {
		return nil, fmt.Errorf("midtrans check transaction failed: %w", err)
	}

	// Parse response
	response := &MidtransResponse{
		TransactionID:     resp.TransactionID,
		OrderID:           resp.OrderID,
		GrossAmount:       resp.GrossAmount,
		PaymentType:       resp.PaymentType,
		TransactionTime:   resp.TransactionTime,
		TransactionStatus: resp.TransactionStatus,
		FraudStatus:       resp.FraudStatus,
	}

	return response, nil
}

// GetMidtransClientKey returns the Midtrans client key
func (s *MidtransService) GetMidtransClientKey() string {
	return os.Getenv("MIDTRANS_CLIENT_KEY")
}

// GetSnapToken generates a Snap token for frontend integration
func (s *MidtransService) GetSnapToken(invoice *entity.Invoice, customer *entity.Tenant) (string, error) {
	// Create Snap request
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  invoice.InvoiceNo,
			GrossAmt: int64(invoice.Amount),
		},
		EnabledPayments: []snap.SnapPaymentType{
			snap.PaymentTypeCreditCard,
			snap.PaymentTypeBankTransfer,
			snap.PaymentTypeGopay,
			snap.PaymentTypeShopeepay,
		},
	}

	// Add customer details if available
	if customer != nil {
		req.CustomerDetail = &midtrans.CustomerDetails{
			FName: customer.Phone, // Using Phone as name since User field is not available
			Email: "customer@example.com",
			Phone: customer.Phone,
		}
	}

	// Create transaction
	snapResp, err := s.snap.CreateTransaction(req)
	if err != nil {
		return "", fmt.Errorf("failed to create snap token: %w", err)
	}

	return snapResp.Token, nil
}

// ValidateCallback validates a callback payload from Midtrans
func (s *MidtransService) ValidateCallback(signatureKey string) bool {
	// In a real implementation, this would validate the signature
	// For now, just return true
	return signatureKey != ""
}

// CreateSimplifiedTransaction is a simplified version that just handles redirection to pre-generated links
// It doesn't actually create a new transaction in Midtrans but uses pre-generated payment links
func (s *MidtransService) CreateSimplifiedTransaction(payment *entity.Payment, invoice *entity.Invoice) (*MidtransResponse, error) {
	// This is now simplified - just return a basic response since we're using pre-generated links
	// In a real scenario with pre-generated links, you wouldn't need to call this
	return &MidtransResponse{
		TransactionID: payment.TransactionID,
		OrderID:       payment.TransactionID,
		RedirectURL:   payment.PaymentURL,
	}, nil
}
