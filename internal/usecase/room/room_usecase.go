package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
)

// RoomUsecase manages room operations
type RoomUsecase struct {
	roomRepo             *roomRepo.RoomRepository
	bookingRepo          *bookingRepo.BookingRepository
	roomAvailabilityRepo *roomRepo.RoomAvailabilityRepository
}

// NewRoomUsecase creates a new room usecase
func NewRoomUsecase(
	roomRepo *roomRepo.RoomRepository,
	bookingRepo *bookingRepo.BookingRepository,
	roomAvailabilityRepo *roomRepo.RoomAvailabilityRepository,
) *RoomUsecase {
	return &RoomUsecase{
		roomRepo:             roomRepo,
		bookingRepo:          bookingRepo,
		roomAvailabilityRepo: roomAvailabilityRepo,
	}
}

// RoomQueryParams represents the params used for querying rooms
type RoomQueryParams struct {
	// Add occupants inclusion flag
	IncludeOccupants *bool
}

// GetRoom retrieves a room by ID
func (u *RoomUsecase) GetRoom(ctx context.Context, id int, includeOccupants bool) (*entity.Room, error) {
	// Check if we should include occupants
	if includeOccupants {
		return u.roomRepo.GetRoomWithDetails(ctx, id)
	}

	return u.roomRepo.GetByID(ctx, id)
}

// GetRooms retrieves rooms with optional filters
func (u *RoomUsecase) GetRooms(ctx context.Context, params *entity.RoomQueryParams) ([]*entity.Room, int, error) {
	// Check if we should include occupants in the list query
	if params.IncludeOccupants != nil && *params.IncludeOccupants {
		return u.roomRepo.ListRoomsWithOccupants(ctx, params)
	}

	return u.roomRepo.ListRooms(ctx, params)
}

// GetRoomsByGender retrieves rooms with pagination and optional filters, restricted by gender
func (u *RoomUsecase) GetRoomsByGender(ctx context.Context, gender, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	// Validate gender
	if gender != "L" && gender != "P" {
		return nil, 0, errors.New("invalid gender specified")
	}

	return u.roomRepo.GetRoomsByGender(ctx, gender, page, limit)
}

// ValidateRoomGenderMatch validates that the tenant's gender matches the room's classification
func (u *RoomUsecase) ValidateRoomGenderMatch(ctx context.Context, roomID int, gender string) error {
	if gender != "L" && gender != "P" {
		return errors.New("invalid gender specified")
	}

	// Get the room to check its classification
	room, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return err
	}

	// Check if room classification matches tenant gender
	if (gender == "L" && room.Classification != "laki_laki") ||
		(gender == "P" && room.Classification != "perempuan") {
		return errors.New("tenant gender does not match room classification")
	}

	return nil
}

// CreateRoom creates a new room with pricing based on classification and rental type
func (u *RoomUsecase) CreateRoom(ctx context.Context, name string, classificationID, rentalTypeID int, capacity int, description string, buildingID, floorID int, roomNumber string, amenities []*entity.RoomAmenity, images []*entity.RoomImage) (*entity.Room, error) {
	// Validate inputs
	if name == "" {
		return nil, errors.New("room name is required")
	}
	if classificationID <= 0 {
		return nil, errors.New("room classification is required")
	}
	if rentalTypeID <= 0 {
		return nil, errors.New("rental type is required")
	}
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}
	if buildingID <= 0 {
		return nil, errors.New("building selection is required")
	}
	if floorID <= 0 {
		return nil, errors.New("floor selection is required")
	}

	// Enforce maximum capacity of 4 people
	if capacity > 4 {
		return nil, errors.New("maximum room capacity is 4 people")
	}

	// Get classification name from ID - handle this directly with mapping for now
	var classification string
	switch classificationID {
	case 1:
		classification = "perempuan"
	case 2:
		classification = "laki_laki"
	case 3:
		classification = "VIP"
	case 4:
		classification = "ruang_rapat"
	default:
		return nil, fmt.Errorf("invalid classification ID: %d", classificationID)
	}

	// Get rental type name from ID
	var rentalType string
	switch rentalTypeID {
	case 1:
		rentalType = "harian"
	case 2:
		rentalType = "bulanan"
	default:
		return nil, fmt.Errorf("invalid rental type ID: %d", rentalTypeID)
	}
	// Don't allow monthly rental for meeting rooms
	if classification == "ruang_rapat" && rentalType == "bulanan" {
		return nil, errors.New("meeting rooms are only available for daily rental")
	}

	// Note: Room rates are now dynamic and calculated at booking time,
	// so we don't store static rates in the room entity

	room := &entity.Room{
		Name:             name,
		ClassificationID: classificationID,
		Classification:   classification,
		Capacity:         capacity,
		Description:      description,
		BuildingID:       &buildingID, // Add building_id
		FloorID:          &floorID,    // Add floor_id
		RoomNumber:       roomNumber,  // Add room_number
		IsAvailable:      true,        // Set room as available by default
		Amenities:        amenities,   // Add amenities to room
		Images:           images,      // Add images to room
	} // Create the room with amenities and images
	err := u.roomRepo.CreateRoom(ctx, room)
	if err != nil {
		return nil, err
	}

	// Fetch the complete room data with amenities and images
	createdRoom, err := u.roomRepo.GetRoomByID(ctx, room.ID)
	if err != nil {
		return nil, fmt.Errorf("room created but failed to fetch complete data: %w", err)
	}

	return createdRoom, nil
}

