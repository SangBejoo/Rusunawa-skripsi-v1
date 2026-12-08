package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// PaymentRepository for booking payment status lookups
type PaymentRepository interface {
	GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error)
}

// InvoiceRepository for booking invoice lookups
type InvoiceRepository interface {
	GetInvoicesByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error)
}

// PaymentUseCase interface to interact with payment service
type PaymentUseCase interface {
	GenerateInvoiceWithMidtrans(ctx context.Context, bookingID int, tenantID int, dueDate time.Time,
		notes string, items []entity.InvoiceItem, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error)
	GetInvoice(ctx context.Context, invoiceID int) (*entity.Invoice, error)
}

// BookingUsecase manages booking operations
type BookingUsecase struct {
	bookingRepo         *bookingRepo.BookingRepository
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository
	tenantRepo          *tenantRepo.TenantRepository
	roomUsecase         *roomUsecase.RoomUsecase
	paymentRepo         PaymentRepository
	invoiceRepo         InvoiceRepository
	paymentUseCase      PaymentUseCase                // Add this field
}

// NewBookingUsecase creates a new booking usecase
func NewBookingUsecase(
	bookingRepo *bookingRepo.BookingRepository,
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository,
	roomUsecase *roomUsecase.RoomUsecase,
	tenantRepo *tenantRepo.TenantRepository,
	paymentRepo PaymentRepository,
	invoiceRepo InvoiceRepository,
	paymentUseCase PaymentUseCase, // Add this parameter
) *BookingUsecase {
	return &BookingUsecase{
		bookingRepo:         bookingRepo,
		bookingApprovalRepo: bookingApprovalRepo,
		roomUsecase:         roomUsecase,
		tenantRepo:          tenantRepo,
		paymentRepo:         paymentRepo, // Initialize paymentRepo
		invoiceRepo:         invoiceRepo, // Initialize invoiceRepo
		paymentUseCase:      paymentUseCase,
	}
}

