package payment

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

// AdminPaymentUseCase defines business logic for admin payment operations
type AdminPaymentUseCase interface {
	// Manual Payment Verification
	GetPendingManualPayments(ctx context.Context, filter AdminPaymentFilter, page, limit int) ([]entity.PendingManualPayment, int, error)
	VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifierID int, verifierRole string, notes string) (*entity.Payment, *entity.Invoice, error)
	BulkVerifyPayments(ctx context.Context, paymentIDs []int, approved bool, verifierID int, notes string) (*entity.BulkVerifyResult, error)

	// Payment Analytics and Reports
	GetPaymentStatistics(ctx context.Context, dateRange entity.DateRange) (*entity.PaymentStatistics, error)
	GetManualPaymentStats(ctx context.Context, dateRange entity.DateRange) (*entity.ManualPaymentStats, error)
	GetPaymentTrends(ctx context.Context, period string, dateRange entity.DateRange) (*entity.PaymentTrends, error)

	// Payment Management
	GetPaymentDetails(ctx context.Context, paymentID int) (*entity.AdminPaymentDetails, error)
	GetPaymentProofDetails(ctx context.Context, paymentID int) (*entity.PaymentProofDetails, error)
	UpdatePaymentStatus(ctx context.Context, paymentID int, status entity.PaymentStatus, notes string) error

	// Invoice Management
	GetInvoiceDetails(ctx context.Context, invoiceID int) (*entity.AdminInvoiceDetails, error)
	UpdateInvoiceStatus(ctx context.Context, invoiceID int, status entity.InvoiceStatus) error

	// Audit and Logs

	GetAdminActions(ctx context.Context, adminID int, dateRange entity.DateRange, page, limit int) ([]entity.AdminActionLog, int, error)

	// Reporting
	GeneratePaymentReport(ctx context.Context, reportType string, params entity.ReportParams) (*entity.PaymentReport, error)
	ExportPaymentData(ctx context.Context, filter AdminPaymentFilter, format string) ([]byte, error)
}

// AdminPaymentFilter defines filtering options for admin payment queries
type AdminPaymentFilter struct {
	Status        []entity.PaymentStatus
	PaymentMethod []entity.PaymentMethodType
	DateFrom      *time.Time
	DateTo        *time.Time
	TenantID      *int
	BookingID     *int
	InvoiceID     *int
	MinAmount     *float64
	MaxAmount     *float64
	HasProof      *bool
	SortBy        string
	SortOrder     string
}

// adminPaymentUseCase implements AdminPaymentUseCase
type adminPaymentUseCase struct {
	paymentRepo PaymentRepository
	invoiceRepo InvoiceRepository
	tenantRepo  TenantRepository
	bookingRepo BookingRepository
	auditLogger AuditLogger
}

// AuditLogger interface for logging admin actions
type AuditLogger interface {
	LogAction(ctx context.Context, adminID int, action string, resourceType string, resourceID int, details map[string]interface{}) error
	GetActions(ctx context.Context, adminID int, dateRange entity.DateRange, page, limit int) ([]entity.AdminActionLog, int, error)
}

// NewAdminPaymentUseCase creates a new admin payment use case
func NewAdminPaymentUseCase(
	paymentRepo PaymentRepository,
	invoiceRepo InvoiceRepository,
	tenantRepo TenantRepository,
	bookingRepo BookingRepository,
	auditLogger AuditLogger,
) AdminPaymentUseCase {
	return &adminPaymentUseCase{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
		tenantRepo:  tenantRepo,
		bookingRepo: bookingRepo,
		auditLogger: auditLogger,
	}
}