// UpdateRoom updates room details while enforcing pricing rules
func (u *RoomUsecase) UpdateRoom(ctx context.Context, roomID int, name string, classificationID, rentalTypeID int, capacity int, description string, amenities []*entity.RoomAmenity) (*entity.Room, error) {
	// Check if room exists
	room, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	// Update fields if provided
	if name != "" {
		room.Name = name
	}

	// Handle classification update
	if classificationID > 0 && classificationID != room.ClassificationID {
		// Map classification ID to name
		var classification string
		switch classificationID {
		case 1:
			classification = "perempuan"
		case 2:
			classification = "laki_laki"
		case 3:
			classification = "VIP"
		case 4:
			classification = "ruang_rapat"
		default:
			return nil, fmt.Errorf("invalid classification ID: %d", classificationID)
		}

		room.ClassificationID = classificationID
		room.Classification = classification
	}

	// Note: Rental type is no longer stored in room entity - it's handled dynamically
	// during booking based on tenant type and room classification

	// Update capacity if provided
	if capacity > 0 {
		// Enforce maximum capacity of 4 people
		if capacity > 4 {
			return nil, errors.New("maximum room capacity is 4 people")
		}
		room.Capacity = capacity
	}

	// Update description if provided
	if description != "" {
		room.Description = description
	}

	// Update the room in the database
	err = u.roomRepo.UpdateRoom(ctx, room)
	if err != nil {
		return nil, err
	}
	// Handle amenity updates if provided
	if amenities != nil {
		// First, get existing amenities
		existingAmenities, err := u.roomRepo.GetRoomAmenities(ctx, roomID)
		if err != nil {
			return nil, fmt.Errorf("failed to get existing amenities: %w", err)
		}

		// Create a map of existing amenities for quick lookup by name
		existingMap := make(map[string]*entity.RoomAmenity)
		for _, a := range existingAmenities {
			existingMap[a.Name] = a
		}

		// Track amenity names to keep
		amenityNamesToKeep := make(map[string]bool)

		// Process each new/updated amenity
		for _, a := range amenities {
			a.RoomID = roomID
			amenityNamesToKeep[a.Name] = true

			if existing, ok := existingMap[a.Name]; ok {
				// Update if quantity changed
				if existing.Quantity != a.Quantity {
					err := u.roomRepo.UpdateRoomAmenity(ctx, roomID, a.Name, a.Quantity)
					if err != nil {
						return nil, fmt.Errorf("failed to update amenity: %w", err)
					}
				}
			} else {
				// Add new amenity
				err := u.roomRepo.AddRoomAmenity(ctx, a)
				if err != nil {
					return nil, fmt.Errorf("failed to add amenity: %w", err)
				}
			}
		}

		// Remove amenities not in the new set
		for _, existing := range existingAmenities {
			if !amenityNamesToKeep[existing.Name] {
				err := u.roomRepo.RemoveRoomAmenity(ctx, roomID, existing.Name)
				if err != nil {
					return nil, fmt.Errorf("failed to remove amenity: %w", err)
				}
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

// UpdateRoomWithLocation updates a room including building, floor, and room number
func (u *RoomUsecase) UpdateRoomWithLocation(ctx context.Context, roomID int, name string, classificationID, rentalTypeID int, capacity int, description string, buildingID, floorID *int, roomNumber string, amenities []*entity.RoomAmenity) (*entity.Room, error) {
	// Check if room exists
	room, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Update basic fields
	if name != "" {
		room.Name = name
	}

	// Handle classification update
	if classificationID > 0 && classificationID != room.ClassificationID {
		// Map classification ID to name
		var classification string
		switch classificationID {
		case 1:
			classification = "perempuan"
		case 2:
			classification = "laki_laki"
		case 3:
			classification = "VIP"
		case 4:
			classification = "ruang_rapat"
		default:
			return nil, fmt.Errorf("invalid classification ID: %d", classificationID)
		}

		room.ClassificationID = classificationID
		room.Classification = classification
	}

	// Update capacity if provided
	if capacity > 0 {
		// Enforce maximum capacity of 4 people
		if capacity > 4 {
			return nil, errors.New("maximum room capacity is 4 people")
		}
		room.Capacity = capacity
	}

	// Update description if provided
	if description != "" {
		room.Description = description
	}

	// Update building if provided
	if buildingID != nil && *buildingID > 0 {
		// Validate building exists
		_, err := u.roomRepo.GetBuildingByID(ctx, *buildingID)
		if err != nil {
			return nil, fmt.Errorf("invalid building ID: %d", *buildingID)
		}
		room.BuildingID = buildingID
	}

	// Update floor if provided
	if floorID != nil && *floorID > 0 {
		// Validate floor exists and belongs to the building
		floor, err := u.roomRepo.GetFloorByID(ctx, *floorID)
		if err != nil {
			return nil, fmt.Errorf("invalid floor ID: %d", *floorID)
		}

		// If building was also updated, ensure floor belongs to new building
		var targetBuildingID int
		if buildingID != nil && *buildingID > 0 {
			targetBuildingID = *buildingID
		} else if room.BuildingID != nil {
			targetBuildingID = *room.BuildingID
		}

		if floor.BuildingID != targetBuildingID {
			return nil, fmt.Errorf("floor %d does not belong to building %d", *floorID, targetBuildingID)
		}

		room.FloorID = floorID
	}

	// Update room number if provided
	if roomNumber != "" {
		// Check if room number is unique within the floor
		var targetFloorID int
		if floorID != nil && *floorID > 0 {
			targetFloorID = *floorID
		} else if room.FloorID != nil {
			targetFloorID = *room.FloorID
		}

		// Check for existing room with same room number on same floor (excluding current room)
		if targetFloorID > 0 {
			existingRoom, _ := u.roomRepo.GetRoomByFloorAndNumber(ctx, targetFloorID, roomNumber)
			if existingRoom != nil && existingRoom.ID != roomID {
				return nil, fmt.Errorf("room number %s already exists on floor %d", roomNumber, targetFloorID)
			}
		}

		room.RoomNumber = roomNumber
	}

	// Update the room in the database
	err = u.roomRepo.UpdateRoom(ctx, room)
	if err != nil {
		return nil, err
	}

	// Handle amenity updates if provided
	if amenities != nil {
		// First, get existing amenities
		existingAmenities, err := u.roomRepo.GetRoomAmenities(ctx, roomID)
		if err != nil {
			return nil, fmt.Errorf("failed to get existing amenities: %w", err)
		}

		// Create a map of existing amenities for quick lookup by name
		existingMap := make(map[string]*entity.RoomAmenity)
		for _, a := range existingAmenities {
			existingMap[a.Name] = a
		}

		// Track amenity names to keep
		amenityNamesToKeep := make(map[string]bool)

		// Process each new/updated amenity
		for _, a := range amenities {
			a.RoomID = roomID
			amenityNamesToKeep[a.Name] = true

			if existing, ok := existingMap[a.Name]; ok {
				// Update if quantity changed
				if existing.Quantity != a.Quantity {
					err := u.roomRepo.UpdateRoomAmenity(ctx, roomID, a.Name, a.Quantity)
					if err != nil {
						return nil, fmt.Errorf("failed to update amenity: %w", err)
					}
				}
			} else {
				// Add new amenity
				err := u.roomRepo.AddRoomAmenity(ctx, a)
				if err != nil {
					return nil, fmt.Errorf("failed to add amenity: %w", err)
				}
			}
		}

		// Remove amenities not in the new set
		for _, existing := range existingAmenities {
			if !amenityNamesToKeep[existing.Name] {
				err := u.roomRepo.RemoveRoomAmenity(ctx, roomID, existing.Name)
				if err != nil {
					return nil, fmt.Errorf("failed to remove amenity: %w", err)
				}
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
	// First get room details with occupants to check if it can be deleted
	room, err := u.GetRoom(ctx, roomID, true) // use the usecase method to include occupants
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if room has any active occupants
	if len(room.Occupants) > 0 {
		var activeTenants []int
		for _, occupant := range room.Occupants {
			if occupant.Status == "approved" || occupant.Status == "active" {
				activeTenants = append(activeTenants, occupant.TenantID)
			}
		}

		if len(activeTenants) > 0 {
			return fmt.Errorf("cannot delete room: room has %d active tenant(s) (IDs: %v). Please relocate tenants before deleting the room", len(activeTenants), activeTenants)
		}
	}

	// If no active tenants, proceed with deletion
	return u.roomRepo.DeleteRoom(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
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
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Add each amenity individually
	for _, amenity := range amenities {
		amenity.RoomID = roomID
		err := u.roomRepo.AddRoomAmenity(ctx, amenity)
		if err != nil {
			return nil, fmt.Errorf("failed to add amenity: %w", err)
		}
	}

	// Fetch and return the updated amenities
	return u.roomRepo.GetRoomAmenities(ctx, roomID)
}

// GetRoomAmenities retrieves all amenities for a room
func (u *RoomUsecase) GetRoomAmenities(ctx context.Context, roomID int) ([]*entity.RoomAmenity, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	// Check if room exists
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return u.roomRepo.GetRoomAmenities(ctx, roomID)
}

// UpdateRoomAmenity updates the quantity of an amenity for a room
func (u *RoomUsecase) UpdateRoomAmenity(ctx context.Context, roomID int, amenityName string, quantity int) (*entity.RoomAmenity, error) {
	// Validate inputs
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if amenityName == "" {
		return nil, errors.New("amenity name cannot be empty")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}

	// Check if room exists
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Update the amenity
	err = u.roomRepo.UpdateRoomAmenity(ctx, roomID, amenityName, quantity)
	if err != nil {
		return nil, err
	}

	// Fetch the updated amenities to get the specific one we just updated
	amenities, err := u.roomRepo.GetRoomAmenities(ctx, roomID)
	if err != nil {
		return nil, err
	}

	// Find and return the updated amenity
	for _, amenity := range amenities {
		if amenity.Name == amenityName {
			return amenity, nil
		}
	}

	return nil, errors.New("amenity not found after update")
}

// RemoveRoomAmenity removes an amenity from a room
func (u *RoomUsecase) RemoveRoomAmenity(ctx context.Context, roomID int, amenityName string) error {
	// Validate inputs
	if roomID <= 0 {
		return errors.New("invalid room ID")
	}
	if amenityName == "" {
		return errors.New("amenity name cannot be empty")
	}

	// Check if room exists
	_, err := u.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return err
	}

	return u.roomRepo.RemoveRoomAmenity(ctx, roomID, amenityName)
}

// GetRoomsByStudentType retrieves rooms suitable for a specific student type
func (u *RoomUsecase) GetRoomsByStudentType(ctx context.Context, tenantType string, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	// Map tenant type to appropriate room classification
	var classification string
	switch tenantType {
	case "mahasiswa":
		// We need gender for students - can't determine from just tenant type
		return nil, 0, errors.New("must specify gender for student rooms")
	case "non_mahasiswa":
		classification = "VIP" // Non-students get VIP rooms
	default:
		return nil, 0, errors.New("invalid tenant type")
	}

	// Use the standard GetRooms method with the determined classification
	return u.roomRepo.GetRooms(ctx, classification, rentalType, page, limit)
}

// GetRoomRates retrieves available room rates
func (u *RoomUsecase) GetRoomRates(ctx context.Context, classificationID, rentalTypeID int) ([]*entity.RoomRate, error) {
	return u.roomRepo.GetRoomRates(ctx, classificationID, rentalTypeID)
}

// IsRoomAvailableForCapacity checks if room has available capacity for the requested dates
func (u *RoomUsecase) IsRoomAvailableForCapacity(ctx context.Context, roomID int, checkIn, checkOut time.Time) (bool, int, error) {
	// Get room details to check capacity
	room, err := u.GetRoom(ctx, roomID, false)
	if err != nil {
		return false, 0, fmt.Errorf("failed to get room: %w", err)
	}

	// Get the booking repository from the context or another way
	bookingRepo := u.getBookingRepository()
	if bookingRepo == nil {
		return false, 0, errors.New("booking repository not available")
	}

	// Count active bookings for this room in the date range
	activeBookings, err := bookingRepo.CountActiveBookingsForRoom(ctx, roomID, checkIn, checkOut)
	if err != nil {
		return false, 0, fmt.Errorf("failed to count active bookings: %w", err)
	}

	// Check if there's still capacity available
	availableSlots := room.Capacity - activeBookings

	return availableSlots > 0, availableSlots, nil
}

// getBookingRepository returns the booking repository instance
func (u *RoomUsecase) getBookingRepository() *bookingRepo.BookingRepository {
	return u.bookingRepo // Now this works because the field exists
}

// GetRoomStats retrieves room statistics
func (u *RoomUsecase) GetRoomStats(ctx context.Context) (*entity.RoomStats, error) {
	stats, err := u.roomRepo.GetRoomStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get room stats: %w", err)
	}

	return stats, nil
}

// ============================================================================
// ROOM IMAGE METHODS
// ============================================================================

// GetRoomImages retrieves all images for a room
func (u *RoomUsecase) GetRoomImages(ctx context.Context, roomID int) ([]*entity.RoomImage, error) {
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}

	// Verify room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	images, err := u.roomRepo.GetRoomImages(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room images: %w", err)
	}

	return images, nil
}

// GetRoomImage retrieves a single room image with binary data
func (u *RoomUsecase) GetRoomImage(ctx context.Context, imageID int) (*entity.RoomImage, error) {
	if imageID <= 0 {
		return nil, errors.New("invalid image ID")
	}

	image, err := u.roomRepo.GetRoomImageByID(ctx, imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room image: %w", err)
	}

	return image, nil
}

// AddRoomImage adds a new image to a room
func (u *RoomUsecase) AddRoomImage(ctx context.Context, roomID int, imageData []byte, imageName, contentType string, isPrimary bool) (*entity.RoomImage, error) {
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if len(imageData) == 0 {
		return nil, errors.New("image data is required")
	}
	if imageName == "" {
		return nil, errors.New("image name is required")
	}
	if contentType == "" {
		return nil, errors.New("content type is required")
	}

	// Validate content type
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/jpg" {
		return nil, errors.New("only JPEG and PNG images are supported")
	}

	// Validate file size (max 5MB)
	const maxFileSize = 5 * 1024 * 1024 // 5MB
	if len(imageData) > maxFileSize {
		return nil, errors.New("image file size must be less than 5MB")
	}

	// Verify room exists
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Create image entity
	image := &entity.RoomImage{
		RoomID:      roomID,
		ImageData:   imageData,
		ImageName:   imageName,
		ContentType: contentType,
		FileSize:    len(imageData),
		IsPrimary:   isPrimary,
	}

	// Add the image
	err = u.roomRepo.AddRoomImage(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("failed to add room image: %w", err)
	}

	// Return the created image (without binary data for response)
	createdImage := &entity.RoomImage{
		ImageID:     image.ImageID,
		RoomID:      image.RoomID,
		ImageName:   image.ImageName,
		ContentType: image.ContentType,
		FileSize:    image.FileSize,
		IsPrimary:   image.IsPrimary,
		UploadedAt:  image.UploadedAt,
	}

	return createdImage, nil
}

// DeleteRoomImage deletes a room image
func (u *RoomUsecase) DeleteRoomImage(ctx context.Context, imageID int) error {
	if imageID <= 0 {
		return errors.New("invalid image ID")
	}

	// Verify image exists
	_, err := u.roomRepo.GetRoomImageByID(ctx, imageID)
	if err != nil {
		return fmt.Errorf("room image not found: %w", err)
	}

	err = u.roomRepo.DeleteRoomImage(ctx, imageID)
	if err != nil {
		return fmt.Errorf("failed to delete room image: %w", err)
	}

	return nil
}

// SetPrimaryRoomImage sets an image as the primary image for a room
func (u *RoomUsecase) SetPrimaryRoomImage(ctx context.Context, imageID int) error {
	if imageID <= 0 {
		return errors.New("invalid image ID")
	}

	// Verify image exists
	_, err := u.roomRepo.GetRoomImageByID(ctx, imageID)
	if err != nil {
		return fmt.Errorf("room image not found: %w", err)
	}

	err = u.roomRepo.SetPrimaryRoomImage(ctx, imageID)
	if err != nil {
		return fmt.Errorf("failed to set primary room image: %w", err)
	}

	return nil
}

// ============================================================================
// DYNAMIC RATE SYSTEM USECASE METHODS - New Implementation
// ============================================================================

// GetDynamicRate calculates rate based on tenant type, room classification, and rental type
func (u *RoomUsecase) GetDynamicRate(ctx context.Context, tenantID, roomID, rentalTypeID int) (*entity.DynamicRateResponse, error) {
	if tenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if rentalTypeID <= 0 {
		return nil, errors.New("invalid rental type ID")
	}

	// Get dynamic rate from repository using the new method
	dynamicRate, err := u.roomRepo.GetDynamicRateByTenantAndRoom(ctx, tenantID, roomID, rentalTypeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get dynamic rate: %w", err)
	}

	return dynamicRate, nil
}

// GetAvailableRatesForTenant gets all available rates for a tenant using dynamic calculation
func (u *RoomUsecase) GetAvailableRatesForTenant(ctx context.Context, tenantID int) ([]*entity.DynamicRateResponse, error) {
	if tenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}

	rates, err := u.roomRepo.GetAvailableRatesForTenantDynamic(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get available rates: %w", err)
	}

	return rates, nil
}

// CalculateBookingCost calculates total booking cost with detailed breakdown
func (u *RoomUsecase) CalculateBookingCost(ctx context.Context, tenantID, roomID, rentalTypeID int, checkIn, checkOut time.Time) (*entity.BookingCostCalculation, error) {
	if tenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}
	if roomID <= 0 {
		return nil, errors.New("invalid room ID")
	}
	if rentalTypeID <= 0 {
		return nil, errors.New("invalid rental type ID")
	}
	if checkOut.Before(checkIn) || checkOut.Equal(checkIn) {
		return nil, errors.New("check-out date must be after check-in date")
	}

	// Validate that the room exists and has available capacity for the booking period
	_, err := u.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	// Check if room has available capacity for the requested dates
	isAvailable, err := u.roomRepo.IsRoomAvailableForBooking(ctx, roomID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("failed to check room availability: %w", err)
	}
	if !isAvailable {
		return nil, errors.New("room is not available for the requested dates (capacity fully booked)")
	}

	// Calculate booking cost
	calculation, err := u.roomRepo.CalculateBookingCost(ctx, tenantID, roomID, rentalTypeID, checkIn, checkOut)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate booking cost: %w", err)
	}

	return calculation, nil
}

