package midtrans

import (
	"context"
	"crypto/sha512"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
	midtranssdk "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransUsecase handles business logic for Midtrans integration
type MidtransUsecase struct {
	midtransRepo     entity.MidtransRepository
	paymentLinkRepo  entity.MidtransRepository // If payment links are part of the same interface
	paymentRepo      entity.PaymentRepository
	invoiceRepo      entity.InvoiceRepository
	midtransConfig   *config.MidtransConfig
	snapClient       *snap.Client
	coreAPIClient    *coreapi.Client
	fallbackPayLinks map[string]string
}

// NewMidtransUsecase creates a new Midtrans usecase instance
func NewMidtransUsecase(
	midtransRepo entity.MidtransRepository,
	paymentLinkRepo entity.MidtransRepository, // If needed, or use midtransRepo for both
	paymentRepo entity.PaymentRepository,
	invoiceRepo entity.InvoiceRepository,
	snapClient *snap.Client,
	coreAPIClient *coreapi.Client,
	config *config.MidtransConfig,
) *MidtransUsecase {
	return &MidtransUsecase{
		midtransRepo:    midtransRepo,
		paymentLinkRepo: paymentLinkRepo,
		paymentRepo:     paymentRepo,
		invoiceRepo:     invoiceRepo,
		snapClient:      snapClient,
		coreAPIClient:   coreAPIClient,
		midtransConfig:  config,
	}
}

// InitiatePayment creates a new payment using Midtrans
func (u *MidtransUsecase) InitiatePayment(
	ctx context.Context,
	bookingID,
	invoiceID int,
	amount float64,
	paymentType string,
	customerDetails interface{},
	orderID string,
	items []entity.PaymentItem) (*entity.Payment, error) {

	// Generate order ID if not provided
	if orderID == "" {
		orderID = u.GenerateOrderID()
	}

	// Create new payment record
	payment := &entity.Payment{
		BookingID:      bookingID,
		InvoiceID:      invoiceID,
		Amount:         amount,
		Status:         "pending", // Use string literal instead of undefined constant
		PaymentMethod:  "midtrans",
		PaymentChannel: paymentType,
		TransactionID:  orderID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	// Get the invoice to obtain tenant ID
	invoice, getInvoiceErr := u.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if getInvoiceErr != nil {
		return nil, fmt.Errorf("error getting invoice: %w", getInvoiceErr)
	}
	payment.TenantID = invoice.TenantID

	// Create payment record in database
	if err := u.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("error creating payment record: %w", err)
	}

	// Convert customer details to proper type
	var customerDetail *entity.CustomerDetails
	switch v := customerDetails.(type) {
	case *entity.CustomerDetails:
		customerDetail = v
	case entity.CustomerDetails:
		customerDetail = &v
	default:
		return nil, errors.New("invalid customer details type")
	}

	// Create transaction in Midtrans
	snapReq := &snap.Request{
		TransactionDetails: midtranssdk.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(amount),
		},
		CustomerDetail: &midtranssdk.CustomerDetails{
			FName: customerDetail.FirstName,
			LName: customerDetail.LastName,
			Email: customerDetail.Email,
			Phone: customerDetail.Phone,
			BillAddr: &midtranssdk.CustomerAddress{
				FName:       customerDetail.FirstName,
				LName:       customerDetail.LastName,
				Phone:       customerDetail.Phone,
				Address:     customerDetail.Address,
				City:        customerDetail.City,
				Postcode:    customerDetail.PostalCode,
				CountryCode: customerDetail.Country,
			},
			ShipAddr: &midtranssdk.CustomerAddress{
				FName:       customerDetail.FirstName,
				LName:       customerDetail.LastName,
				Phone:       customerDetail.Phone,
				Address:     customerDetail.Address,
				City:        customerDetail.City,
				Postcode:    customerDetail.PostalCode,
				CountryCode: customerDetail.Country,
			},
		},
	}

	// Add payment items
	if len(items) > 0 {
		itemDetails := make([]midtranssdk.ItemDetails, len(items))
		for i, item := range items {
			itemDetails[i] = midtranssdk.ItemDetails{
				ID:    item.ID,
				Name:  item.Name,
				Price: int64(item.Price),
				Qty:   int32(item.Quantity),
			}
		}
		snapReq.Items = &itemDetails
	}

	// Set callbacks
	snapReq.Callbacks = &snap.Callbacks{
		Finish: u.midtransConfig.NotificationURL,
	}

	// Generate Snap Token
	snapResp, err := u.snapClient.CreateTransaction(snapReq)
	if err != nil {
		// Update payment status to failed
		payment.Status = "failed" // Use string literal
		payment.Notes = fmt.Sprintf("Failed to create Midtrans transaction: %s", err.Error())
		u.paymentRepo.Update(ctx, payment)

		return nil, fmt.Errorf("failed to create Midtrans transaction: %w", err)
	}

	// Save transaction details
	transaction := &entity.MidtransTransaction{
		OrderID:           orderID,
		PaymentID:         payment.ID,
		GrossAmount:       amount,
		StatusCode:        "201",
		TransactionStatus: entity.MidtransStatusPending,
		PaymentType:       paymentType,
		TransactionTime:   time.Now(),
		RawResponse: map[string]interface{}{
			"token":        snapResp.Token,
			"redirect_url": snapResp.RedirectURL,
		},
	}

	// Save transaction record
	if err := u.midtransRepo.SaveTransaction(ctx, transaction); err != nil {
		log.Printf("Warning: Failed to save Midtrans transaction: %v", err)
	}

	// Save Snap token for frontend
	token := &entity.MidtransSnapToken{
		BookingID:   bookingID,
		InvoiceID:   invoiceID,
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
		CreatedAt:   time.Now(),
	}

	// Set expiry time to 24 hours from now
	expiryTime := time.Now().Add(24 * time.Hour)
	token.ExpiryTime = &expiryTime

	// Save token
	if err := u.midtransRepo.SaveSnapToken(ctx, token); err != nil {
		log.Printf("Warning: Failed to save Midtrans Snap token: %v", err)
	}

	// Update payment with URL
	payment.PaymentURL = snapResp.RedirectURL
	if err := u.paymentRepo.Update(ctx, payment); err != nil {
		log.Printf("Warning: Failed to update payment with URL: %v", err)
	}

	return payment, nil
}

