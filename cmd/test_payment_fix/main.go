package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// MockMidtransClient implements a simple mock for testing
type MockMidtransClient struct{}

func (m *MockMidtransClient) GenerateSnapToken(orderID string, amount float64, description string, customerDetails interface{}, items interface{}) (string, string, error) {
	// Mock successful response
	token := fmt.Sprintf("mock-token-%s", orderID)
	redirectURL := fmt.Sprintf("https://app.sandbox.midtrans.com/snap/v2/vtweb/%s", token)
	return token, redirectURL, nil
}

// MockInvoiceRepo implements a simple mock for testing
type MockInvoiceRepo struct {
	invoiceCounter int
}

func (m *MockInvoiceRepo) Create(ctx context.Context, invoice *entity.Invoice) error {
	m.invoiceCounter++
	invoice.ID = m.invoiceCounter
	return nil
}

func (m *MockInvoiceRepo) Update(ctx context.Context, invoice *entity.Invoice) error {
	// Mock successful update
	return nil
}

func (m *MockInvoiceRepo) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	return nil
}

// MockMidtransRepo implements a simple mock for testing
type MockMidtransRepo struct{}

func (m *MockMidtransRepo) SaveMidtransToken(ctx context.Context, token *entity.MidtransToken) error {
	return nil
}

// MockTenantRepo implements a simple mock for testing
type MockTenantRepo struct{}

func (m *MockTenantRepo) GetByID(ctx context.Context, id int) (*entity.Tenant, error) {
	return &entity.Tenant{
		ID:      id,
		Name:    "Test Tenant",
		Email:   "test@example.com",
		Phone:   "+62123456789",
		Address: "Test Address",
	}, nil
}

func main() {
	fmt.Println("Testing Payment Method Fix...")
	fmt.Println("=============================")

	// Create mock dependencies
	mockClient := &MockMidtransClient{}
	mockInvoiceRepo := &MockInvoiceRepo{}
	mockMidtransRepo := &MockMidtransRepo{}
	mockTenantRepo := &MockTenantRepo{}

	// Simulate the logic from GenerateInvoiceWithMidtrans method
	ctx := context.Background()
	bookingID := 1
	tenantID := 1
	dueDate := time.Now().Add(7 * 24 * time.Hour)
	notes := "Test invoice for payment method fix"
	items := []entity.InvoiceItem{
		{
			Description: "Room rental",
			Quantity:    1,
			UnitPrice:   500000,
			Total:       500000,
		},
	}

	// Test 1: enableMidtrans = false
	fmt.Println("\nTest 1: enableMidtrans = false")
	fmt.Println("------------------------------")

	invoice1, token1, err1 := testGenerateInvoice(ctx, mockClient, mockInvoiceRepo, mockMidtransRepo, mockTenantRepo,
		bookingID, tenantID, dueDate, notes, items, false)

	if err1 != nil {
		log.Printf("Error: %v", err1)
	} else {
		fmt.Printf("Invoice ID: %d\n", invoice1.ID)
		fmt.Printf("Payment Method: %s\n", invoice1.PaymentMethod)
		fmt.Printf("Midtrans Payment ID: %s\n", invoice1.MidtransPaymentID)
		fmt.Printf("Token: %v\n", token1)

		if invoice1.PaymentMethod == "manual" {
			fmt.Println("✅ SUCCESS: Payment method correctly set to 'manual'")
		} else {
			fmt.Println("❌ FAILED: Expected 'manual', got:", invoice1.PaymentMethod)
		}
	}

	// Test 2: enableMidtrans = true
	fmt.Println("\nTest 2: enableMidtrans = true")
	fmt.Println("-----------------------------")

	invoice2, token2, err2 := testGenerateInvoice(ctx, mockClient, mockInvoiceRepo, mockMidtransRepo, mockTenantRepo,
		bookingID+1, tenantID, dueDate, notes, items, true)

	if err2 != nil {
		log.Printf("Error: %v", err2)
	} else {
		fmt.Printf("Invoice ID: %d\n", invoice2.ID)
		fmt.Printf("Payment Method: %s\n", invoice2.PaymentMethod)
		fmt.Printf("Midtrans Payment ID: %s\n", invoice2.MidtransPaymentID)
		if token2 != nil {
			fmt.Printf("Token: %s\n", token2.Token)
			fmt.Printf("Redirect URL: %s\n", token2.RedirectURL)
		}

		if invoice2.PaymentMethod == "midtrans" {
			fmt.Println("✅ SUCCESS: Payment method correctly set to 'midtrans'")
		} else {
			fmt.Println("❌ FAILED: Expected 'midtrans', got:", invoice2.PaymentMethod)
		}

		if invoice2.MidtransPaymentID != "" && len(invoice2.MidtransPaymentID) > 0 {
			fmt.Println("✅ SUCCESS: Midtrans Payment ID is populated")
		} else {
			fmt.Println("❌ FAILED: Midtrans Payment ID is empty")
		}
	}

	fmt.Println("\nTest completed!")
}