// ============================================================================
// BUILDING MANAGEMENT METHODS
// ============================================================================

// GetBuildings retrieves all buildings with optional filters
func (u *RoomUsecase) GetBuildings(ctx context.Context, genderType string, isActive *bool, page, limit int) ([]*entity.Building, int, error) {
	filter := &entity.BuildingFilter{}
	if genderType != "" {
		filter.GenderType = genderType
	}
	if isActive != nil {
		filter.IsActive = isActive
	}

	buildings, err := u.roomRepo.GetBuildings(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get buildings: %w", err)
	}

	total := len(buildings)

	// Apply pagination
	start := (page - 1) * limit
	end := start + limit
	if start > total {
		return []*entity.Building{}, total, nil
	}
	if end > total {
		end = total
	}

	return buildings[start:end], total, nil
}

// GetBuildingByID retrieves a building by ID
func (u *RoomUsecase) GetBuildingByID(ctx context.Context, id int) (*entity.Building, error) {
	if id <= 0 {
		return nil, errors.New("invalid building ID")
	}

	building, err := u.roomRepo.GetBuildingByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get building: %w", err)
	}

	return building, nil
}

// CreateBuilding creates a new building
func (u *RoomUsecase) CreateBuilding(ctx context.Context, building *entity.Building) (*entity.Building, error) {
	// Validate building data
	if building.Code == "" {
		return nil, errors.New("building code is required")
	}
	if building.Name == "" {
		return nil, errors.New("building name is required")
	}
	if building.GenderType == "" {
		return nil, errors.New("gender type is required")
	}
	if building.TotalFloors < 1 || building.TotalFloors > 10 {
		return nil, errors.New("total floors must be between 1 and 10")
	}

	// Set defaults
	building.IsActive = true

	createdBuilding, err := u.roomRepo.CreateBuilding(ctx, building)
	if err != nil {
		return nil, fmt.Errorf("failed to create building: %w", err)
	}

	return createdBuilding, nil
}

