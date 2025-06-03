package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa" // Fixed import
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// BookingUsecase manages booking operations
type BookingUsecase struct {
	bookingRepo         *bookingRepo.BookingRepository
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository
	tenantRepo          *tenantRepo.TenantRepository // Added tenant repo
	roomUsecase         *roomUsecase.RoomUsecase
}

// NewBookingUsecase creates a new booking usecase
func NewBookingUsecase(
	bookingRepo *bookingRepo.BookingRepository,
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository,
	roomUsecase *roomUsecase.RoomUsecase,
	tenantRepo *tenantRepo.TenantRepository, // Added tenant repo parameter
) *BookingUsecase {
	return &BookingUsecase{
		bookingRepo:         bookingRepo,
		bookingApprovalRepo: bookingApprovalRepo,
		roomUsecase:         roomUsecase,
		tenantRepo:          tenantRepo, // Set tenant repo
	}
}

// CreateBooking creates a new booking
func (u *BookingUsecase) CreateBooking(ctx context.Context, tenantID string, roomID int, startDate, endDate time.Time) (*entity.Booking, error) {
	// Check if tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Get room to validate it exists
	room, err := u.roomUsecase.GetRoom(ctx, roomID)
	if err != nil {
		return nil, errors.New("room not found")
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

	// Check if room is available for the requested dates
	isAvailable, err := u.roomUsecase.IsRoomAvailable(ctx, roomID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	if !isAvailable {
		return nil, errors.New("room is not available for the requested dates")
	}

	// Calculate total amount
	daysCount := int(endDate.Sub(startDate).Hours() / 24)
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
		StartDate:   startDate,
		EndDate:     endDate,
		TotalAmount: totalAmount,
		Status:      entity.BookingStatusPending,
	}

	err = u.bookingRepo.Create(ctx, booking)
	if err != nil {
		return nil, err
	}

	// Mark room as unavailable for the booked dates
	err = u.roomUsecase.MarkRoomUnavailable(ctx, roomID, startDate, endDate)
	if err != nil {
		// If we failed to mark the room as unavailable, rollback the booking
		deleteErr := u.bookingRepo.Delete(ctx, booking.ID)
		if deleteErr != nil {
			// Log the error but continue with the main error
			fmt.Printf("Failed to delete booking during rollback: %v\n", deleteErr)
		}
		return nil, errors.New("failed to update room availability")
	}

	// Get the complete booking with all related data properly populated
	completeBooking, err := u.bookingRepo.GetByID(ctx, booking.ID)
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
func (u *BookingUsecase) GetTenantBookings(ctx context.Context, tenantID, status string, page, limit int) ([]*entity.Booking, int, error) {
	if tenantID == "" {
		return nil, 0, errors.New("tenant ID is required")
	}

	return u.bookingRepo.GetByTenantID(ctx, tenantID, status, page, limit) // Corrected method call
}

// UpdateBookingStatus updates the status of a booking
func (u *BookingUsecase) UpdateBookingStatus(ctx context.Context, bookingID int, status string) (*entity.Booking, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		entity.BookingStatusPending:   true,
		entity.BookingStatusApproved:  true,
		entity.BookingStatusRejected:  true,
		entity.BookingStatusCancelled: true,
		entity.BookingStatusCompleted: true,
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
	if booking.Status == entity.BookingStatusCancelled && status != entity.BookingStatusCancelled {
		return nil, errors.New("cannot change status of a cancelled booking")
	}

	if booking.Status == entity.BookingStatusCompleted && status != entity.BookingStatusCompleted {
		return nil, errors.New("cannot change status of a completed booking")
	}

	// If cancelling, we need to update room availability
	if status == entity.BookingStatusCancelled && booking.Status != entity.BookingStatusCancelled {
		if err := u.roomUsecase.MarkRoomAvailable(ctx, booking.RoomID, booking.StartDate, booking.EndDate); err != nil {
			return nil, fmt.Errorf("failed to update room availability: %w", err)
		}
	}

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
	newStatus := entity.BookingStatusApproved
	if !approved {
		newStatus = entity.BookingStatusRejected
	}

	if err := u.bookingRepo.UpdateStatus(ctx, bookingID, newStatus); err != nil {
		return nil, fmt.Errorf("failed to update booking status: %w", err)
	}

	// If rejected, make room available again
	if !approved {
		if err := u.roomUsecase.MarkRoomAvailable(ctx, booking.RoomID, booking.StartDate, booking.EndDate); err != nil {
			return nil, fmt.Errorf("failed to update room availability: %w", err)
		}
	}

	return approval, nil
}

// GetRoomBookings retrieves all bookings for a specific room
func (u *BookingUsecase) GetRoomBookings(ctx context.Context, roomID int) ([]*entity.Booking, error) {
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	return u.bookingRepo.GetRoomBookings(ctx, roomID)
}
