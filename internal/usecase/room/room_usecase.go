package usecase

import (
	"context"
	"errors"
	"fmt"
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

// GetRoomsByGender retrieves rooms with pagination and optional filters, restricted by gender
func (u *RoomUsecase) GetRoomsByGender(ctx context.Context, gender, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	// Validate gender
	if gender != "L" && gender != "P" {
		return nil, 0, errors.New("invalid gender specified")
	}

	return u.roomRepo.ListByGender(ctx, gender, classification, rentalType, page, limit)
}

// ValidateRoomGenderMatch validates that the tenant's gender matches the room's classification
func (u *RoomUsecase) ValidateRoomGenderMatch(ctx context.Context, roomID int, gender string) error {
	if gender != "L" && gender != "P" {
		return errors.New("invalid gender specified")
	}

	return u.roomRepo.ValidateRoomGenderMatch(ctx, roomID, gender)
}

// CreateRoom creates a new room with pricing based on classification and rental type
func (u *RoomUsecase) CreateRoom(ctx context.Context, name, classification, rentalType string, capacity int, description string, amenities []*entity.RoomAmenity) (*entity.Room, error) {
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
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}

	// Enforce maximum capacity of 4 people
	if capacity > 4 {
		return nil, errors.New("maximum room capacity is 4 people")
	}

	// Validate classification type - ensure it exists
	if !u.isValidClassification(classification) {
		return nil, errors.New("invalid room classification")
	}

	// Validate rental type
	if !u.isValidRentalType(rentalType) {
		return nil, errors.New("invalid rental type")
	}

	// Don't allow monthly rental for meeting rooms
	if classification == "ruang_rapat" && rentalType == "bulanan" {
		return nil, errors.New("meeting rooms are only available for daily rental")
	}

	// Get the rate based on classification and rental type
	rate, err := u.roomRepo.GetRateByClassificationAndType(ctx, classification, rentalType)
	if err != nil {
		return nil, fmt.Errorf("failed to determine room rate: %w", err)
	}

	room := &entity.Room{
		Name:           name,
		Classification: classification,
		RentalType:     rentalType,
		Rate:           rate,
		Capacity:       capacity,
		Description:    description,
	}

	// Create the room first
	err = u.roomRepo.Create(ctx, room)
	if err != nil {
		return nil, err
	}

	// Add amenities if provided
	if len(amenities) > 0 {
		// Update room IDs for all amenities
		for _, amenity := range amenities {
			amenity.RoomID = room.ID
		}

		// Add the amenities to the room
		addedAmenities, err := u.roomRepo.AddRoomAmenities(ctx, room.ID, amenities)
		if err != nil {
			// Consider transaction rollback here if database supports it
			return nil, fmt.Errorf("room created but failed to add amenities: %w", err)
		}

		// Update the room's amenities list
		room.Amenities = addedAmenities
	}

	return room, nil
}