// GetPendingManualPayments retrieves manual payments awaiting verification
func (uc *adminPaymentUseCase) GetPendingManualPayments(ctx context.Context, filter AdminPaymentFilter, page, limit int) ([]entity.PendingManualPayment, int, error) {
	// Build repository filter
	repoFilter := map[string]interface{}{
		"status":         entity.PaymentPending,
		"payment_method": entity.PaymentMethodManual,
		"has_proof":      true,
	}

	// Apply additional filters
	if filter.DateFrom != nil {
		repoFilter["start_date"] = filter.DateFrom
	}
	if filter.DateTo != nil {
		repoFilter["end_date"] = filter.DateTo
	}
	if filter.TenantID != nil {
		repoFilter["tenant_id"] = *filter.TenantID
	}
	if filter.BookingID != nil {
		repoFilter["booking_id"] = *filter.BookingID
	}
	if filter.MinAmount != nil {
		repoFilter["min_amount"] = *filter.MinAmount
	}
	if filter.MaxAmount != nil {
		repoFilter["max_amount"] = *filter.MaxAmount
	}

	// Set sorting
	if filter.SortBy != "" {
		repoFilter["sort_by"] = filter.SortBy
	} else {
		repoFilter["sort_by"] = "uploaded_at"
	}
	if filter.SortOrder != "" {
		repoFilter["sort_order"] = filter.SortOrder
	} else {
		repoFilter["sort_order"] = "ASC"
	}

	// Get payments with proof details
	paymentsWithProof, totalCount, err := uc.paymentRepo.GetTenantPaymentsWithProof(ctx, 0, repoFilter, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get pending manual payments: %w", err)
	}

	// Convert to pending manual payment format
	var pendingPayments []entity.PendingManualPayment
	for _, pwp := range paymentsWithProof {
		// Get tenant details
		tenant, err := uc.tenantRepo.GetByID(ctx, pwp.Payment.TenantID)
		if err != nil {
			// Log error but continue
			continue
		}

		// Get booking details if available
		var booking *entity.Booking
		if pwp.Payment.BookingID > 0 {
			booking, err = uc.bookingRepo.GetByID(ctx, pwp.Payment.BookingID)
			if err != nil {
				// Log error but continue
			}
		}

		// Get invoice details if available
		var invoice *entity.Invoice
		if pwp.Payment.InvoiceID > 0 {
			invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, pwp.Payment.InvoiceID)
			if err != nil {
				// Log error but continue
			}
		}

		pendingPayment := entity.PendingManualPayment{
			Payment:       pwp.Payment,
			ProofMetadata: pwp.ProofMetadata,
			Tenant:        tenant,
			Booking:       booking,
			Invoice:       invoice,
			DaysWaiting:   calculateDaysWaiting(pwp.Payment.CreatedAt),
			Priority:      CalculatePaymentPriority(pwp.Payment, invoice), // Use exported function from payment_usecase
		}

		pendingPayments = append(pendingPayments, pendingPayment)
	}

	return pendingPayments, totalCount, nil
}