// UpdateBuilding updates an existing building
func (u *RoomUsecase) UpdateBuilding(ctx context.Context, building *entity.Building) (*entity.Building, error) {
	// Validate building data
	if building.ID <= 0 {
		return nil, errors.New("invalid building ID")
	}
	if building.Code == "" {
		return nil, errors.New("building code is required")
	}
	if building.Name == "" {
		return nil, errors.New("building name is required")
	}
	if building.GenderType == "" {
		return nil, errors.New("gender type is required")
	}
	if building.TotalFloors < 1 || building.TotalFloors > 10 {
		return nil, errors.New("total floors must be between 1 and 10")
	}

	// Check if building exists
	_, err := u.roomRepo.GetBuildingByID(ctx, building.ID)
	if err != nil {
		return nil, fmt.Errorf("building not found: %w", err)
	}

	updatedBuilding, err := u.roomRepo.UpdateBuilding(ctx, building)
	if err != nil {
		return nil, fmt.Errorf("failed to update building: %w", err)
	}

	return updatedBuilding, nil
}

// DeleteBuilding deletes a building
func (u *RoomUsecase) DeleteBuilding(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid building ID")
	}

	// Check if building exists
	_, err := u.roomRepo.GetBuildingByID(ctx, id)
	if err != nil {
		return fmt.Errorf("building not found: %w", err)
	}

	err = u.roomRepo.DeleteBuilding(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete building: %w", err)
	}

	return nil
}

