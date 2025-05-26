package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// BookingUsecase manages booking operations
type BookingUsecase struct {
	bookingRepo         *bookingRepo.BookingRepository
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository
	roomUsecase         *roomUsecase.RoomUsecase
}

// NewBookingUsecase creates a new booking usecase
func NewBookingUsecase(
	bookingRepo *bookingRepo.BookingRepository,
	bookingApprovalRepo *bookingRepo.BookingApprovalRepository,
	roomUsecase *roomUsecase.RoomUsecase,
) *BookingUsecase {
	return &BookingUsecase{
		bookingRepo:         bookingRepo,
		bookingApprovalRepo: bookingApprovalRepo,
		roomUsecase:         roomUsecase,
	}
}

// CreateBooking creates a new booking
func (u *BookingUsecase) CreateBooking(ctx context.Context, tenantID string, roomID int, startDate, endDate time.Time) (*entity.Booking, error) {
	// Validate inputs
	if tenantID == "" {
		return nil, errors.New("tenant ID is required")
	}
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if startDate.IsZero() || endDate.IsZero() {
		return nil, errors.New("start and end dates are required")
	}
	if startDate.After(endDate) {
		return nil, errors.New("start date cannot be after end date")
	}
	if startDate.Before(time.Now()) {
		return nil, errors.New("start date cannot be in the past")
	}

	// Check if room exists
	room, err := u.roomUsecase.GetRoom(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Check room availability
	isAvailable, err := u.roomUsecase.IsRoomAvailable(ctx, roomID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to check room availability: %w", err)
	}
	if !isAvailable {
		return nil, errors.New("room is not available for the selected dates")
	}

	// Create booking
	booking := &entity.Booking{
		TenantID:  tenantID,
		RoomID:    roomID,
		StartDate: startDate,
		EndDate:   endDate,
		Status:    entity.BookingStatusPending,
	}

	// Save booking to database
	if err := u.bookingRepo.Create(ctx, booking); err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// Mark room as unavailable for the booking period
	if err := u.roomUsecase.MarkRoomUnavailable(ctx, roomID, startDate, endDate); err != nil {
		return nil, fmt.Errorf("failed to update room availability: %w", err)
	}

	// Attach room information to the booking
	booking.Room = room

	return booking, nil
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

	return u.bookingRepo.GetTenantBookings(ctx, tenantID, status, page, limit)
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
func (u *BookingUsecase) ApproveBooking(ctx context.Context, bookingID int, approverID string, approved bool, comments string) (*entity.BookingApproval, error) {
	if bookingID <= 0 {
		return nil, errors.New("invalid booking ID")
	}
	if approverID == "" {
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

	// Create approval record
	approval := &entity.BookingApproval{
		BookingID:  bookingID,
		ApproverID: approverID,
		Approved:   approved,
		Comments:   comments,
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