// CreateBooking creates a new booking in the system
func (u *BookingUsecase) CreateBooking(ctx context.Context, tenantID, roomID int, checkIn, checkOut time.Time) (*entity.Booking, error) {
	// Check if tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Get room to check availability and calculate price
	room, err := u.roomUsecase.GetRoom(ctx, roomID, false)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Validate gender match with room classification
	// Meeting rooms are available to all genders
	if room.Classification == "ruang_rapat" {
		// Allow all genders
	} else if (tenant.Gender == "L" && room.Classification == "laki_laki") ||
		(tenant.Gender == "P" && room.Classification == "perempuan") {
		// Gender matches room type
	} else {
		// Gender doesn't match
		return nil, errors.New("room gender classification does not match tenant gender")
	}

	// Check if tenant already has an overlapping booking
	hasTenantBooking, err := u.bookingRepo.HasOverlappingBookingForTenant(ctx, tenantID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("error checking tenant booking status: %w", err)
	}
	if hasTenantBooking {
		return nil, errors.New("tenant already has a booking for this period")
	}

	// Check room capacity availability
	isAvailableForCapacity, availableSlots, err := u.roomUsecase.IsRoomAvailableForCapacity(ctx, roomID, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	if !isAvailableForCapacity {
		return nil, errors.New("room is at maximum capacity for the requested dates")
	}

	// Log the available capacity
	log.Printf("Room %d has %d available slots for the requested period", roomID, availableSlots) // Calculate total amount using dynamic rate system
	// We need to determine the rental type ID - for now default to daily (1) for most cases,
	// meeting rooms only allow daily, other rooms can be monthly
	rentalTypeID := 1 // Default to daily
	if room.Classification != "ruang_rapat" {
		// For regular rooms, we could allow monthly but default to daily
		// In the future, this could be a parameter from the user
		rentalTypeID = 1 // Daily rental for simplicity
	}

	costCalculation, err := u.roomUsecase.CalculateBookingCost(ctx, tenantID, roomID, rentalTypeID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate booking cost: %w", err)
	}

	totalAmount := costCalculation.TotalAmount

	// Create booking
	booking := &entity.Booking{
		TenantID:    tenantID,
		RoomID:      roomID,
		CheckIn:     checkIn,
		CheckOut:    checkOut,
		TotalAmount: totalAmount,
		Status:      entity.BookingStatusPending,
	}

	err = u.bookingRepo.Create(ctx, booking)
	if err != nil {
		return nil, err
	}

	// No need to mark room as unavailable, since we now handle availability based on capacity

	// Get the complete booking with all related data properly populated
	completeBooking, err := u.bookingRepo.GetByID(ctx, booking.BookingID)
	if err != nil {
		return nil, fmt.Errorf("booking created but failed to retrieve details: %w", err)
	}

	return completeBooking, nil
}

// CreateBookingWithRentalType creates a new booking with specified rental type
func (u *BookingUsecase) CreateBookingWithRentalType(ctx context.Context, tenantID, roomID, rentalTypeID int, checkIn, checkOut time.Time) (*entity.Booking, error) {
	// Check if tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Get room to check availability and calculate price
	room, err := u.roomUsecase.GetRoom(ctx, roomID, false)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Validate gender match with room classification
	// Meeting rooms are available to all genders
	if room.Classification == "ruang_rapat" {
		// Allow all genders, but meeting rooms can only be rented daily
		if rentalTypeID != 1 {
			return nil, errors.New("meeting rooms can only be rented daily")
		}
	} else if (tenant.Gender == "L" && room.Classification == "laki_laki") ||
		(tenant.Gender == "P" && room.Classification == "perempuan") {
		// Gender matches room type
	} else {
		// Gender doesn't match
		return nil, errors.New("room gender classification does not match tenant gender")
	}

	// Validate rental type
	if rentalTypeID != 1 && rentalTypeID != 2 {
		return nil, errors.New("invalid rental type ID (1=daily, 2=monthly)")
	}

	// Check if tenant already has an overlapping booking
	hasTenantBooking, err := u.bookingRepo.HasOverlappingBookingForTenant(ctx, tenantID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("error checking tenant booking status: %w", err)
	}
	if hasTenantBooking {
		return nil, errors.New("tenant already has a booking for this period")
	}

	// Check room capacity availability
	isAvailableForCapacity, availableSlots, err := u.roomUsecase.IsRoomAvailableForCapacity(ctx, roomID, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	if !isAvailableForCapacity {
		return nil, errors.New("room is at maximum capacity for the requested dates")
	}

	// Log the available capacity
	log.Printf("Room %d has %d available slots for the requested period", roomID, availableSlots)

	// Calculate total amount using dynamic rate system with specified rental type
	costCalculation, err := u.roomUsecase.CalculateBookingCost(ctx, tenantID, roomID, rentalTypeID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate booking cost: %w", err)
	}

	totalAmount := costCalculation.TotalAmount

	// Create booking with rental type
	booking := &entity.Booking{
		TenantID:     tenantID,
		RoomID:       roomID,
		RentalTypeID: rentalTypeID, // Store the rental type ID
		CheckIn:      checkIn,
		CheckOut:     checkOut,
		TotalAmount:  totalAmount,
		Status:       entity.BookingStatusPending,
	}

	err = u.bookingRepo.Create(ctx, booking)
	if err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// Get the complete booking with all related data properly populated
	completeBooking, err := u.bookingRepo.GetByID(ctx, booking.BookingID)
	if err != nil {
		return nil, fmt.Errorf("booking created but failed to retrieve details: %w", err)
	}

	return completeBooking, nil
}

// GetBooking retrieves a booking by ID
func (u *BookingUsecase) GetBooking(ctx context.Context, bookingID int) (*entity.Booking, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}

	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	return booking, nil
}

// GetBookings retrieves bookings with optional filters
func (u *BookingUsecase) GetBookings(ctx context.Context, status string, startDate, endDate time.Time, page, limit int) ([]*entity.Booking, int, error) {
	return u.bookingRepo.List(ctx, status, startDate, endDate, page, limit)
}

// GetTenantBookings retrieves bookings for a specific tenant
func (u *BookingUsecase) GetTenantBookings(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Booking, int, error) {
	if tenantID <= 0 {
		return nil, 0, errors.New("tenant ID is required")
	}

	return u.bookingRepo.GetByTenantID(ctx, fmt.Sprintf("%d", tenantID), status, page, limit)
}

// UpdateBookingStatus updates the status of a booking
func (u *BookingUsecase) UpdateBookingStatus(ctx context.Context, bookingID int, status string) (*entity.Booking, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		string(entity.BookingStatusPending):   true,
		string(entity.BookingStatusApproved):  true,
		string(entity.BookingStatusRejected):  true,
		string(entity.BookingStatusCancelled): true,
		string(entity.BookingStatusCompleted): true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Get booking to check current status
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	// Prevent invalid state transitions
	if booking.Status == entity.BookingStatusCancelled && status != string(entity.BookingStatusCancelled) {
		return nil, errors.New("cannot change status of a cancelled booking")
	}

	if booking.Status == entity.BookingStatusCompleted && status != string(entity.BookingStatusCompleted) {
		return nil, errors.New("cannot change status of a completed booking")
	}

	// CRITICAL: Prevent cancellation of bookings with successful payments
	if status == string(entity.BookingStatusCancelled) || status == string(entity.BookingStatusRejected) {
		// Check if there are any successful payments for this booking
		payments, err := u.paymentRepo.GetByBookingID(ctx, bookingID)
		if err != nil {
			return nil, fmt.Errorf("failed to check payment status: %w", err)
		}

		hasSuccessfulPayment := false
		for _, payment := range payments {
			if payment.Status == "paid" || payment.Status == "verified" || payment.Status == "completed" {
				hasSuccessfulPayment = true
				break
			}
		}

		if hasSuccessfulPayment {
			return nil, fmt.Errorf("cannot cancel/reject booking with successful payments - refund processing required")
		}
	}

	// If cancelling, no need to update room availability anymore since we're using capacity
	// Simply update the status

	// Update status
	if err := u.bookingRepo.UpdateStatus(ctx, bookingID, status); err != nil {
		return nil, fmt.Errorf("failed to update booking status: %w", err)
	}
	// Get updated booking
	updatedBooking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated booking: %w", err)
	}

	return updatedBooking, nil
}