// HandleCallback processes Midtrans callback/notification
func (u *MidtransUsecase) HandleCallback(ctx context.Context,
	transactionID,
	orderID,
	statusCode,
	transactionStatus,
	paymentType string,
	grossAmount float64,
	transactionTime time.Time,
	signatureKey string) (*entity.Payment, error) {

	// Log the callback
	log.Printf("Received Midtrans callback: orderID=%s, status=%s", orderID, transactionStatus)

	// Validate signature
	if !u.ValidateCallback(map[string]interface{}{
		"order_id":      orderID,
		"status_code":   statusCode,
		"gross_amount":  grossAmount,
		"signature_key": signatureKey,
	}) {
		return nil, errors.New("invalid callback signature")
	}

	// Find existing transaction
	transaction, getErr := u.midtransRepo.GetTransactionByOrderID(ctx, orderID)
	if getErr != nil || transaction == nil {
		// Create new transaction if not found
		transaction = &entity.MidtransTransaction{
			OrderID:           orderID,
			TransactionID:     transactionID,
			StatusCode:        statusCode,
			TransactionStatus: entity.MidtransTransactionStatus(transactionStatus),
			FraudStatus:       "",
			PaymentType:       paymentType,
			GrossAmount:       grossAmount,
			TransactionTime:   transactionTime,
			SignatureKey:      signatureKey,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
			RawResponse:       map[string]interface{}{},
		}
		if err := u.midtransRepo.SaveTransaction(ctx, transaction); err != nil {
			log.Printf("Error saving new transaction: %v", err)
		}

		return nil, fmt.Errorf("transaction with order ID %s not found", orderID)
	}

	// Update transaction status
	transaction.TransactionID = transactionID
	transaction.StatusCode = statusCode
	transaction.TransactionStatus = entity.MidtransTransactionStatus(transactionStatus)
	transaction.PaymentType = paymentType
	transaction.TransactionTime = transactionTime
	transaction.SignatureKey = signatureKey
	transaction.UpdatedAt = time.Now()

	// Update transaction in database
	if err := u.midtransRepo.UpdateTransaction(ctx, transaction); err != nil {
		log.Printf("Error updating transaction: %v", err)
	}

	// Get payment by transaction ID (order ID)
	payment, payErr := u.paymentRepo.GetByTransactionID(ctx, orderID)
	if payErr != nil {
		return nil, fmt.Errorf("payment with transaction ID %s not found: %w", orderID, payErr)
	}

	// Only update if payment method is midtrans
	if payment.PaymentMethod != entity.PaymentMethodMidtrans {
		log.Printf("[Midtrans Callback] Ignored: Payment %d is not a Midtrans payment (method: %s)", payment.ID, payment.PaymentMethod)
		return payment, nil // Do not update manual payments
	}

	// Update payment status based on transaction status
	switch entity.MidtransTransactionStatus(transactionStatus) {
	case entity.MidtransStatusCapture, entity.MidtransStatusSettlement:
		payment.Status = "verified" // Use string literal
		payment.PaymentDate = &transactionTime
	case entity.MidtransStatusDeny, entity.MidtransStatusCancel, entity.MidtransStatusFailure:
		payment.Status = "failed" // Use string literal
	case entity.MidtransStatusExpire:
		payment.Status = "expired" // Use string literal
	case entity.MidtransStatusPending:
		payment.Status = "pending" // Use string literal
	}

	// Update payment in database
	if err := u.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("error updating payment status: %w", err)
	}

	return payment, nil
}

