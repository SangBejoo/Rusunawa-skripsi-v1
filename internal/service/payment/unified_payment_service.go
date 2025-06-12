package payment

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	booking_repo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	payment_repo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// UnifiedPaymentService handles all payment operations in a single, consistent interface
type UnifiedPaymentService struct {
	db              *sql.DB
	paymentRepo     payment_repo.PaymentRepository
	invoiceRepo     payment_repo.InvoiceRepository
	bookingRepo     booking_repo.BookingRepository
	midtransService MidtransService
	notificationSvc NotificationService
}

// NewUnifiedPaymentService creates a new unified payment service
func NewUnifiedPaymentService(
	db *sql.DB,
	paymentRepo payment_repo.PaymentRepository,
	invoiceRepo payment_repo.InvoiceRepository,
	bookingRepo booking_repo.BookingRepository,
	midtransService MidtransService,
	notificationSvc NotificationService,
) *UnifiedPaymentService {
	return &UnifiedPaymentService{
		db:              db,
		paymentRepo:     paymentRepo,
		invoiceRepo:     invoiceRepo,
		bookingRepo:     bookingRepo,
		midtransService: midtransService,
		notificationSvc: notificationSvc,
	}
}

// PaymentFlow represents the complete payment journey
type PaymentFlow struct {
	ID            int               `json:"id" db:"id"`
	BookingID     int               `json:"booking_id" db:"booking_id"`
	TenantID      int               `json:"tenant_id" db:"tenant_id"`
	TotalAmount   float64           `json:"total_amount" db:"total_amount"`
	PaymentMethod string            `json:"payment_method" db:"payment_method"`
	Status        string            `json:"status" db:"status"`
	Installments  []InstallmentPlan `json:"installments,omitempty"`
	PaymentURL    string            `json:"payment_url,omitempty" db:"payment_url"`
	CreatedAt     time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at" db:"updated_at"`
}

