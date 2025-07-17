package room

import (
	"context"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

type RoomService struct {
	roomUsecase roomUsecase.RoomUsecase
}

// NewRoomService creates a new room service instance
func NewRoomService(roomUsecase roomUsecase.RoomUsecase) *RoomService {
	return &RoomService{
		roomUsecase: roomUsecase,
	}
}

// ============================================================================
// ROOM MANAGEMENT METHODS
// ============================================================================

// GetRooms retrieves rooms with pagination and filters
func (s *RoomService) GetRooms(ctx context.Context, params *entity.RoomQueryParams) ([]*entity.Room, int, error) {
	return s.roomUsecase.GetRooms(ctx, params)
}

// GetRoom retrieves a room by ID
func (s *RoomService) GetRoom(ctx context.Context, id int, includeOccupants bool) (*entity.Room, error) {
	return s.roomUsecase.GetRoom(ctx, id, includeOccupants)
}

// GetRoomsByGender retrieves rooms filtered by gender
func (s *RoomService) GetRoomsByGender(ctx context.Context, gender, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	return s.roomUsecase.GetRoomsByGender(ctx, gender, classification, rentalType, page, limit)
}

// CreateRoom creates a new room
func (s *RoomService) CreateRoom(ctx context.Context, name string, classificationID, rentalTypeID int, capacity int, description string, buildingID, floorID int, roomNumber string, amenities []*entity.RoomAmenity, images []*entity.RoomImage) (*entity.Room, error) {
	return s.roomUsecase.CreateRoom(ctx, name, classificationID, rentalTypeID, capacity, description, buildingID, floorID, roomNumber, amenities, images)
}

// UpdateRoom updates an existing room
func (s *RoomService) UpdateRoom(ctx context.Context, roomID int, name string, classificationID, rentalTypeID int, capacity int, description string, amenities []*entity.RoomAmenity) (*entity.Room, error) {
	return s.roomUsecase.UpdateRoom(ctx, roomID, name, classificationID, rentalTypeID, capacity, description, amenities)
}

// DeleteRoom deletes a room
func (s *RoomService) DeleteRoom(ctx context.Context, roomID int) error {
	return s.roomUsecase.DeleteRoom(ctx, roomID)
}

// GetRoomsByStudentType retrieves rooms by student type
func (s *RoomService) GetRoomsByStudentType(ctx context.Context, tenantType string, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	return s.roomUsecase.GetRoomsByStudentType(ctx, tenantType, rentalType, page, limit)
}

// ValidateRoomGenderMatch validates if a room matches the gender requirement
func (s *RoomService) ValidateRoomGenderMatch(ctx context.Context, roomID int, gender string) error {
	return s.roomUsecase.ValidateRoomGenderMatch(ctx, roomID, gender)
}

// GetRoomStats retrieves room statistics
func (s *RoomService) GetRoomStats(ctx context.Context) (*entity.RoomStats, error) {
	return s.roomUsecase.GetRoomStats(ctx)
}

// ============================================================================
// BUILDING MANAGEMENT METHODS
// ============================================================================

// GetBuildings retrieves all buildings with optional filters
func (s *RoomService) GetBuildings(ctx context.Context, genderType string, isActive *bool, page, limit int) ([]*entity.Building, int, error) {
	return s.roomUsecase.GetBuildings(ctx, genderType, isActive, page, limit)
}

// GetBuildingByID retrieves a building by ID
func (s *RoomService) GetBuildingByID(ctx context.Context, id int) (*entity.Building, error) {
	return s.roomUsecase.GetBuildingByID(ctx, id)
}

// CreateBuilding creates a new building
func (s *RoomService) CreateBuilding(ctx context.Context, building *entity.Building) (*entity.Building, error) {
	return s.roomUsecase.CreateBuilding(ctx, building)
}

// UpdateBuilding updates an existing building
func (s *RoomService) UpdateBuilding(ctx context.Context, building *entity.Building) (*entity.Building, error) {
	return s.roomUsecase.UpdateBuilding(ctx, building)
}

// DeleteBuilding deletes a building
func (s *RoomService) DeleteBuilding(ctx context.Context, id int) error {
	return s.roomUsecase.DeleteBuilding(ctx, id)
}

// GetBuildingStats retrieves building statistics
func (s *RoomService) GetBuildingStats(ctx context.Context, buildingID *int) ([]*entity.BuildingStats, error) {
	return s.roomUsecase.GetBuildingStats(ctx, buildingID)
}

// ============================================================================
// FLOOR MANAGEMENT METHODS
// ============================================================================

// GetFloorsByBuilding retrieves floors for a specific building
func (s *RoomService) GetFloorsByBuilding(ctx context.Context, buildingID int, isAvailable *bool) ([]*entity.BuildingFloor, error) {
	return s.roomUsecase.GetFloorsByBuilding(ctx, buildingID, isAvailable)
}

// GetFloorByID retrieves a floor by ID
func (s *RoomService) GetFloorByID(ctx context.Context, id int) (*entity.BuildingFloor, error) {
	return s.roomUsecase.GetFloorByID(ctx, id)
}

// CreateFloor creates a new floor
func (s *RoomService) CreateFloor(ctx context.Context, floor *entity.BuildingFloor) (*entity.BuildingFloor, error) {
	return s.roomUsecase.CreateFloor(ctx, floor)
}

// UpdateFloor updates an existing floor
func (s *RoomService) UpdateFloor(ctx context.Context, floor *entity.BuildingFloor) (*entity.BuildingFloor, error) {
	return s.roomUsecase.UpdateFloor(ctx, floor)
}

// DeleteFloor deletes a floor
func (s *RoomService) DeleteFloor(ctx context.Context, id int) error {
	return s.roomUsecase.DeleteFloor(ctx, id)
}

// GetFloorStats retrieves floor statistics
func (s *RoomService) GetFloorStats(ctx context.Context, floorID *int, buildingID *int) ([]*entity.FloorStats, error) {
	return s.roomUsecase.GetFloorStats(ctx, floorID, buildingID)
}

// ============================================================================
// ENHANCED SEARCH METHODS
// ============================================================================

// SearchRooms performs advanced room search with building/floor filtering
func (s *RoomService) SearchRooms(ctx context.Context, filter *entity.RoomSearchFilter, page, limit int, sortBy, sortOrder string) ([]*entity.Room, int, error) {
	return s.roomUsecase.SearchRooms(ctx, filter, page, limit, sortBy, sortOrder)
}

// GetRoomsByBuilding retrieves rooms for a specific building
func (s *RoomService) GetRoomsByBuilding(ctx context.Context, buildingID int, classification string, isAvailable *bool, page, limit int) ([]*entity.Room, int, error) {
	return s.roomUsecase.GetRoomsByBuilding(ctx, buildingID, classification, isAvailable, page, limit)
}

// GetRoomsByFloor retrieves rooms for a specific floor
func (s *RoomService) GetRoomsByFloor(ctx context.Context, floorID int, classification string, isAvailable *bool, page, limit int) ([]*entity.Room, int, error) {
	return s.roomUsecase.GetRoomsByFloor(ctx, floorID, classification, isAvailable, page, limit)
}

// ============================================================================
// ROOM AVAILABILITY AND AMENITY METHODS
// ============================================================================

// GetRoomAvailability retrieves room availability
func (s *RoomService) GetRoomAvailability(ctx context.Context, roomID int, startDate, endDate time.Time) ([]*entity.RoomAvailability, error) {
	return s.roomUsecase.GetRoomAvailability(ctx, roomID, startDate, endDate)
}

// UpdateRoomAvailability updates room availability
func (s *RoomService) UpdateRoomAvailability(ctx context.Context, roomID int, date time.Time, isAvailable bool) (*entity.RoomAvailability, error) {
	return s.roomUsecase.UpdateRoomAvailability(ctx, roomID, date, isAvailable)
}

// IsRoomAvailable checks if a room is available
func (s *RoomService) IsRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) (bool, error) {
	return s.roomUsecase.IsRoomAvailable(ctx, roomID, startDate, endDate)
}