// GetBuildingStats retrieves building statistics
func (u *RoomUsecase) GetBuildingStats(ctx context.Context, buildingID *int) ([]*entity.BuildingStats, error) {
	stats, err := u.roomRepo.GetBuildingStats(ctx, buildingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get building stats: %w", err)
	}

	return stats, nil
}

// ============================================================================
// FLOOR MANAGEMENT METHODS
// ============================================================================

// GetFloorsByBuilding retrieves floors for a specific building
func (u *RoomUsecase) GetFloorsByBuilding(ctx context.Context, buildingID int, isAvailable *bool) ([]*entity.BuildingFloor, error) {
	if buildingID <= 0 {
		return nil, errors.New("invalid building ID")
	}

	// Check if building exists
	_, err := u.roomRepo.GetBuildingByID(ctx, buildingID)
	if err != nil {
		return nil, fmt.Errorf("building not found: %w", err)
	}

	floors, err := u.roomRepo.GetFloorsByBuilding(ctx, buildingID, isAvailable)
	if err != nil {
		return nil, fmt.Errorf("failed to get floors: %w", err)
	}

	return floors, nil
}

// GetFloorByID retrieves a floor by ID
func (u *RoomUsecase) GetFloorByID(ctx context.Context, id int) (*entity.BuildingFloor, error) {
	if id <= 0 {
		return nil, errors.New("invalid floor ID")
	}

	floor, err := u.roomRepo.GetFloorByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get floor: %w", err)
	}

	return floor, nil
}