// VerifyManualPayment verifies a manual payment with enhanced admin features
func (uc *adminPaymentUseCase) VerifyManualPayment(ctx context.Context, paymentID int, approved bool, verifierID int, verifierRole string, notes string) (*entity.Payment, *entity.Invoice, error) {
	// Get payment details for audit log
	payment, err := uc.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Validate payment state
	if payment.Status != entity.PaymentPending {
		return nil, nil, fmt.Errorf("payment %d is not in pending status, current status: %s", paymentID, payment.Status)
	}

	if payment.PaymentMethod != entity.PaymentMethodManual {
		return nil, nil, fmt.Errorf("payment %d is not a manual payment, method: %s", paymentID, payment.PaymentMethod)
	}

	// Verify payment has proof
	proof, err := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, paymentID)
	if err != nil || proof == nil {
		return nil, nil, fmt.Errorf("payment proof not found for payment %d", paymentID)
	}

	// Update payment status
	now := time.Now()
	oldStatus := payment.Status

	if approved {
		payment.Status = entity.PaymentVerified
		payment.PaymentDate = &now
		payment.VerifiedAt = &now
		payment.VerifiedBy = verifierID
		payment.VerifiedByUserID = &verifierID
		payment.VerifiedByRole = verifierRole
		payment.VerificationNotes = notes
		payment.Notes = fmt.Sprintf("Payment verified by admin. %s", notes)
	} else {
		payment.Status = entity.PaymentFailed
		payment.VerifiedAt = &now
		payment.VerifiedBy = verifierID
		payment.VerifiedByUserID = &verifierID
		payment.VerifiedByRole = verifierRole
		payment.VerificationNotes = notes
		payment.Notes = fmt.Sprintf("Payment rejected by admin. Reason: %s", notes)
	}

	payment.VerifiedBy = verifierID
	payment.UpdatedAt = now

	// Update payment in database
	err = uc.paymentRepo.Update(ctx, payment)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update payment: %w", err)
	}

	// Update related invoice if payment is approved
	var invoice *entity.Invoice
	if approved && payment.InvoiceID > 0 {
		// Get invoice
		invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to get invoice: %w", err)
		}

		// Calculate total verified payments for this invoice
		totalVerified, err := uc.paymentRepo.GetTotalVerifiedPayments(ctx, payment.InvoiceID)
		if err != nil {
			return payment, nil, fmt.Errorf("failed to calculate verified payments: %w", err)
		}

		// Update invoice status based on payment coverage
		oldInvoiceStatus := invoice.Status
		if totalVerified >= invoice.TotalAmount {
			invoice.Status = entity.InvoicePaid
			invoice.PaidDate = &now
		} else if totalVerified > 0 {
			invoice.Status = entity.InvoicePartiallyPaid
		}

		// Only update if status changed
		if invoice.Status != oldInvoiceStatus {
			invoice.UpdatedAt = now
			err = uc.invoiceRepo.Update(ctx, invoice)
			if err != nil {
				return payment, nil, fmt.Errorf("failed to update invoice: %w", err)
			}
		} // Update booking status if needed
		if payment.BookingID > 0 {
			booking, err := uc.bookingRepo.GetByID(ctx, payment.BookingID)
			if err == nil {
				oldPaymentStatus := booking.PaymentStatus // Update booking payment status
				if totalVerified >= invoice.TotalAmount {
					booking.PaymentStatus = "paid"
					if booking.Status == "pending" {
						booking.Status = "approved"
					}

					// ROOM ASSIGNMENT LOGIC: If booking is now fully paid and approved, assign room
					if oldPaymentStatus != "paid" && booking.Status == "approved" {
						err := uc.assignTenantToRoom(ctx, payment.TenantID, payment.BookingID)
						if err != nil {
						} else {
						}
					}
				} else if totalVerified > 0 {
					booking.PaymentStatus = "partially_paid"
				}

				booking.UpdatedAt = now
				err = uc.bookingRepo.Update(ctx, booking)
				if err != nil {
					// Log error but don't fail the transaction
				}
			}
		}
	}

	// Log admin action for audit trail
	auditDetails := map[string]interface{}{
		"payment_id": paymentID,
		"old_status": oldStatus,
		"new_status": payment.Status,
		"approved":   approved,
		"notes":      notes,
		"amount":     payment.Amount,
		"tenant_id":  payment.TenantID,
		"booking_id": payment.BookingID,
		"invoice_id": payment.InvoiceID,
	}

	err = uc.auditLogger.LogAction(ctx, verifierID, "verify_manual_payment", "payment", paymentID, auditDetails)
	if err != nil {
		// Log error but don't fail the verification
	}


	return payment, invoice, nil
}

// BulkVerifyPayments verifies multiple payments at once
func (uc *adminPaymentUseCase) BulkVerifyPayments(ctx context.Context, paymentIDs []int, approved bool, verifierID int, notes string) (*entity.BulkVerifyResult, error) {
	if len(paymentIDs) == 0 {
		return nil, fmt.Errorf("no payment IDs provided")
	}

	if len(paymentIDs) > 50 {
		return nil, fmt.Errorf("too many payments for bulk operation (max 50)")
	}

	result := &entity.BulkVerifyResult{
		TotalProcessed: len(paymentIDs),
		SuccessCount:   0,
		FailureCount:   0,
		Results:        make([]entity.BulkVerifyPaymentResult, 0, len(paymentIDs)),
	}

	// Process each payment
	for _, paymentID := range paymentIDs {
		payment, invoice, err := uc.VerifyManualPayment(ctx, paymentID, approved, verifierID, "admin", notes)

		paymentResult := entity.BulkVerifyPaymentResult{
			PaymentID: paymentID,
		}

		if err != nil {
			paymentResult.Success = false
			paymentResult.ErrorMessage = err.Error()
			result.FailureCount++
		} else {
			paymentResult.Success = true
			paymentResult.Payment = payment
			paymentResult.Invoice = invoice
			result.SuccessCount++
		}

		result.Results = append(result.Results, paymentResult)
	}

	// Log bulk action
	auditDetails := map[string]interface{}{
		"payment_ids":     paymentIDs,
		"approved":        approved,
		"notes":           notes,
		"total_processed": result.TotalProcessed,
		"success_count":   result.SuccessCount,
		"failure_count":   result.FailureCount,
	}

	err := uc.auditLogger.LogAction(ctx, verifierID, "bulk_verify_payments", "payment", 0, auditDetails)
	if err != nil {
	}

	return result, nil
}