// testGenerateInvoice simulates the GenerateInvoiceWithMidtrans method logic
func testGenerateInvoice(ctx context.Context, midtransClient *MockMidtransClient, invoiceRepo *MockInvoiceRepo,
	midtransRepo *MockMidtransRepo, tenantRepo *MockTenantRepo, bookingID, tenantID int, dueDate time.Time,
	notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error) {

	// Get tenant details
	tenant, err := tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Calculate total amount from items
	var totalAmount float64
	for _, item := range items {
		totalAmount += item.Total
	}

	// Generate invoice number
	invoiceNumber := fmt.Sprintf("INV-%s-%d", time.Now().Format("20060102"), bookingID)

	// Create invoice (this is where our fix is applied)
	invoice := &entity.Invoice{
		BookingID:     bookingID,
		TenantID:      tenantID,
		InvoiceNumber: invoiceNumber,
		TotalAmount:   totalAmount,
		Status:        entity.InvoiceUnpaid,
		IssueDate:     time.Now(),
		DueDate:       dueDate,
		Notes:         notes,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set payment method based on enableMidtrans flag (OUR FIX)
	if enableMidtrans {
		invoice.PaymentMethod = "midtrans"
	} else {
		invoice.PaymentMethod = "manual"
	}

	// Save invoice to database
	err = invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	// Save invoice items
	for i := range items {
		items[i].InvoiceID = invoice.ID
		err = invoiceRepo.AddInvoiceItem(ctx, &items[i])
		if err != nil {
			return nil, nil, fmt.Errorf("failed to add invoice item: %w", err)
		}
	}

	// If Midtrans integration is not enabled, return invoice only
	if !enableMidtrans {
		return invoice, nil, nil
	}

	// Generate Midtrans order ID
	orderID := fmt.Sprintf("ORDER-%d-%d", invoice.ID, time.Now().Unix())

	// Generate Midtrans snap token
	token, redirectURL, err := midtransClient.GenerateSnapToken(
		orderID,
		totalAmount,
		invoiceNumber,
		tenant,
		items,
	)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to generate Midtrans token: %w", err)
	}

	// Update invoice with Midtrans payment ID (OUR FIX)
	invoice.MidtransPaymentID = orderID
	invoice.UpdatedAt = time.Now()

	// Update the invoice in database with Midtrans payment ID
	err = invoiceRepo.Update(ctx, invoice)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to update invoice with Midtrans payment ID: %w", err)
	}

	// Save snap token to database
	midtransToken := &entity.MidtransToken{
		BookingID:   bookingID,
		InvoiceID:   invoice.ID,
		Token:       token,
		RedirectURL: redirectURL,
		ExpiryTime:  time.Now().Add(24 * time.Hour),
		IsUsed:      false,
		CreatedAt:   time.Now(),
	}

	// Save token to database
	err = midtransRepo.SaveMidtransToken(ctx, midtransToken)
	if err != nil {
		return invoice, nil, fmt.Errorf("failed to save Midtrans token: %w", err)
	}

	return invoice, midtransToken, nil
}
