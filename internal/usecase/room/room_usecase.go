package usecase

import (
	"context"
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
func (u *RoomUsecase) CreateRoom(ctx context.Context, name string, classificationID, rentalTypeID int, capacity int, description string, amenities []*entity.RoomAmenity, images []*entity.RoomImage) (*entity.Room, error) {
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

	// Get the rate based on classification and rental type IDs
	rates, err := u.roomRepo.GetRoomRates(ctx, classificationID, rentalTypeID)
	if err != nil || len(rates) == 0 {
		return nil, fmt.Errorf("failed to determine room rate: %w", err)
	}

	// Use the first rate found
	rateInfo := rates[0]
	room := &entity.Room{
		Name:             name,
		ClassificationID: classificationID,
		Classification:   classification,
		RentalTypeID:     rentalTypeID,
		RentalType:       rentalType,
		RateID:           rateInfo.RateID,
		Rate:             rateInfo.Rate,
		Capacity:         capacity,
		Description:      description,
		Amenities:        amenities, // Add amenities to room
		Images:           images,    // Add images to room
	}
	// Create the room with amenities and images
	err = u.roomRepo.CreateRoom(ctx, room)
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

	// Track if we need to update the rate
	var rateNeedsUpdate bool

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

		// Don't allow monthly rental for meeting rooms
		if classification == "ruang_rapat" && room.RentalType == "bulanan" {
			return nil, errors.New("meeting rooms are only available for daily rental")
		}

		room.ClassificationID = classificationID
		room.Classification = classification
		rateNeedsUpdate = true
	}

	// Handle rental type update
	if rentalTypeID > 0 && rentalTypeID != room.RentalTypeID {
		// Map rental type ID to name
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
		if (room.Classification == "ruang_rapat" ||
			(classificationID == 4)) && rentalType == "bulanan" {
			return nil, errors.New("meeting rooms are only available for daily rental")
		}

		room.RentalTypeID = rentalTypeID
		room.RentalType = rentalType
		rateNeedsUpdate = true
	}

	// Update the rate if classification or rental type changed
	if rateNeedsUpdate {
		// Get new rates
		rates, err := u.roomRepo.GetRoomRates(ctx, room.ClassificationID, room.RentalTypeID)
		if err != nil || len(rates) == 0 {
			return nil, fmt.Errorf("failed to determine room rate: %w", err)
		}

		// Use the first rate found
		rateInfo := rates[0]
		room.Rate = rateInfo.Rate
		room.RateID = rateInfo.RateID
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