// GetPaymentStatistics retrieves comprehensive payment statistics
func (uc *adminPaymentUseCase) GetPaymentStatistics(ctx context.Context, dateRange entity.DateRange) (*entity.PaymentStatistics, error) {
	// Get all payments in date range
	filter := map[string]interface{}{
		"start_date": dateRange.From,
		"end_date":   dateRange.To,
	}

	payments, _, err := uc.paymentRepo.GetAll(ctx, filter, 1, 10000) // Get all payments
	if err != nil {
		return nil, fmt.Errorf("failed to get payments for statistics: %w", err)
	}

	// Calculate statistics
	stats := &entity.PaymentStatistics{
		DateRange:             dateRange,
		TotalPayments:         len(payments),
		ManualPaymentsCount:   0,
		MidtransPaymentsCount: 0,
		TotalAmount:           0,
		VerifiedAmount:        0,
		PendingAmount:         0,
		FailedAmount:          0,
		StatusBreakdown:       make(map[entity.PaymentStatus]int),
		MethodBreakdown:       make(map[string]int),
		ChannelBreakdown:      make(map[string]int),
		DailyStats:            make([]entity.DailyPaymentStats, 0),
	}

	// Process each payment
	for _, payment := range payments {
		stats.TotalAmount += payment.Amount

		// Status breakdown
		stats.StatusBreakdown[payment.Status]++
		switch payment.Status {
		case entity.PaymentVerified:
			stats.VerifiedAmount += payment.Amount
		case entity.PaymentPending:
			stats.PendingAmount += payment.Amount
		case entity.PaymentFailed:
			stats.FailedAmount += payment.Amount
		}
		// Method breakdown
		stats.MethodBreakdown[string(payment.PaymentMethod)]++
		switch payment.PaymentMethod {
		case entity.PaymentMethodManual:
			stats.ManualPaymentsCount++
		case entity.PaymentMethodMidtrans:
			stats.MidtransPaymentsCount++
		}

		// Channel breakdown
		if payment.PaymentChannel != "" {
			stats.ChannelBreakdown[payment.PaymentChannel]++
		}
	}

	// Calculate averages
	if stats.TotalPayments > 0 {
		stats.AverageAmount = stats.TotalAmount / float64(stats.TotalPayments)
	}

	// Calculate success rate
	verifiedCount := stats.StatusBreakdown[entity.PaymentVerified]
	if stats.TotalPayments > 0 {
		stats.SuccessRate = float64(verifiedCount) / float64(stats.TotalPayments) * 100
	}

	return stats, nil
}

// GetManualPaymentStats retrieves statistics specific to manual payments
func (uc *adminPaymentUseCase) GetManualPaymentStats(ctx context.Context, dateRange entity.DateRange) (*entity.ManualPaymentStats, error) {
	filter := map[string]interface{}{
		"payment_method": entity.PaymentMethodManual,
	}

	if !dateRange.From.IsZero() {
		filter["start_date"] = dateRange.From
	}
	if !dateRange.To.IsZero() {
		filter["end_date"] = dateRange.To
	}

	// Get pending manual payments
	pendingFilter := map[string]interface{}{
		"status":    entity.PaymentPending,
		"has_proof": true,
	}
	for k, v := range filter {
		pendingFilter[k] = v
	}

	_, pendingCount, err := uc.paymentRepo.GetAll(ctx, pendingFilter, 1, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending manual payments count: %w", err)
	}

	// Get verified manual payments
	verifiedFilter := map[string]interface{}{
		"status": entity.PaymentVerified,
	}
	for k, v := range filter {
		verifiedFilter[k] = v
	}

	_, verifiedCount, err := uc.paymentRepo.GetAll(ctx, verifiedFilter, 1, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified manual payments count: %w", err)
	}

	// Get rejected manual payments
	rejectedFilter := map[string]interface{}{
		"status": entity.PaymentFailed,
	}
	for k, v := range filter {
		rejectedFilter[k] = v
	}

	_, rejectedCount, err := uc.paymentRepo.GetAll(ctx, rejectedFilter, 1, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to get rejected manual payments count: %w", err)
	}

	// Calculate average processing time
	avgProcessingTime, err := uc.calculateAverageProcessingTime(ctx, filter)
	if err != nil {
		// Log error but don't fail
		avgProcessingTime = 0
	}

	stats := &entity.ManualPaymentStats{
		DateRange:             dateRange,
		PendingCount:          pendingCount,
		VerifiedCount:         verifiedCount,
		RejectedCount:         rejectedCount,
		TotalCount:            pendingCount + verifiedCount + rejectedCount,
		AverageProcessingTime: avgProcessingTime,
	}

	// Calculate verification rate
	if stats.TotalCount > 0 {
		stats.VerificationRate = float64(verifiedCount) / float64(stats.TotalCount) * 100
	}

	return stats, nil
}