// ValidateBookingForPayment checks if a booking is valid for payment operations
func (u *BookingUsecase) ValidateBookingForPayment(ctx context.Context, bookingID int) error {
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("booking not found: %w", err)
	}

	// Check booking status
	switch booking.Status {
	case entity.BookingStatusCancelled:
		return errors.New("payment not allowed for cancelled booking")
	case entity.BookingStatusRejected:
		return errors.New("payment not allowed for rejected booking")
	case entity.BookingStatusCompleted:
		return errors.New("payment not allowed for completed booking")
	case entity.BookingStatusApproved, entity.BookingStatusPending:
		// These statuses allow payment
		return nil
	default:
		return fmt.Errorf("payment not allowed for booking status: %s", booking.Status)
	}
}

// ApproveBooking approves or rejects a booking
func (u *BookingUsecase) ApproveBooking(ctx context.Context, bookingID int, approverID int, approverRole string, approved bool, comments string) (*entity.BookingApproval, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}
	if approverID <= 0 {
		return nil, errors.New("approver ID is required")
	}

	// Get booking to check current status
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Can only approve/reject pending bookings
	if booking.Status != entity.BookingStatusPending {
		return nil, errors.New("can only approve or reject pending bookings")
	}

	// Create approval record with current time
	approval := &entity.BookingApproval{
		BookingID:  bookingID,
		ApproverID: approverID,
		Approved:   approved,
		Comments:   comments,
		ActedAt:    time.Now(), // Set the current time
	}

	if err := u.bookingApprovalRepo.Create(ctx, approval); err != nil {
		return nil, fmt.Errorf("failed to create approval record: %w", err)
	}

	// Update booking status and approval fields
	newStatus := string(entity.BookingStatusApproved)
	if !approved {
		newStatus = string(entity.BookingStatusRejected)
	}

	// Use the new method that updates both status and approval fields
	if err := u.bookingRepo.UpdateStatusWithApproval(ctx, bookingID, newStatus, approverID, approverRole, comments); err != nil {
		return nil, fmt.Errorf("failed to update booking status and approval: %w", err)
	}
	// If booking is approved, check if it's already paid and assign room if needed
	if approved {
		// Check if booking is already paid
		_, totalAmount, paidAmount, _, err := u.bookingRepo.GetBookingPaymentStatus(ctx, bookingID)
		if err != nil {
			log.Printf("Warning: Failed to check payment status for booking %d: %v", bookingID, err)
		} else if paidAmount >= totalAmount && totalAmount > 0 {
			// Booking is approved and already paid, assign room
			err := u.assignTenantToRoom(ctx, booking.TenantID, bookingID)
			if err != nil {
				log.Printf("Warning: Failed to assign tenant %d to room for booking %d: %v",
					booking.TenantID, bookingID, err)
			} else {
				log.Printf("Successfully assigned tenant %d to room for booking %d",
					booking.TenantID, bookingID)
			}
		}

		// Generate invoice
		invoice, _, err := u.GenerateBookingInvoice(ctx, bookingID, true)
		if err != nil {
			// Log error but don't fail the approval process
			log.Printf("Warning: Failed to generate invoice for booking %d: %v", bookingID, err)
		} else {
			log.Printf("Invoice %d generated for booking %d", invoice.ID, bookingID)
		}
	}

	return approval, nil
}