// UpdateRoom updates room details while enforcing pricing rules
func (u *RoomUsecase) UpdateRoom(ctx context.Context, roomID int, name, classification, rentalType string, capacity int, description string, amenities []*entity.RoomAmenity) (*entity.Room, error) {
	// Check if room exists
	room, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if name != "" {
		room.Name = name
	}

	// Track if we need to update the rate
	rateNeedsUpdate := false

	if classification != "" && classification != room.Classification {
		// Don't allow monthly rental for meeting rooms
		if classification == "ruang_rapat" && (room.RentalType == "bulanan" || rentalType == "bulanan") {
			return nil, errors.New("meeting rooms are only available for daily rental")
		}

		// Validate classification type
		if !u.isValidClassification(classification) {
			return nil, errors.New("invalid room classification")
		}

		room.Classification = classification
		rateNeedsUpdate = true
	}

	if rentalType != "" && rentalType != room.RentalType {
		// Don't allow monthly rental for meeting rooms
		if (room.Classification == "ruang_rapat" || classification == "ruang_rapat") && rentalType == "bulanan" {
			return nil, errors.New("meeting rooms are only available for daily rental")
		}

		// Validate rental type
		if !u.isValidRentalType(rentalType) {
			return nil, errors.New("invalid rental type")
		}

		room.RentalType = rentalType
		rateNeedsUpdate = true
	}

	// Update the rate if classification or rental type changed
	if rateNeedsUpdate {
		newRate, err := u.roomRepo.GetRateByClassificationAndType(ctx, room.Classification, room.RentalType)
		if err != nil {
			return nil, fmt.Errorf("failed to determine room rate: %w", err)
		}
		room.Rate = newRate
	}

	if capacity > 0 {
		// Enforce maximum capacity of 4 people
		if capacity > 4 {
			return nil, errors.New("maximum room capacity is 4 people")
		}
		room.Capacity = capacity
	}
	if description != "" {
		room.Description = description
	}

	// Update the room in the database
	err = u.roomRepo.Update(ctx, room)
	if err != nil {
		return nil, err
	}

	// If amenities are provided, handle them
	if amenities != nil {
		// First, get existing amenities
		existingAmenities, err := u.roomRepo.GetRoomAmenities(ctx, roomID)
		if err != nil {
			return nil, fmt.Errorf("failed to get existing amenities: %w", err)
		}

		// Create a map of existing amenities for quick lookup
		existingMap := make(map[int]*entity.RoomAmenity)
		for _, a := range existingAmenities {
			existingMap[a.FeatureID] = a
		}

		// Create slices for add, update, delete operations
		var toAdd, toUpdate []*entity.RoomAmenity
		featureIDsToKeep := make(map[int]bool)

		// Classify amenities by operation (add or update)
		for _, a := range amenities {
			a.RoomID = roomID
			featureIDsToKeep[a.FeatureID] = true

			if existing, ok := existingMap[a.FeatureID]; ok {
				// Update if quantity changed
				if existing.Quantity != a.Quantity {
					toUpdate = append(toUpdate, a)
				}
			} else {
				// Add new amenity
				toAdd = append(toAdd, a)
			}
		}

		// Find amenities to remove (those in existing that aren't in the new set)
		for _, existing := range existingAmenities {
			if !featureIDsToKeep[existing.FeatureID] {
				// Delete this amenity
				err := u.roomRepo.RemoveRoomAmenity(ctx, roomID, existing.FeatureID)
				if err != nil {
					return nil, fmt.Errorf("failed to remove amenity: %w", err)
				}
			}
		}

		// Add new amenities
		if len(toAdd) > 0 {
			_, err := u.roomRepo.AddRoomAmenities(ctx, roomID, toAdd)
			if err != nil {
				return nil, fmt.Errorf("failed to add amenities: %w", err)
			}
		}

		// Update existing amenities
		for _, a := range toUpdate {
			_, err := u.roomRepo.UpdateRoomAmenity(ctx, roomID, a.FeatureID, a.Quantity)
			if err != nil {
				return nil, fmt.Errorf("failed to update amenity: %w", err)
			}
		}

		// Refresh amenities
		updatedAmenities, err := u.roomRepo.GetRoomAmenities(ctx, roomID)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh amenities: %w", err)
		}
		room.Amenities = updatedAmenities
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

// AddRoomAmenities adds amenities to a room
func (u *RoomUsecase) AddRoomAmenities(ctx context.Context, roomID int, amenities []*entity.RoomAmenity) ([]*entity.RoomAmenity, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if len(amenities) == 0 {
		return nil, errors.New("no amenities provided")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Add amenities
	return u.roomRepo.AddRoomAmenities(ctx, roomID, amenities)
}

// GetRoomAmenities retrieves all amenities for a room
func (u *RoomUsecase) GetRoomAmenities(ctx context.Context, roomID int) ([]*entity.RoomAmenity, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return u.roomRepo.GetRoomAmenities(ctx, roomID)
}

// UpdateRoomAmenity updates the quantity of an amenity for a room
func (u *RoomUsecase) UpdateRoomAmenity(ctx context.Context, roomID, featureID, quantity int) (*entity.RoomAmenity, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if featureID <= 0 {
		return nil, errors.New("invalid feature ID")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return u.roomRepo.UpdateRoomAmenity(ctx, roomID, featureID, quantity)
}

// RemoveRoomAmenity removes an amenity from a room
func (u *RoomUsecase) RemoveRoomAmenity(ctx context.Context, roomID, featureID int) error {
	// Validate inputs
	if roomID <= 0 {
		return errors.New("invalid room ID")
	}
	if featureID <= 0 {
		return errors.New("invalid feature ID")
	}

	// Check if room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return err
	}

	return u.roomRepo.RemoveRoomAmenity(ctx, roomID, featureID)
}

// GetAvailableFeatures retrieves all available room features that can be added as amenities
func (u *RoomUsecase) GetAvailableFeatures(ctx context.Context) ([]*entity.RoomFeature, error) {
	return u.roomRepo.GetAvailableFeatures(ctx)
}

// Helper methods to validate input
func (u *RoomUsecase) isValidClassification(classification string) bool {
	validClassifications := map[string]bool{
		"perempuan":     true,
		"laki_laki":     true,
		"non_mahasiswa": true,
		"ruang_rapat":   true,
	}

	return validClassifications[classification]
}

func (u *RoomUsecase) isValidRentalType(rentalType string) bool {
	validRentalTypes := map[string]bool{
		"harian":  true,
		"bulanan": true,
	}

	return validRentalTypes[rentalType]
}