// GetPaymentDetails retrieves detailed information about a payment for admin view
func (uc *adminPaymentUseCase) GetPaymentDetails(ctx context.Context, paymentID int) (*entity.AdminPaymentDetails, error) {
	// Get payment
	payment, err := uc.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Get tenant details
	tenant, err := uc.tenantRepo.GetByID(ctx, payment.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Get booking details if available
	var booking *entity.Booking
	if payment.BookingID > 0 {
		booking, err = uc.bookingRepo.GetByID(ctx, payment.BookingID)
		if err != nil {
			// Log error but continue
		}
	}

	// Get invoice details if available
	var invoice *entity.Invoice
	if payment.InvoiceID > 0 {
		invoice, err = uc.invoiceRepo.GetInvoiceByID(ctx, payment.InvoiceID)
		if err != nil {
			// Log error but continue
		}
	}

	// Get payment proof if available and log any errors (removed unused variable)
	if payment.PaymentMethod == entity.PaymentMethodManual {
		_, err = uc.paymentRepo.GetPaymentProofByPaymentID(ctx, paymentID)
		if err != nil {
			// Log error but continue
		}
	}

	details := &entity.AdminPaymentDetails{
		Payment:       *payment, // Dereference pointer to value
		Tenant:        tenant,
		Booking:       booking,
		Invoice:       invoice,
		ProofMetadata: nil, // Will be set if proof exists
	}

	return details, nil
}

// GetPaymentProofDetails retrieves detailed payment proof information
func (uc *adminPaymentUseCase) GetPaymentProofDetails(ctx context.Context, paymentID int) (*entity.PaymentProofDetails, error) {
	// Get payment proof
	proof, err := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment proof: %w", err)
	}

	if proof == nil {
		return nil, fmt.Errorf("payment proof not found for payment %d", paymentID)
	}

	// Get proof metadata
	metadata, err := uc.paymentRepo.GetPaymentProofMetadata(ctx, paymentID)
	if err != nil {
		// Log error but continue
	}

	details := &entity.PaymentProofDetails{
		Proof:    proof,
		Metadata: metadata,
		FileSize: 0, // Will be set if file content is loaded
	}

	return details, nil
}

// GetPaymentTrends buckets payments in the date range by day (daily),
// week (weekly) or month (monthly), reporting per-bucket count, amount
// and success rate (verified/total*100).
func (uc *adminPaymentUseCase) GetPaymentTrends(ctx context.Context, period string, dateRange entity.DateRange) (*entity.PaymentTrends, error) {
	if err := validateTrendPeriod(period); err != nil {
		return nil, err
	}
	payments, err := uc.fetchPaymentsInRange(ctx, dateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments for trends: %w", err)
	}
	trends := bucketPaymentsByPeriod(payments, period)
	return &entity.PaymentTrends{
		Period:  period,
		Data:    trends.Data,
		Summary: trends.Summary,
	}, nil
}