// InstallmentPlan represents a single installment in a payment plan
type InstallmentPlan struct {
	ID                int        `json:"id" db:"id"`
	PaymentFlowID     int        `json:"payment_flow_id" db:"payment_flow_id"`
	InstallmentNumber int        `json:"installment_number" db:"installment_number"`
	Amount            float64    `json:"amount" db:"amount"`
	DueDate           time.Time  `json:"due_date" db:"due_date"`
	Status            string     `json:"status" db:"status"`
	PaymentID         *int       `json:"payment_id,omitempty" db:"payment_id"`
	PaidAt            *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

// InstallmentConfig defines configuration for installment plans
type InstallmentConfig struct {
	NumberOfInstallments int     `json:"number_of_installments"`
	FirstPaymentAmount   float64 `json:"first_payment_amount"`
	IntervalDays         int     `json:"interval_days"`
}

// CustomerDetails represents customer information
type CustomerDetails struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	City       string `json:"city"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// VerificationRequest represents a payment verification request
type VerificationRequest struct {
	PaymentIDs []int  `json:"payment_ids"`
	VerifierID int    `json:"verifier_id"`
	Action     string `json:"action"` // "approve", "reject"
	Notes      string `json:"notes"`
	IsBulk     bool   `json:"is_bulk"`
}

// CreatePaymentFlowRequest represents a request to create a new payment flow
type CreatePaymentFlowRequest struct {
	BookingID         int                `json:"booking_id"`
	TenantID          int                `json:"tenant_id"`
	PaymentMethod     string             `json:"payment_method"` // "manual", "midtrans", "installment"
	InstallmentConfig *InstallmentConfig `json:"installment_config,omitempty"`
	CustomerDetails   *CustomerDetails   `json:"customer_details,omitempty"`
}

// GetPaymentMethods returns available payment methods for a booking
func (s *UnifiedPaymentService) GetPaymentMethods(ctx context.Context, bookingID, tenantID int) (*PaymentMethodsResponse, error) {
	// Validate booking
	booking, err := s.validateBooking(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	// Get tenant information
	tenant, err := s.getTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Basic payment methods
	methods := []PaymentMethod{
		{ID: "manual", Name: "Manual Payment", Description: "Upload payment proof", ProcessingTime: "1-3 business days", Available: true},
		{ID: "midtrans", Name: "Digital Payment", Description: "Pay with credit card, bank transfer", ProcessingTime: "Instant", Available: true},
	}

	// Add installment option if eligible
	if s.isEligibleForInstallments(tenant, booking.TotalAmount) {
		methods = append(methods, PaymentMethod{
			ID: "installment", Name: "Installment Plan", Description: "Pay in flexible installments", ProcessingTime: "Monthly", Available: true,
		})
	}

	// Get AI-based recommendations
	recommendations := s.getPaymentRecommendations(tenant, booking)

	// Get installment options
	var installmentOptions *InstallmentOptions
	if s.isEligibleForInstallments(tenant, booking.TotalAmount) {
		installmentOptions = s.getInstallmentOptions(booking.TotalAmount)
	}

	return &PaymentMethodsResponse{
		Methods:            methods,
		Recommendations:    recommendations,
		InstallmentOptions: installmentOptions,
	}, nil
}

// CreatePaymentFlow creates a new payment flow
func (s *UnifiedPaymentService) CreatePaymentFlow(ctx context.Context, req CreatePaymentFlowRequest) (*PaymentFlow, error) {
	// Validate booking
	booking, err := s.validateBooking(ctx, req.BookingID)
	if err != nil {
		return nil, err
	}

	// Check for existing active payment flow
	existingFlow, err := s.getExistingPaymentFlow(ctx, req.BookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing flows: %w", err)
	}
	if existingFlow != nil {
		return existingFlow, nil // Return existing flow
	}

	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Create payment flow
	paymentFlow := &PaymentFlow{
		BookingID:     req.BookingID,
		TenantID:      req.TenantID,
		TotalAmount:   booking.TotalAmount,
		PaymentMethod: req.PaymentMethod,
		Status:        "initializing",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Create flow record
	if err := s.createPaymentFlowRecord(ctx, tx, paymentFlow); err != nil {
		return nil, fmt.Errorf("failed to create payment flow: %w", err)
	}

	// Setup payment method specific configurations
	switch req.PaymentMethod {
	case "installment":
		if err := s.setupInstallmentPlan(ctx, tx, paymentFlow, req.InstallmentConfig); err != nil {
			return nil, fmt.Errorf("failed to setup installments: %w", err)
		}
	case "midtrans":
		if err := s.setupMidtransPayment(ctx, tx, paymentFlow, req.CustomerDetails); err != nil {
			return nil, fmt.Errorf("failed to setup Midtrans payment: %w", err)
		}
	case "manual":
		if err := s.setupManualPayment(ctx, tx, paymentFlow); err != nil {
			return nil, fmt.Errorf("failed to setup manual payment: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", req.PaymentMethod)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Send async notifications
	go s.sendPaymentNotifications(paymentFlow)

	return paymentFlow, nil
}

// PayInstallment processes payment for a specific installment
func (s *UnifiedPaymentService) PayInstallment(ctx context.Context, installmentID int, paymentData PaymentData) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Get installment
	installment, err := s.getInstallment(ctx, installmentID)
	if err != nil {
		return fmt.Errorf("installment not found: %w", err)
	}

	if installment.Status != "pending" {
		return fmt.Errorf("installment already paid or cancelled")
	}

	// Create payment record
	payment := &entity.Payment{
		BookingID:      installment.PaymentFlowID, // Reference the flow
		TenantID:       paymentData.TenantID,
		Amount:         installment.Amount,
		PaymentMethod:  entity.PaymentMethodManual, // Convert string to enum
		PaymentChannel: paymentData.Channel,
		Status:         entity.PaymentPending,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}

	// Update installment
	installment.PaymentID = &payment.ID
	installment.Status = "pending_verification"
	installment.UpdatedAt = time.Now()

	if err := s.updateInstallment(ctx, tx, installment); err != nil {
		return fmt.Errorf("failed to update installment: %w", err)
	}

	return tx.Commit()
}

// GetPaymentFlow retrieves a payment flow by ID
func (s *UnifiedPaymentService) GetPaymentFlow(ctx context.Context, flowID int) (*PaymentFlow, error) {
	query := `
		SELECT id, booking_id, tenant_id, total_amount, payment_method, 
			   status, payment_url, created_at, updated_at 
		FROM payment_flows 
		WHERE id = $1`

	var flow PaymentFlow
	err := s.db.QueryRowContext(ctx, query, flowID).Scan(
		&flow.ID, &flow.BookingID, &flow.TenantID, &flow.TotalAmount,
		&flow.PaymentMethod, &flow.Status, &flow.PaymentURL,
		&flow.CreatedAt, &flow.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment flow not found")
	}
	return &flow, err
}

// GetInstallments retrieves installments for a payment flow
func (s *UnifiedPaymentService) GetInstallments(ctx context.Context, flowID int) ([]InstallmentPlan, error) {
	return s.getInstallments(ctx, flowID)
}

// ProcessMidtransCallback processes Midtrans payment callbacks
func (s *UnifiedPaymentService) ProcessMidtransCallback(ctx context.Context, callback entity.MidtransCallback) error {
	// Start transaction for atomic operations
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Extract flow ID from order ID (format: FLOW-{id}-{timestamp})
	var flowID int
	_, err = fmt.Sscanf(callback.OrderID, "FLOW-%d-", &flowID)
	if err != nil {
		return fmt.Errorf("invalid order ID format: %w", err)
	}

	// Get payment flow
	flow, err := s.GetPaymentFlow(ctx, flowID)
	if err != nil {
		return fmt.Errorf("payment flow not found: %w", err)
	}

	// Update flow status based on callback
	switch callback.TransactionStatus {
	case "settlement", "capture":
		flow.Status = "completed"
		flow.UpdatedAt = time.Now()
	case "pending":
		flow.Status = "pending"
		flow.UpdatedAt = time.Now()
	case "deny", "cancel", "expire", "failure":
		flow.Status = "failed"
		flow.UpdatedAt = time.Now()
	}

	// Update flow in database
	if err := s.updatePaymentFlow(ctx, tx, flow); err != nil {
		return fmt.Errorf("failed to update payment flow: %w", err)
	}

	// Send notification
	go func() {
		if flow.Status == "completed" {
			s.notificationSvc.SendPaymentVerified(flow)
		} else if flow.Status == "failed" {
			s.notificationSvc.SendPaymentFailed(flow, fmt.Sprintf("Transaction status: %s", callback.TransactionStatus))
		}
	}()

	return tx.Commit()
}

// ProcessVerification handles payment verification requests
func (s *UnifiedPaymentService) ProcessVerification(ctx context.Context, req VerificationRequest) error {
	if req.IsBulk {
		return s.processBulkVerification(ctx, req)
	}
	return s.processSingleVerification(ctx, req)
}

// Helper methods

func (s *UnifiedPaymentService) updatePaymentFlow(ctx context.Context, tx *sql.Tx, flow *PaymentFlow) error {
	query := `
		UPDATE payment_flows 
		SET status = $1, payment_url = $2, updated_at = $3
		WHERE id = $4`

	_, err := tx.ExecContext(ctx, query, flow.Status, flow.PaymentURL, flow.UpdatedAt, flow.ID)
	return err
}

func (s *UnifiedPaymentService) validateBooking(ctx context.Context, bookingID int) (*entity.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("booking not found: %w", err)
	}

	if booking.Status == "cancelled" {
		return nil, fmt.Errorf("cannot create payment for cancelled booking")
	}

	return booking, nil
}

func (s *UnifiedPaymentService) setupInstallmentPlan(ctx context.Context, tx *sql.Tx, flow *PaymentFlow, config *InstallmentConfig) error {
	if config == nil {
		return fmt.Errorf("installment configuration required")
	}

	numInstallments := config.NumberOfInstallments
	if numInstallments < 2 || numInstallments > 4 {
		return fmt.Errorf("number of installments must be between 2 and 4")
	}

	// Calculate installment amounts
	remainingAmount := flow.TotalAmount

	for i := 1; i <= numInstallments; i++ {
		var amount float64
		if i == 1 && config.FirstPaymentAmount > 0 {
			amount = config.FirstPaymentAmount
		} else if i == numInstallments {
			amount = remainingAmount // Last installment gets the remainder
		} else {
			amount = remainingAmount / float64(numInstallments-i+1)
		}

		dueDate := time.Now().AddDate(0, i-1, 0) // Monthly installments
		if i == 1 {
			dueDate = time.Now().AddDate(0, 0, 7) // First installment due in 7 days
		}

		installment := InstallmentPlan{
			PaymentFlowID:     flow.ID,
			InstallmentNumber: i,
			Amount:            amount,
			DueDate:           dueDate,
			Status:            "pending",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}

		if err := s.createInstallment(ctx, tx, &installment); err != nil {
			return fmt.Errorf("failed to create installment %d: %w", i, err)
		}

		remainingAmount -= amount
	}

	return nil
}

func (s *UnifiedPaymentService) setupMidtransPayment(ctx context.Context, tx *sql.Tx, flow *PaymentFlow, customerDetails *CustomerDetails) error {
	// Create Midtrans transaction
	midtransResp, err := s.midtransService.CreateTransaction(ctx, flow, customerDetails)
	if err != nil {
		// Don't fail completely, log and continue
		log.Printf("Midtrans creation failed for flow %d: %v", flow.ID, err)
		flow.Status = "midtrans_failed"
		return nil
	}

	flow.PaymentURL = midtransResp.RedirectURL
	flow.Status = "pending_payment"

	return nil
}

func (s *UnifiedPaymentService) setupManualPayment(ctx context.Context, tx *sql.Tx, flow *PaymentFlow) error {
	flow.Status = "awaiting_payment_proof"
	return nil
}

func (s *UnifiedPaymentService) processBulkVerification(ctx context.Context, req VerificationRequest) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	var errors []string
	successCount := 0

	for _, paymentID := range req.PaymentIDs {
		if err := s.verifyPaymentWithTx(ctx, tx, paymentID, req.VerifierID, req.Action, req.Notes); err != nil {
			errors = append(errors, fmt.Sprintf("Payment %d: %v", paymentID, err))
			continue
		}
		successCount++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit bulk verification: %w", err)
	}

	log.Printf("Bulk verification completed: %d successful, %d failed", successCount, len(errors))

	if len(errors) > 0 {
		return fmt.Errorf("partial failure in bulk verification: %v", errors)
	}

	return nil
}

func (s *UnifiedPaymentService) processSingleVerification(ctx context.Context, req VerificationRequest) error {
	if len(req.PaymentIDs) != 1 {
		return fmt.Errorf("single verification requires exactly one payment ID")
	}

	return s.verifyPayment(ctx, req.PaymentIDs[0], req.VerifierID, req.Notes)
}

func (s *UnifiedPaymentService) verifyPayment(ctx context.Context, paymentID, verifierID int, notes string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	if err := s.verifyPaymentWithTx(ctx, tx, paymentID, verifierID, "approve", notes); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *UnifiedPaymentService) verifyPaymentWithTx(ctx context.Context, tx *sql.Tx, paymentID, verifierID int, action, notes string) error {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status != entity.PaymentPending {
		return fmt.Errorf("payment is not pending verification")
	}

	// Update payment status
	now := time.Now()
	if action == "approve" {
		payment.Status = entity.PaymentVerified
		payment.VerifiedAt = &now
		payment.PaymentDate = &now
	} else {
		payment.Status = entity.PaymentFailed
	}

	payment.VerifiedBy = verifierID
	payment.Notes = notes
	payment.UpdatedAt = now

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	// Update related invoice and booking if payment is approved
	if action == "approve" {
		if err := s.updateInvoiceAndBookingStatus(ctx, tx, payment); err != nil {
			return fmt.Errorf("failed to update invoice/booking: %w", err)
		}
	}

	return nil
}

// Database operations for payment flows
func (s *UnifiedPaymentService) createPaymentFlowRecord(ctx context.Context, tx *sql.Tx, flow *PaymentFlow) error {
	query := `
		INSERT INTO payment_flows (
			booking_id, tenant_id, total_amount, payment_method, status, 
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7) 
		RETURNING id`

	err := tx.QueryRowContext(ctx, query,
		flow.BookingID, flow.TenantID, flow.TotalAmount, flow.PaymentMethod,
		flow.Status, flow.CreatedAt, flow.UpdatedAt,
	).Scan(&flow.ID)

	return err
}

func (s *UnifiedPaymentService) getExistingPaymentFlow(ctx context.Context, bookingID int) (*PaymentFlow, error) {
	query := `
		SELECT id, booking_id, tenant_id, total_amount, payment_method, 
			   status, created_at, updated_at 
		FROM payment_flows 
		WHERE booking_id = $1 AND status NOT IN ('cancelled', 'failed')`

	var flow PaymentFlow
	err := s.db.QueryRowContext(ctx, query, bookingID).Scan(
		&flow.ID, &flow.BookingID, &flow.TenantID, &flow.TotalAmount,
		&flow.PaymentMethod, &flow.Status, &flow.CreatedAt, &flow.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &flow, err
}

func (s *UnifiedPaymentService) createInstallment(ctx context.Context, tx *sql.Tx, installment *InstallmentPlan) error {
	query := `
		INSERT INTO installment_payments (
			flow_id, installment_number, amount, due_date, status,
			created_at, updated_at
		) VALUES (
			(SELECT flow_id FROM payment_flows WHERE id = $1),
			$2, $3, $4, $5, $6, $7
		) RETURNING id`

	err := tx.QueryRowContext(ctx, query,
		installment.PaymentFlowID, installment.InstallmentNumber,
		installment.Amount, installment.DueDate, installment.Status,
		installment.CreatedAt, installment.UpdatedAt,
	).Scan(&installment.ID)

	return err
}

func (s *UnifiedPaymentService) getInstallments(ctx context.Context, flowID int) ([]InstallmentPlan, error) {
	query := `
		SELECT id, installment_number, amount, due_date, status,
			   payment_id, paid_at, created_at, updated_at
		FROM installment_payments ip
		WHERE flow_id = (SELECT flow_id FROM payment_flows WHERE id = $1)
		ORDER BY installment_number`

	rows, err := s.db.QueryContext(ctx, query, flowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var installments []InstallmentPlan
	for rows.Next() {
		var inst InstallmentPlan
		inst.PaymentFlowID = flowID

		err := rows.Scan(
			&inst.ID, &inst.InstallmentNumber, &inst.Amount, &inst.DueDate,
			&inst.Status, &inst.PaymentID, &inst.PaidAt, &inst.CreatedAt, &inst.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		installments = append(installments, inst)
	}

	return installments, rows.Err()
}

func (s *UnifiedPaymentService) getInstallment(ctx context.Context, installmentID int) (*InstallmentPlan, error) {
	query := `
		SELECT ip.id, pf.id as payment_flow_id, ip.installment_number, ip.amount, 
			   ip.due_date, ip.status, ip.payment_id, ip.paid_at, 
			   ip.created_at, ip.updated_at
		FROM installment_payments ip
		JOIN payment_flows pf ON ip.flow_id = pf.flow_id
		WHERE ip.id = $1`

	var inst InstallmentPlan
	err := s.db.QueryRowContext(ctx, query, installmentID).Scan(
		&inst.ID, &inst.PaymentFlowID, &inst.InstallmentNumber, &inst.Amount,
		&inst.DueDate, &inst.Status, &inst.PaymentID, &inst.PaidAt,
		&inst.CreatedAt, &inst.UpdatedAt,
	)

	return &inst, err
}

func (s *UnifiedPaymentService) updateInstallment(ctx context.Context, tx *sql.Tx, installment *InstallmentPlan) error {
	query := `
		UPDATE installment_payments 
		SET payment_id = $1, status = $2, paid_at = $3, updated_at = $4
		WHERE id = $5`

	_, err := tx.ExecContext(ctx, query,
		installment.PaymentID, installment.Status, installment.PaidAt,
		installment.UpdatedAt, installment.ID,
	)

	return err
}

func (s *UnifiedPaymentService) updateInvoiceAndBookingStatus(ctx context.Context, tx *sql.Tx, payment *entity.Payment) error {
	// Update invoice status if invoice exists
	if payment.InvoiceID > 0 {
		invoice, err := s.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err == nil {
			// Calculate total verified payments for this invoice
			totalPaid, err := s.getTotalPaidForInvoice(ctx, tx, payment.InvoiceID)
			if err == nil {
				if totalPaid >= invoice.TotalAmount {
					invoice.Status = entity.InvoicePaid
					now := time.Now()
					invoice.PaidDate = &now
				} else if totalPaid > 0 {
					invoice.Status = entity.InvoicePartiallyPaid
				}
				err = s.invoiceRepo.Update(ctx, invoice)
				if err != nil {
					log.Printf("Failed to update invoice %d: %v", invoice.ID, err)
				}
			}
		}
	}

	// Update booking status
	if payment.BookingID > 0 {
		booking, err := s.bookingRepo.GetByID(ctx, payment.BookingID)
		if err == nil {
			if payment.Status == entity.PaymentVerified {
				booking.PaymentStatus = "paid"
				if booking.Status == "pending" {
					booking.Status = "approved"
				}
			}
			booking.UpdatedAt = time.Now()
			err = s.bookingRepo.Update(ctx, booking)
			if err != nil {
				log.Printf("Failed to update booking %d: %v", booking.BookingID, err)
			}
		}
	}

	return nil
}

func (s *UnifiedPaymentService) getTotalPaidForInvoice(ctx context.Context, tx *sql.Tx, invoiceID int) (float64, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0) 
		FROM payments 
		WHERE invoice_id = $1 AND status = 'verified'`

	var total float64
	err := tx.QueryRowContext(ctx, query, invoiceID).Scan(&total)
	return total, err
}

