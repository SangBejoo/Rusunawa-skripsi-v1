package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
)

type RoomUsecase struct {
	roomRepo             *roomRepo.RoomRepository
	roomAvailabilityRepo *roomRepo.RoomAvailabilityRepository
}

func NewRoomUsecase(
	roomRepo *roomRepo.RoomRepository,
	roomAvailabilityRepo *roomRepo.RoomAvailabilityRepository,
) *RoomUsecase {
	return &RoomUsecase{
		roomRepo:             roomRepo,
		roomAvailabilityRepo: roomAvailabilityRepo,
	}
}

// GetRoom retrieves a room by ID
func (u *RoomUsecase) GetRoom(ctx context.Context, roomID int) (*entity.Room, error) {
	return u.roomRepo.GetByID(ctx, roomID)
}

// GetRooms retrieves rooms with pagination and optional filters
func (u *RoomUsecase) GetRooms(ctx context.Context, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	return u.roomRepo.List(ctx, classification, rentalType, page, limit)
}

// CreateRoom creates a new room
func (u *RoomUsecase) CreateRoom(ctx context.Context, name, classification, rentalType string, rate float64, capacity int, description string) (*entity.Room, error) {
	// Validate inputs
	if name == "" {
		return nil, errors.New("room name is required")
	}
	if classification == "" {
		return nil, errors.New("room classification is required")
	}
	if rentalType == "" {
		return nil, errors.New("rental type is required")
	}
	if rate <= 0 {
		return nil, errors.New("rate must be positive")
	}
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}

	room := &entity.Room{
		Name:           name,
		Classification: classification,
		RentalType:     rentalType,
		Rate:           rate,
		Capacity:       capacity,
		Description:    description,
	}

	err := u.roomRepo.Create(ctx, room)
	if err != nil {
		return nil, err
	}

	return room, nil
}

// UpdateRoom updates room details
func (u *RoomUsecase) UpdateRoom(ctx context.Context, roomID int, name, classification, rentalType string, rate float64, capacity int, description string) (*entity.Room, error) {
	// Check if room exists
	room, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if name != "" {
		room.Name = name
	}
	if classification != "" {
		room.Classification = classification
	}
	if rentalType != "" {
		room.RentalType = rentalType
	}
	if rate > 0 {
		room.Rate = rate
	}
	if capacity > 0 {
		room.Capacity = capacity
	}
	if description != "" {
		room.Description = description
	}

	err = u.roomRepo.Update(ctx, room)
	if err != nil {
		return nil, err
	}

	return room, nil
}

// DeleteRoom removes a room
func (u *RoomUsecase) DeleteRoom(ctx context.Context, roomID int) error {
	return u.roomRepo.Delete(ctx, roomID)
}

// GetRoomAvailability retrieves availability for a room within a date range
func (u *RoomUsecase) GetRoomAvailability(ctx context.Context, roomID int, startDate, endDate time.Time) ([]*entity.RoomAvailability, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if startDate.IsZero() || endDate.IsZero() {
		return nil, errors.New("start and end dates are required")
	}
	if endDate.Before(startDate) {
		return nil, errors.New("end date cannot be before start date")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return u.roomAvailabilityRepo.GetRoomAvailability(ctx, roomID, startDate, endDate)
}

// UpdateRoomAvailability updates availability for a room on a specific date
func (u *RoomUsecase) UpdateRoomAvailability(ctx context.Context, roomID int, date time.Time, isAvailable bool) (*entity.RoomAvailability, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if date.IsZero() {
		return nil, errors.New("date is required")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return u.roomAvailabilityRepo.UpdateRoomAvailability(ctx, roomID, date, isAvailable)
}

// IsRoomAvailable checks if a room is available for a date range
func (u *RoomUsecase) IsRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) (bool, error) {
	// Validate inputs
	if roomID <= 0 {
		return false, errors.New("invalid room ID")
	}
	if startDate.IsZero() || endDate.IsZero() {
		return false, errors.New("start and end dates are required")
	}
	if endDate.Before(startDate) {
		return false, errors.New("end date cannot be before start date")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return false, err
	}

	return u.roomAvailabilityRepo.IsRoomAvailable(ctx, roomID, startDate, endDate)
}

// MarkRoomUnavailable marks a room as unavailable for a date range
func (u *RoomUsecase) MarkRoomUnavailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	// Validate inputs
	if roomID <= 0 {
		return errors.New("invalid room ID")
	}
	if startDate.IsZero() || endDate.IsZero() {
		return errors.New("start and end dates are required")
	}
	if endDate.Before(startDate) {
		return errors.New("end date cannot be before start date")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return err
	}

	return u.roomAvailabilityRepo.MarkRoomUnavailable(ctx, roomID, startDate, endDate)
}

// MarkRoomAvailable marks a room as available for a date range
func (u *RoomUsecase) MarkRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	// Validate inputs
	if roomID <= 0 {
		return errors.New("invalid room ID")
	}
	if startDate.IsZero() || endDate.IsZero() {
		return errors.New("start and end dates are required")
	}
	if endDate.Before(startDate) {
		return errors.New("end date cannot be before start date")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return err
	}

	return u.roomAvailabilityRepo.MarkRoomAvailable(ctx, roomID, startDate, endDate)
}