// CreateFloor creates a new floor
func (u *RoomUsecase) CreateFloor(ctx context.Context, floor *entity.BuildingFloor) (*entity.BuildingFloor, error) {
	// Validate floor data
	if floor.BuildingID <= 0 {
		return nil, errors.New("invalid building ID")
	}
	if floor.FloorNumber < 1 || floor.FloorNumber > 10 {
		return nil, errors.New("floor number must be between 1 and 10")
	}

	// Check if building exists
	building, err := u.roomRepo.GetBuildingByID(ctx, floor.BuildingID)
	if err != nil {
		return nil, fmt.Errorf("building not found: %w", err)
	}

	// Check if floor number doesn't exceed building's total floors
	if floor.FloorNumber > building.TotalFloors {
		return nil, fmt.Errorf("floor number (%d) cannot exceed building's total floors (%d)", floor.FloorNumber, building.TotalFloors)
	}

	// Set defaults
	if !floor.FloorName.Valid || floor.FloorName.String == "" {
		floor.FloorName = sql.NullString{
			String: fmt.Sprintf("Lantai %d", floor.FloorNumber),
			Valid:  true,
		}
	}
	floor.IsAvailable = true
	floor.TotalRooms = 0

	createdFloor, err := u.roomRepo.CreateFloor(ctx, floor)
	if err != nil {
		return nil, fmt.Errorf("failed to create floor: %w", err)
	}

	return createdFloor, nil
}