// CheckPaymentStatus checks the status of a Midtrans transaction
func (u *MidtransUsecase) CheckPaymentStatus(ctx context.Context, orderID string) (*entity.MidtransTransaction, error) {
	// First check local database
	transaction, getErr := u.midtransRepo.GetTransactionByOrderID(ctx, orderID)
	if getErr != nil {
		return nil, fmt.Errorf("transaction with order ID %s not found", orderID)
	}

	// If transaction status is final, return it directly
	if transaction.TransactionStatus == entity.MidtransStatusCapture ||
		transaction.TransactionStatus == entity.MidtransStatusSettlement ||
		transaction.TransactionStatus == entity.MidtransStatusDeny ||
		transaction.TransactionStatus == entity.MidtransStatusCancel ||
		transaction.TransactionStatus == entity.MidtransStatusExpire ||
		transaction.TransactionStatus == entity.MidtransStatusFailure {
		return transaction, nil
	}

	// Otherwise, check status from Midtrans API
	resp, err := u.coreAPIClient.CheckTransaction(orderID)
	if err != nil {
		return nil, fmt.Errorf("error checking transaction status from Midtrans: %w", err)
	}

	// Update transaction status
	transaction.TransactionID = resp.TransactionID
	transaction.StatusCode = resp.StatusCode
	transaction.TransactionStatus = entity.MidtransTransactionStatus(resp.TransactionStatus)
	transaction.FraudStatus = resp.FraudStatus
	transaction.UpdatedAt = time.Now()

	// Update raw response
	transaction.RawResponse = map[string]interface{}{
		"status_code":              resp.StatusCode,
		"status_message":           resp.StatusMessage,
		"transaction_id":           resp.TransactionID,
		"masked_card":              resp.MaskedCard,
		"order_id":                 resp.OrderID,
		"payment_type":             resp.PaymentType,
		"transaction_time":         resp.TransactionTime,
		"transaction_status":       resp.TransactionStatus,
		"fraud_status":             resp.FraudStatus,
		"gross_amount":             resp.GrossAmount,
		"approval_code":            resp.ApprovalCode,
		"eci":                      resp.Eci, // Fix case sensitivity
		"bank":                     resp.Bank,
		"currency":                 resp.Currency,
		"channel_response_code":    resp.ChannelResponseCode,
		"channel_response_message": resp.ChannelResponseMessage,
		"card_type":                resp.CardType,
	}

	// Update transaction in database
	if err := u.midtransRepo.UpdateTransaction(ctx, transaction); err != nil {
		log.Printf("Error updating transaction: %v", err)
	}

	// Update associated payment
	payment, payErr := u.paymentRepo.GetByTransactionID(ctx, orderID)
	if payErr == nil {
		// Update payment status based on transaction status
		switch transaction.TransactionStatus {
		case entity.MidtransStatusCapture, entity.MidtransStatusSettlement:
			payment.Status = "verified" // Use string literal
			transactionTime, _ := time.Parse("2006-01-02 15:04:05", resp.TransactionTime)
			payment.PaymentDate = &transactionTime
		case entity.MidtransStatusDeny, entity.MidtransStatusCancel, entity.MidtransStatusFailure:
			payment.Status = "failed" // Use string literal
		case entity.MidtransStatusExpire:
			payment.Status = "expired" // Use string literal
		}

		// Update payment
		updateErr := u.paymentRepo.Update(ctx, payment)
		if updateErr != nil {
			log.Printf("Error updating payment: %v", updateErr)
		}
	}

	return transaction, nil
}