// GenerateBookingInvoice generates an invoice for a booking
func (u *BookingUsecase) GenerateBookingInvoice(ctx context.Context, bookingID int, enableMidtrans bool) (*entity.Invoice, *entity.MidtransToken, error) {
	// Get booking
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Create invoice items
	items := []entity.InvoiceItem{
		{
			Description: fmt.Sprintf("Room booking: %s (%s - %s)",
				booking.Room.Name,
				booking.CheckIn.Format("Jan 2, 2006"),
				booking.CheckOut.Format("Jan 2, 2006")),
			Quantity:  1,
			UnitPrice: booking.TotalAmount,
			Total:     booking.TotalAmount,
		},
	}

	// Set due date (e.g., 7 days from now)
	dueDate := time.Now().AddDate(0, 0, 7)

	// Generate invoice with optional Midtrans token
	return u.paymentUseCase.GenerateInvoiceWithMidtrans(
		ctx,
		booking.BookingID,
		booking.TenantID,
		dueDate,
		fmt.Sprintf("Invoice for booking #%d", booking.BookingID),
		items,
		enableMidtrans,
	)
}

// GetRoomBookings retrieves all bookings for a specific room
func (u *BookingUsecase) GetRoomBookings(ctx context.Context, roomID int) ([]*entity.Booking, error) {
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	bookings, _, err := u.bookingRepo.GetRoomBookings(ctx, roomID)
	return bookings, err
}

// GetBookingPaymentStatus retrieves payment status details for a booking
func (u *BookingUsecase) GetBookingPaymentStatus(ctx context.Context, bookingID int) (*entity.BookingPaymentStatus, error) {
	// Verify booking exists
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Get all payments and invoices by booking ID
	payments, err := u.paymentRepo.GetByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	invoices, err := u.invoiceRepo.GetInvoicesByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices: %w", err)
	}

	// Calculate totals
	var totalAmount, paidAmount, pendingAmount float64
	var lastPaymentDate *time.Time

	for _, invoice := range invoices {
		totalAmount += invoice.TotalAmount
	}

	for _, payment := range payments {
		switch payment.Status {
		case entity.PaymentVerified:
			paidAmount += payment.Amount
			if lastPaymentDate == nil || payment.PaymentDate.After(*lastPaymentDate) {
				lastPaymentDate = payment.PaymentDate
			}
		case entity.PaymentPending:
			pendingAmount += payment.Amount
		}
	}

	return &entity.BookingPaymentStatus{
		BookingID:       bookingID,
		TotalAmount:     totalAmount,
		PaidAmount:      paidAmount,
		PendingAmount:   pendingAmount,
		PaymentStatus:   booking.PaymentStatus,
		LastPaymentDate: lastPaymentDate,
		Payments:        payments,
		Invoices:        invoices,
	}, nil
}