// UpdateFloor updates an existing floor
func (u *RoomUsecase) UpdateFloor(ctx context.Context, floor *entity.BuildingFloor) (*entity.BuildingFloor, error) {
	// Validate floor data
	if floor.ID <= 0 {
		return nil, errors.New("invalid floor ID")
	}
	if floor.FloorNumber < 1 || floor.FloorNumber > 10 {
		return nil, errors.New("floor number must be between 1 and 10")
	}

	// Check if floor exists
	existingFloor, err := u.roomRepo.GetFloorByID(ctx, floor.ID)
	if err != nil {
		return nil, fmt.Errorf("floor not found: %w", err)
	}

	// Check if building exists
	building, err := u.roomRepo.GetBuildingByID(ctx, existingFloor.BuildingID)
	if err != nil {
		return nil, fmt.Errorf("building not found: %w", err)
	}

	// Check if floor number doesn't exceed building's total floors
	if floor.FloorNumber > building.TotalFloors {
		return nil, fmt.Errorf("floor number (%d) cannot exceed building's total floors (%d)", floor.FloorNumber, building.TotalFloors)
	}

	// Preserve building ID from existing floor
	floor.BuildingID = existingFloor.BuildingID

	updatedFloor, err := u.roomRepo.UpdateFloor(ctx, floor)
	if err != nil {
		return nil, fmt.Errorf("failed to update floor: %w", err)
	}

	return updatedFloor, nil
}