// GenerateSnapToken generates a Snap token for frontend integration
func (u *MidtransUsecase) GenerateSnapToken(ctx context.Context, bookingID, invoiceID int, customerDetails *entity.CustomerDetails) (*entity.MidtransSnapToken, error) {
	// Cek apakah sudah ada snap token aktif untuk booking/invoice ini
	existing, err := u.midtransRepo.GetSnapTokenByBookingOrInvoice(ctx, bookingID, invoiceID)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.ExpiryTime != nil && existing.ExpiryTime.After(time.Now()) && !existing.IsUsed {
		return existing, nil
	}

	// Get invoice
	invoice, err := u.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("error getting invoice: %w", err)
	}

	// Generate order ID
	orderID := u.GenerateOrderID()

	// Create Snap request
	snapReq := &snap.Request{
		TransactionDetails: midtranssdk.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(invoice.TotalAmount),
		},
		CustomerDetail: &midtranssdk.CustomerDetails{
			FName: customerDetails.FirstName,
			LName: customerDetails.LastName,
			Email: customerDetails.Email,
			Phone: customerDetails.Phone,
			BillAddr: &midtranssdk.CustomerAddress{
				FName:       customerDetails.FirstName,
				LName:       customerDetails.LastName,
				Phone:       customerDetails.Phone,
				Address:     customerDetails.Address,
				City:        customerDetails.City,
				Postcode:    customerDetails.PostalCode,
				CountryCode: customerDetails.Country,
			},
		},
	}

	// Add callback URL
	snapReq.Callbacks = &snap.Callbacks{
		Finish: u.midtransConfig.NotificationURL,
	}

	// Generate Snap token
	snapResp, err := u.snapClient.CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("error generating Snap token: %w", err)
	}

	// Create Snap token record
	token := &entity.MidtransSnapToken{
		BookingID:   bookingID,
		InvoiceID:   invoiceID,
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
		CreatedAt:   time.Now(),
	}

	// Set expiry time to 24 hours from now
	expiryTime := time.Now().Add(24 * time.Hour)
	token.ExpiryTime = &expiryTime

	// Save token
	if err := u.midtransRepo.SaveSnapToken(ctx, token); err != nil {
		return nil, fmt.Errorf("error saving Snap token: %w", err)
	}

	// Create payment record
	payment := &entity.Payment{
		BookingID:      bookingID,
		TenantID:       invoice.TenantID,
		InvoiceID:      invoiceID,
		Amount:         invoice.TotalAmount,
		Status:         "pending", // Use string literal
		PaymentMethod:  "midtrans",
		PaymentChannel: "snap",
		TransactionID:  orderID,
		PaymentURL:     snapResp.RedirectURL,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save payment
	if err := u.paymentRepo.Create(ctx, payment); err != nil {
		log.Printf("Error saving payment: %v", err)
	}

	// Save transaction
	transaction := &entity.MidtransTransaction{
		OrderID:           orderID,
		PaymentID:         payment.ID,
		StatusCode:        "201",
		TransactionStatus: entity.MidtransStatusPending,
		GrossAmount:       invoice.TotalAmount,
		TransactionTime:   time.Now(),
		RawResponse: map[string]interface{}{
			"token":        snapResp.Token,
			"redirect_url": snapResp.RedirectURL,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.midtransRepo.SaveTransaction(ctx, transaction); err != nil {
		log.Printf("Error saving transaction: %v", err)
	}

	return token, nil
}

// GetPaymentLinks retrieves payment links
func (u *MidtransUsecase) GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	// Try to get configured payment links from database
	links, getLinksErr := u.paymentLinkRepo.GetPaymentLinks(ctx, tenantType, rentalType)
	if getLinksErr != nil || len(links) == 0 {
		// If no links found, return fallback links
		fallbackKey := fmt.Sprintf("%s_%s", tenantType, rentalType)
		fallbackLink, exists := u.fallbackPayLinks[fallbackKey]
		if !exists {
			return nil, errors.New("no payment links found for the specified type")
		}

		// Create a payment link from fallback
		return []entity.PaymentLink{
			{
				TenantType:  tenantType,
				RentalType:  rentalType,
				PaymentLink: fallbackLink,
				LinkCode:    fallbackKey,
			},
		}, nil
	}

	return links, nil
}

// CreatePaymentLink creates a new payment link
func (u *MidtransUsecase) CreatePaymentLink(ctx context.Context, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error) {
	// Validate input
	if tenantType == "" || rentalType == "" || paymentURL == "" {
		return nil, errors.New("tenant type, rental type, and payment URL are required")
	}

	// Create payment link entity
	link := &entity.PaymentLink{
		TenantType:  tenantType,
		RentalType:  rentalType,
		PaymentLink: paymentURL,
		LinkCode:    linkCode,
	}

	// Save to repository - capture both the link and error
	newLink, err := u.paymentLinkRepo.CreatePaymentLink(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment link: %w", err)
	}

	return newLink, nil
}

// UpdatePaymentLink updates an existing payment link
func (u *MidtransUsecase) UpdatePaymentLink(ctx context.Context, linkID int, tenantType, rentalType, paymentURL, linkCode string) (*entity.PaymentLink, error) {
	// Validate input
	if linkID <= 0 || tenantType == "" || rentalType == "" || paymentURL == "" {
		return nil, errors.New("link ID, tenant type, rental type, and payment URL are required")
	}

	// Check if link exists
	links, err := u.paymentLinkRepo.GetPaymentLinks(ctx, "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to check payment links: %w", err)
	}

	var found bool
	for _, l := range links {
		if l.ID == linkID {
			found = true
			break
		}
	}

	if !found {
		return nil, errors.New("payment link not found")
	}

	// Update payment link entity
	link := &entity.PaymentLink{
		ID:          linkID,
		TenantType:  tenantType,
		RentalType:  rentalType,
		PaymentLink: paymentURL,
		LinkCode:    linkCode,
	}

	// Save to repository - capture both the updated link and error
	updatedLink, err := u.paymentLinkRepo.UpdatePaymentLink(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment link: %w", err)
	}

	return updatedLink, nil
}