// IsRoomAvailableForCapacity checks if a room is available for specific capacity
func (s *RoomService) IsRoomAvailableForCapacity(ctx context.Context, roomID int, checkIn, checkOut time.Time) (bool, int, error) {
	return s.roomUsecase.IsRoomAvailableForCapacity(ctx, roomID, checkIn, checkOut)
}

// MarkRoomUnavailable marks a room as unavailable
func (s *RoomService) MarkRoomUnavailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	return s.roomUsecase.MarkRoomUnavailable(ctx, roomID, startDate, endDate)
}

// MarkRoomAvailable marks a room as available
func (s *RoomService) MarkRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	return s.roomUsecase.MarkRoomAvailable(ctx, roomID, startDate, endDate)
}

// AddRoomAmenities adds amenities to a room
func (s *RoomService) AddRoomAmenities(ctx context.Context, roomID int, amenities []*entity.RoomAmenity) ([]*entity.RoomAmenity, error) {
	return s.roomUsecase.AddRoomAmenities(ctx, roomID, amenities)
}

// GetRoomAmenities retrieves room amenities
func (s *RoomService) GetRoomAmenities(ctx context.Context, roomID int) ([]*entity.RoomAmenity, error) {
	return s.roomUsecase.GetRoomAmenities(ctx, roomID)
}