func (s *UnifiedPaymentService) getTenant(ctx context.Context, tenantID int) (*entity.Tenant, error) {
	// This would typically use a tenant repository
	// For now, return a mock tenant
	return &entity.Tenant{
		ID: tenantID,
		// Add other tenant fields as needed
	}, nil
}

func (s *UnifiedPaymentService) isEligibleForInstallments(tenant *entity.Tenant, amount float64) bool {
	// Business logic for installment eligibility
	// Check tenant credit score, payment history, amount threshold, etc.
	minAmount := 1000000.0     // Minimum 1 million IDR for installments
	return amount >= minAmount // Simplified logic
}

func (s *UnifiedPaymentService) getPaymentRecommendations(tenant *entity.Tenant, booking *entity.Booking) []PaymentMethod {
	// AI-based recommendations based on tenant profile and booking details
	// This is simplified - in production, use ML models
	recommendations := []PaymentMethod{}

	if booking.TotalAmount < 500000 {
		recommendations = append(recommendations, PaymentMethod{
			ID:   "midtrans",
			Name: "Quick Digital Payment",
		})
	} else {
		recommendations = append(recommendations, PaymentMethod{
			ID:   "installment",
			Name: "Flexible Installment Plan",
		})
	}

	return recommendations
}

func (s *UnifiedPaymentService) getInstallmentOptions(amount float64) *InstallmentOptions {
	if amount < 1000000 {
		return nil // No installments for small amounts
	}

	maxInstallments := 2
	if amount >= 2000000 {
		maxInstallments = 3
	}
	if amount >= 5000000 {
		maxInstallments = 4
	}

	return &InstallmentOptions{
		MinAmount:       1000000,
		MaxInstallments: maxInstallments,
		AvailablePlans:  []int{2, 3, 4}[:maxInstallments-1],
	}
}

func (s *UnifiedPaymentService) sendPaymentNotifications(flow *PaymentFlow) {
	// Async notification sending
	if s.notificationSvc != nil {
		s.notificationSvc.SendPaymentCreated(flow)
	}
}

// Response types

type PaymentMethodsResponse struct {
	Methods            []PaymentMethod     `json:"methods"`
	Recommendations    []PaymentMethod     `json:"recommendations"`
	InstallmentOptions *InstallmentOptions `json:"installment_options,omitempty"`
}

type PaymentMethod struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	ProcessingTime string `json:"processing_time"`
	Available      bool   `json:"available"`
}

type InstallmentOptions struct {
	MinAmount       float64 `json:"min_amount"`
	MaxInstallments int     `json:"max_installments"`
	AvailablePlans  []int   `json:"available_plans"`
}

type PaymentData struct {
	TenantID int     `json:"tenant_id"`
	Method   string  `json:"method"`
	Channel  string  `json:"channel"`
	Amount   float64 `json:"amount"`
	Notes    string  `json:"notes,omitempty"`
}