// UpdatePaymentStatus sets a payment's status after validating it, then
// best-effort logs the action.
func (uc *adminPaymentUseCase) UpdatePaymentStatus(ctx context.Context, paymentID int, status entity.PaymentStatus, notes string) error {
	if !isValidPaymentStatus(status) {
		return fmt.Errorf("invalid payment status: %q", status)
	}
	payment, err := uc.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}
	oldStatus := payment.Status
	payment.Status = status
	payment.UpdatedAt = time.Now()
	if err := uc.paymentRepo.Update(ctx, payment); err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}
	uc.logActionBestEffort(ctx, 0, "update_payment_status", "payment", paymentID, map[string]interface{}{
		"old_status": oldStatus,
		"new_status": status,
		"notes":      notes,
		"amount":     payment.Amount,
	})
	return nil
}

// GetInvoiceDetails loads an invoice with its tenant, booking, payments
// and paid/pending amounts.
func (uc *adminPaymentUseCase) GetInvoiceDetails(ctx context.Context, invoiceID int) (*entity.AdminInvoiceDetails, error) {
	invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}
	tenant, err := uc.tenantRepo.GetByID(ctx, invoice.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	var booking *entity.Booking
	if invoice.BookingID > 0 {
		if b, err := uc.bookingRepo.GetByID(ctx, invoice.BookingID); err == nil {
			booking = b
		}
	}
	var payments []entity.Payment
	totalPaid, err := uc.paymentRepo.GetTotalVerifiedPayments(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate total paid: %w", err)
	}
	if invoice.BookingID > 0 {
		if p, err := uc.paymentRepo.GetByBookingID(ctx, invoice.BookingID); err == nil {
			payments = p
		}
	}
	if payments == nil {
		payments = []entity.Payment{}
	}
	pending := invoice.TotalAmount - totalPaid
	if pending < 0 {
		pending = 0
	}
	var proofs []entity.PaymentProof
	for _, p := range payments {
		if proof, err := uc.paymentRepo.GetPaymentProofByPaymentID(ctx, p.ID); err == nil && proof != nil {
			proofs = append(proofs, *proof)
		}
	}
	return &entity.AdminInvoiceDetails{
		Invoice:       invoice,
		Tenant:        tenant,
		Booking:       booking,
		Payments:      payments,
		PaymentProofs: proofs,
		TotalPaid:     totalPaid,
		PendingAmount: pending,
	}, nil
}

// UpdateInvoiceStatus sets an invoice's status after validating it.
func (uc *adminPaymentUseCase) UpdateInvoiceStatus(ctx context.Context, invoiceID int, status entity.InvoiceStatus) error {
	if !isValidInvoiceStatus(status) {
		return fmt.Errorf("invalid invoice status: %q", status)
	}
	invoice, err := uc.invoiceRepo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return fmt.Errorf("failed to get invoice: %w", err)
	}
	invoice.Status = status
	invoice.UpdatedAt = time.Now()
	if err := uc.invoiceRepo.Update(ctx, invoice); err != nil {
		return fmt.Errorf("failed to update invoice: %w", err)
	}
	uc.logActionBestEffort(ctx, 0, "update_invoice_status", "invoice", invoiceID, map[string]interface{}{
		"new_status": status,
	})
	return nil
}

func (uc *adminPaymentUseCase) GetAdminActions(ctx context.Context, adminID int, dateRange entity.DateRange, page, limit int) ([]entity.AdminActionLog, int, error) {
	return uc.auditLogger.GetActions(ctx, adminID, dateRange, page, limit)
}

// GeneratePaymentReport builds a payment report. Data reuses
// GetPaymentStatistics for the params date range.
func (uc *adminPaymentUseCase) GeneratePaymentReport(ctx context.Context, reportType string, params entity.ReportParams) (*entity.PaymentReport, error) {
	dr := entity.DateRange{}
	if params.StartDate != nil {
		dr.From, dr.StartDate = *params.StartDate, *params.StartDate
	}
	if params.EndDate != nil {
		dr.To, dr.EndDate = *params.EndDate, *params.EndDate
	}
	stats, err := uc.GetPaymentStatistics(ctx, dr)
	if err != nil {
		return nil, fmt.Errorf("failed to build report data: %w", err)
	}
	return &entity.PaymentReport{
		ReportID:    newReportID(reportType),
		ReportType:  reportType,
		Parameters:  params,
		Data:        stats,
		GeneratedAt: time.Now(),
	}, nil
}