// GenerateOrderID generates a unique order ID
func (u *MidtransUsecase) GenerateOrderID() string {
	// Format: RUSUNAWA-{timestamp}-{uuid}
	id := fmt.Sprintf("RUSUNAWA-%d-%s",
		time.Now().Unix(),
		uuid.New().String()[:8])

	return id
}

// ValidateCallback validates the callback signature
func (u *MidtransUsecase) ValidateCallback(data map[string]interface{}) bool {
	// In production, you would validate the signature here
	// For simplicity, we'll just return true in development
	if u.midtransConfig == nil || u.midtransConfig.Environment != "production" {
		return true
	}

	// Extract fields needed for signature validation
	orderID, _ := data["order_id"].(string)
	statusCode, _ := data["status_code"].(string)
	grossAmount, _ := data["gross_amount"].(float64)
	signatureKey, _ := data["signature_key"].(string)

	// Convert gross amount to string
	grossAmountStr := strconv.FormatFloat(grossAmount, 'f', 2, 64)

	// Calculate expected signature - use the appropriate way to calculate signature
	// based on Midtrans docs
	var expectedSignature string

	// For production, implement the proper signature calculation
	// Following example from Midtrans docs:
	if u.midtransConfig.Environment == "production" {
		hash := sha512.New()
		payload := orderID + statusCode + grossAmountStr + u.midtransConfig.ServerKey
		hash.Write([]byte(payload))
		expectedSignature = fmt.Sprintf("%x", hash.Sum(nil))
	} else {
		// For sandbox, we'll just accept any signature for simplicity
		return true
	}

	// Compare with received signature
	return expectedSignature == signatureKey
}