// UpdateRoomAmenity updates a room amenity
func (s *RoomService) UpdateRoomAmenity(ctx context.Context, roomID int, amenityName string, quantity int) (*entity.RoomAmenity, error) {
	return s.roomUsecase.UpdateRoomAmenity(ctx, roomID, amenityName, quantity)
}

// RemoveRoomAmenity removes a room amenity
func (s *RoomService) RemoveRoomAmenity(ctx context.Context, roomID int, amenityName string) error {
	return s.roomUsecase.RemoveRoomAmenity(ctx, roomID, amenityName)
}

// GetRoomRates retrieves room rates
func (s *RoomService) GetRoomRates(ctx context.Context, classificationID, rentalTypeID int) ([]*entity.RoomRate, error) {
	return s.roomUsecase.GetRoomRates(ctx, classificationID, rentalTypeID)
}

// ============================================================================
// HELPER METHODS
// ============================================================================

// ValidateRoomAvailability checks if a room is available for booking
func (s *RoomService) ValidateRoomAvailability(ctx context.Context, roomID int, startDate, endDate string) (bool, error) {
	room, err := s.roomUsecase.GetRoom(ctx, roomID, false)
	if err != nil {
		return false, fmt.Errorf("failed to get room: %w", err)
	}

	if !room.IsAvailable {
		return false, fmt.Errorf("room %s is not available", room.FullRoomCode)
	}

	// Additional availability checks can be added here
	// e.g., checking for existing bookings, maintenance schedules, etc.

	return true, nil
}

// GetRoomHierarchy retrieves the full hierarchy (building -> floor -> room) for a room
func (s *RoomService) GetRoomHierarchy(ctx context.Context, roomID int) (map[string]interface{}, error) {
	room, err := s.roomUsecase.GetRoom(ctx, roomID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	hierarchy := map[string]interface{}{
		"room": room,
	}

	if room.FloorID != nil {
		floor, err := s.roomUsecase.GetFloorByID(ctx, *room.FloorID)
		if err == nil {
			hierarchy["floor"] = floor

			if floor.BuildingID > 0 {
				building, err := s.roomUsecase.GetBuildingByID(ctx, floor.BuildingID)
				if err == nil {
					hierarchy["building"] = building
				}
			}
		}
	}

	return hierarchy, nil
}