// ExportPaymentData exports payments matching the filter as CSV or JSON.
// Other formats are rejected.
func (uc *adminPaymentUseCase) ExportPaymentData(ctx context.Context, filter AdminPaymentFilter, format string) ([]byte, error) {
	switch format {
	case "csv", "json":
	default:
		return nil, fmt.Errorf("unsupported export format: %q", format)
	}
	repoFilter := map[string]interface{}{}
	if len(filter.Status) == 1 {
		repoFilter["status"] = filter.Status[0]
	}
	if filter.DateFrom != nil {
		repoFilter["start_date"] = *filter.DateFrom
	}
	if filter.DateTo != nil {
		repoFilter["end_date"] = *filter.DateTo
	}
	payments, _, err := uc.paymentRepo.GetAll(ctx, repoFilter, 1, 10000)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments for export: %w", err)
	}
	if format == "json" {
		return renderPaymentsJSON(payments)
	}
	return renderPaymentsCSV(payments)
}

// fetchPaymentsInRange loads payments created within the range. Only
// non-zero bounds are sent, matching the repo's start_date/end_date keys.
func (uc *adminPaymentUseCase) fetchPaymentsInRange(ctx context.Context, dateRange entity.DateRange) ([]entity.Payment, error) {
	filter := map[string]interface{}{}
	if !dateRange.From.IsZero() {
		filter["start_date"] = dateRange.From
	}
	if !dateRange.To.IsZero() {
		filter["end_date"] = dateRange.To
	}
	payments, _, err := uc.paymentRepo.GetAll(ctx, filter, 1, 10000)
	if err != nil {
		return nil, err
	}
	return payments, nil
}

// logActionBestEffort records an admin action without failing the caller.
func (uc *adminPaymentUseCase) logActionBestEffort(ctx context.Context, adminID int, action, resourceType string, resourceID int, details map[string]interface{}) {
	if uc.auditLogger == nil {
		return
	}
	_ = uc.auditLogger.LogAction(ctx, adminID, action, resourceType, resourceID, details)
}

func validateTrendPeriod(period string) error {
	switch period {
	case "daily", "weekly", "monthly":
		return nil
	default:
		return fmt.Errorf("invalid period: %q, must be daily, weekly or monthly", period)
	}
}

func isValidPaymentStatus(status entity.PaymentStatus) bool {
	switch status {
	case entity.PaymentPending, entity.PaymentVerified, entity.PaymentFailed:
		return true
	default:
		return false
	}
}

func isValidInvoiceStatus(status entity.InvoiceStatus) bool {
	switch status {
	case entity.InvoiceUnpaid, entity.InvoicePartiallyPaid, entity.InvoicePaid:
		return true
	default:
		return false
	}
}

// trendBucket accumulates one period bucket in progress.
type trendBucket struct {
	date     time.Time
	count    int
	verified int
	amount   float64
}

// bucketPaymentsByPeriod groups payments into chronological buckets.
// Summary growth compares the last bucket to the previous one (0 with
// fewer than two buckets or a zero baseline).
func bucketPaymentsByPeriod(payments []entity.Payment, period string) *entity.PaymentTrends {
	byKey := map[string]*trendBucket{}
	var keys []string
	var totalAmount float64
	for _, p := range payments {
		bucketStart := truncateToPeriod(p.CreatedAt, period)
		key := bucketStart.Format(time.RFC3339)
		b, ok := byKey[key]
		if !ok {
			b = &trendBucket{date: bucketStart}
			byKey[key] = b
			keys = append(keys, key)
		}
		b.count++
		b.amount += p.Amount
		if p.Status == entity.PaymentVerified {
			b.verified++
		}
		totalAmount += p.Amount
	}
	sort.Strings(keys)
	data := make([]entity.PaymentTrendDataPoint, 0, len(keys))
	for _, key := range keys {
		b := byKey[key]
		var rate float64
		if b.count > 0 {
			rate = float64(b.verified) / float64(b.count) * 100
		}
		data = append(data, entity.PaymentTrendDataPoint{
			Date:          b.date,
			TotalPayments: b.count,
			TotalAmount:   b.amount,
			SuccessRate:   rate,
		})
	}
	summary := entity.PaymentTrendSummary{}
	if len(payments) > 0 {
		summary.AverageAmount = totalAmount / float64(len(payments))
	}
	if len(data) >= 2 {
		prev, last := data[len(data)-2], data[len(data)-1]
		if prev.TotalPayments > 0 {
			summary.TotalGrowth = float64(last.TotalPayments-prev.TotalPayments) / float64(prev.TotalPayments) * 100
		}
		if prev.TotalAmount > 0 {
			summary.AmountGrowth = (last.TotalAmount - prev.TotalAmount) / prev.TotalAmount * 100
		}
	}
	return &entity.PaymentTrends{Period: period, Data: data, Summary: summary}
}