// DeleteFloor deletes a floor
func (u *RoomUsecase) DeleteFloor(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid floor ID")
	}

	// Check if floor exists
	_, err := u.roomRepo.GetFloorByID(ctx, id)
	if err != nil {
		return fmt.Errorf("floor not found: %w", err)
	}

	err = u.roomRepo.DeleteFloor(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete floor: %w", err)
	}

	return nil
}

// GetFloorStats retrieves floor statistics
func (u *RoomUsecase) GetFloorStats(ctx context.Context, floorID *int, buildingID *int) ([]*entity.FloorStats, error) {
	stats, err := u.roomRepo.GetFloorStats(ctx, floorID, buildingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get floor stats: %w", err)
	}

	return stats, nil
}

// ============================================================================
// ENHANCED ROOM SEARCH METHODS
// ============================================================================

// SearchRooms performs advanced room search with building/floor filtering
func (u *RoomUsecase) SearchRooms(ctx context.Context, filter *entity.RoomSearchFilter, page, limit int, sortBy, sortOrder string) ([]*entity.Room, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	rooms, total, err := u.roomRepo.SearchRooms(ctx, filter, page, limit, sortBy, sortOrder)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search rooms: %w", err)
	}

	return rooms, total, nil
}

// GetRoomsByBuilding retrieves rooms for a specific building
func (u *RoomUsecase) GetRoomsByBuilding(ctx context.Context, buildingID int, classification string, isAvailable *bool, page, limit int) ([]*entity.Room, int, error) {
	if buildingID <= 0 {
		return nil, 0, errors.New("invalid building ID")
	}

	// Check if building exists
	_, err := u.roomRepo.GetBuildingByID(ctx, buildingID)
	if err != nil {
		return nil, 0, fmt.Errorf("building not found: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	rooms, total, err := u.roomRepo.GetRoomsByBuilding(ctx, buildingID, classification, isAvailable, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get rooms by building: %w", err)
	}

	return rooms, total, nil
}

// GetRoomsByFloor retrieves rooms for a specific floor
func (u *RoomUsecase) GetRoomsByFloor(ctx context.Context, floorID int, classification string, isAvailable *bool, page, limit int) ([]*entity.Room, int, error) {
	if floorID <= 0 {
		return nil, 0, errors.New("invalid floor ID")
	}

	// Check if floor exists
	_, err := u.roomRepo.GetFloorByID(ctx, floorID)
	if err != nil {
		return nil, 0, fmt.Errorf("floor not found: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	rooms, total, err := u.roomRepo.GetRoomsByFloor(ctx, floorID, classification, isAvailable, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get rooms by floor: %w", err)
	}

	return rooms, total, nil
}