// InitiatePaymentForBooking starts a payment flow for a booking
func (u *BookingUsecase) InitiatePaymentForBooking(ctx context.Context, bookingID int, paymentMethod string) (*entity.PaymentInitiation, error) {
	// Get the booking
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("booking not found: %w", err)
	}

	// Get invoices for this booking
	invoices, err := u.invoiceRepo.GetInvoicesByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices: %w", err)
	}

	if len(invoices) == 0 {
		return nil, errors.New("no invoices found for this booking")
	}

	// Use the first unpaid or partially paid invoice
	var targetInvoice *entity.Invoice
	for _, invoice := range invoices {
		if invoice.Status != entity.InvoicePaid {
			targetInvoice = invoice
			break
		}
	}

	if targetInvoice == nil {
		return nil, errors.New("all invoices for this booking are already paid")
	}

	return &entity.PaymentInitiation{
		BookingID:     bookingID,
		InvoiceID:     targetInvoice.ID,
		TenantID:      booking.TenantID,
		Amount:        targetInvoice.TotalAmount,
		PaymentMethod: paymentMethod,
	}, nil
}

// SynchronizeBookingStatus ensures booking status is in sync with payment status
func (u *BookingUsecase) SynchronizeBookingStatus(ctx context.Context, bookingID int) error {
	paymentStatus, err := u.GetBookingPaymentStatus(ctx, bookingID)
	if err != nil {
		return err
	}

	// Get the booking
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("booking not found: %w", err)
	}

	// Update booking status based on payment if needed
	if paymentStatus.PaymentStatus == "paid" && booking.Status == entity.BookingStatusPending {
		booking.Status = entity.BookingStatusApproved
		err = u.bookingRepo.Update(ctx, booking)
		if err != nil {
			return fmt.Errorf("failed to update booking status: %w", err)
		}
	}

	return nil
}

// GetCurrentAndUpcomingBookingsByTenant retrieves current and upcoming bookings for a tenant.
func (u *BookingUsecase) GetCurrentAndUpcomingBookingsByTenant(ctx context.Context, tenantID string) ([]*entity.Booking, error) {
	// Validate tenant ID (optional, depends on your validation strategy)
	if tenantID == "" {
		return nil, errors.New("tenant ID cannot be empty")
	}

	bookings, _, err := u.bookingRepo.GetCurrentAndUpcomingBookingsByTenant(ctx, tenantID) // Adjusted to ignore the count
	if err != nil {
		return nil, fmt.Errorf("failed to get current and upcoming bookings: %w", err)
	}

	return bookings, nil
}

// assignTenantToRoom assigns a tenant to a room based on their approved and paid booking
func (u *BookingUsecase) assignTenantToRoom(ctx context.Context, tenantID int, bookingID int) error {
	// Get the booking details to find the room
	booking, err := u.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking details: %w", err)
	}

	// Verify booking is approved
	if booking.Status != entity.BookingStatusApproved {
		return fmt.Errorf("booking %d is not approved (status: %s)", bookingID, booking.Status)
	}

	// Check payment status
	_, totalAmount, paidAmount, _, err := u.bookingRepo.GetBookingPaymentStatus(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to check payment status: %w", err)
	}

	if paidAmount < totalAmount {
		return fmt.Errorf("booking %d is not fully paid (paid: %.2f, total: %.2f)", bookingID, paidAmount, totalAmount)
	}

	// Log the room assignment action
	log.Printf("Assigning tenant %d to room %d for booking %d (check-in: %s, check-out: %s)\n",
		tenantID, booking.RoomID, bookingID,
		booking.CheckIn.Format("2006-01-02"),
		booking.CheckOut.Format("2006-01-02"))

	// Note: The actual room assignment is already handled by the booking being approved and paid.
	// The room occupancy will be calculated dynamically by the getRoomOccupants query
	// which looks for approved bookings with paid status.

	// The currentRoomAssignment for tenants is also calculated dynamically
	// by the GetCurrentRoomAssignment method in the tenant repository.

	return nil
}