// truncateToPeriod returns the start of the period containing t:
// midnight for daily, Monday midnight for weekly, first of month for monthly.
func truncateToPeriod(t time.Time, period string) time.Time {
	switch period {
	case "weekly":
		day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		weekday := int(day.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		return day.AddDate(0, 0, -(weekday - 1))
	case "monthly":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	default: // daily
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	}
}

// newReportID builds a report identifier from the type and a UUID.
func newReportID(reportType string) string {
	prefix := strings.TrimSpace(reportType)
	if prefix == "" {
		prefix = "payment"
	}
	prefix = strings.ReplaceAll(prefix, " ", "_")
	return fmt.Sprintf("%s-%s", prefix, uuid.New().String())
}

var csvHeader = []string{"payment_id", "booking_id", "tenant_id", "invoice_id", "amount", "status", "payment_method", "payment_channel", "transaction_id", "payment_date", "created_at", "updated_at"}

// renderPaymentsCSV renders payments as CSV with a header row.
func renderPaymentsCSV(payments []entity.Payment) ([]byte, error) {
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	if err := w.Write(csvHeader); err != nil {
		return nil, err
	}
	for _, p := range payments {
		paymentDate := ""
		if p.PaymentDate != nil {
			paymentDate = p.PaymentDate.Format(time.RFC3339)
		}
		record := []string{
			strconv.Itoa(p.ID),
			strconv.Itoa(p.BookingID),
			strconv.Itoa(p.TenantID),
			strconv.Itoa(p.InvoiceID),
			strconv.FormatFloat(p.Amount, 'f', 2, 64),
			string(p.Status),
			string(p.PaymentMethod),
			p.PaymentChannel,
			p.TransactionID,
			paymentDate,
			p.CreatedAt.Format(time.RFC3339),
			p.UpdatedAt.Format(time.RFC3339),
		}
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

// renderPaymentsJSON renders payments as indented JSON.
func renderPaymentsJSON(payments []entity.Payment) ([]byte, error) {
	if payments == nil {
		payments = []entity.Payment{}
	}
	return json.MarshalIndent(payments, "", "  ")
}

// Helper functions

// calculateDaysWaiting calculates how many days a payment has been waiting for verification
func calculateDaysWaiting(createdAt time.Time) int {
	return int(time.Since(createdAt).Hours() / 24)
}

// calculateAverageProcessingTime calculates average time to process manual payments
func (uc *adminPaymentUseCase) calculateAverageProcessingTime(_ context.Context, _ map[string]interface{}) (float64, error) {
	// This would query payments with verified_at and created_at to calculate average
	// For now, return 0 as placeholder
	return 0, nil
}

// assignTenantToRoom assigns a tenant to a room based on their approved and paid booking
func (uc *adminPaymentUseCase) assignTenantToRoom(ctx context.Context, tenantID int, bookingID int) error {
	// Get the booking details to find the room
	booking, err := uc.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking details: %w", err)
	}

	// Verify booking is approved and paid
	if booking.Status != "approved" {
		return fmt.Errorf("booking %d is not approved (status: %s)", bookingID, booking.Status)
	}

	if booking.PaymentStatus != "paid" {
		return fmt.Errorf("booking %d is not fully paid (payment status: %s)", bookingID, booking.PaymentStatus)
	}

	// Log the room assignment action

	// Note: The actual room assignment is already handled by the booking being approved and paid.
	// The room occupancy will be calculated dynamically by the getRoomOccupants query
	// which looks for approved bookings with paid status.

	// The currentRoomAssignment for tenants is also calculated dynamically
	// by the GetCurrentRoomAssignment method in the tenant repository.

	return nil
}
