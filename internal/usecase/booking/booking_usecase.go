package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment" // Import payment repository
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// BookingUsecase manages booking operations
type BookingUsecase struct {
	bookingRepo         *bookingRepo.BookingRepository
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository
	tenantRepo          *tenantRepo.TenantRepository
	roomUsecase         *roomUsecase.RoomUsecase
	paymentRepo         *paymentRepo.PaymentRepository // Added paymentRepo field
}

// NewBookingUsecase creates a new booking usecase
func NewBookingUsecase(
	bookingRepo *bookingRepo.BookingRepository,
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository,
	roomUsecase *roomUsecase.RoomUsecase,
	tenantRepo *tenantRepo.TenantRepository,
	paymentRepo *paymentRepo.PaymentRepository, // Added paymentRepo parameter
) *BookingUsecase {
	return &BookingUsecase{
		bookingRepo:         bookingRepo,
		bookingApprovalRepo: bookingApprovalRepo,
		roomUsecase:         roomUsecase,
		tenantRepo:          tenantRepo,
		paymentRepo:         paymentRepo, // Initialize paymentRepo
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
	log.Printf("Room %d has %d available slots for the requested period", roomID, availableSlots)

	// Calculate total amount
	daysCount := int(checkOut.Sub(checkIn).Hours() / 24)
	if daysCount < 1 {
		daysCount = 1 // Minimum 1 day booking
	}

	var totalAmount float64
	if room.RentalType == "harian" {
		totalAmount = room.Rate * float64(daysCount)
	} else if room.RentalType == "bulanan" {
		// For monthly, ensure at least one month is charged if daysCount is > 0
		monthsCount := (daysCount + 29) / 30   // Ceiling division for months
		if monthsCount == 0 && daysCount > 0 { // Ensure at least one month for any part of a month
			monthsCount = 1
		}
		totalAmount = room.Rate * float64(monthsCount)
	} else {
		// Default to daily calculation if rental type is unknown or not set
		totalAmount = room.Rate * float64(daysCount)
	}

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

// ApproveBooking approves or rejects a booking
func (u *BookingUsecase) ApproveBooking(ctx context.Context, bookingID int, approverID int, approved bool, comments string) (*entity.BookingApproval, error) {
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

	// Update booking status based on approval
	newStatus := string(entity.BookingStatusApproved)
	if !approved {
		newStatus = string(entity.BookingStatusRejected)
	}

	if err := u.bookingRepo.UpdateStatus(ctx, bookingID, newStatus); err != nil {
		return nil, fmt.Errorf("failed to update booking status: %w", err)
	}

	// If rejected, no need to make room available again since we're using capacity

	return approval, nil
}

// GetRoomBookings retrieves all bookings for a specific room
func (u *BookingUsecase) GetRoomBookings(ctx context.Context, roomID int) ([]*entity.Booking, error) {
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	bookings, _, err := u.bookingRepo.GetRoomBookings(ctx, roomID)
	return bookings, err
}

// GetBookingPaymentStatus retrieves the payment status for a booking
func (u *BookingUsecase) GetBookingPaymentStatus(ctx context.Context, bookingID int) (*entity.BookingPaymentStatus, float64, float64, *time.Time, []*entity.Payment, error) {
	// Correctly assign all 5 return values from the repository call
	paymentStatus, totalAmount, paidAmount, lastPaymentDate, err := u.bookingRepo.GetBookingPaymentStatus(ctx, bookingID)
	if err != nil {
		return nil, 0.0, 0.0, nil, nil, fmt.Errorf("failed to get booking payment status from repository: %w", err)
	}

	// Fetch individual payments for the booking
	valPayments, err := u.paymentRepo.GetByBookingID(ctx, bookingID)
	if err != nil {
		// Log or handle error, but might proceed with status and amounts
		log.Printf("Warning: could not fetch individual payments for booking %d: %v", bookingID, err)
		return paymentStatus, totalAmount, paidAmount, lastPaymentDate, nil, nil
	}

	// Convert []entity.Payment to []*entity.Payment
	ptrPayments := make([]*entity.Payment, len(valPayments))
	for i := range valPayments {
		ptrPayments[i] = &valPayments[i]
	}

	return paymentStatus, totalAmount, paidAmount, lastPaymentDate, ptrPayments, nil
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
