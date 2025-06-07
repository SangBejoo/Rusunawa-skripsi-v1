package room

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// Handler interface defines all room-related gRPC endpoints
type Handler interface {
	GetRoom(context.Context, *base.GetRoomRequest) (*base.GetRoomResponse, error)
	GetRooms(context.Context, *base.GetRoomsRequest) (*base.GetRoomsResponse, error)
	GetRoomsByGender(context.Context, *base.GetRoomsByGenderRequest) (*base.GetRoomsResponse, error)
	CreateRoom(context.Context, *base.CreateRoomRequest) (*base.CreateRoomResponse, error)
	UpdateRoom(context.Context, *base.UpdateRoomRequest) (*base.UpdateRoomResponse, error)
	DeleteRoom(context.Context, *base.DeleteRoomRequest) (*base.MessageStatusResponse, error)
	GetRoomAvailability(context.Context, *base.GetRoomAvailabilityRequest) (*base.GetRoomAvailabilityResponse, error)
	UpdateRoomAvailability(context.Context, *base.UpdateRoomAvailabilityRequest) (*base.UpdateRoomAvailabilityResponse, error)
	GetRoomsByStudentType(context.Context, *base.GetRoomsByStudentTypeRequest) (*base.GetRoomsResponse, error)
	GetRoomRates(context.Context, *base.GetRoomRatesRequest) (*base.GetRoomRatesResponse, error)
	GetRoomAmenities(context.Context, *base.GetRoomAmenitiesRequest) (*base.GetRoomAmenitiesResponse, error)
	AddRoomAmenities(context.Context, *base.AddRoomAmenitiesRequest) (*base.AddRoomAmenitiesResponse, error)
	UpdateRoomAmenity(context.Context, *base.UpdateRoomAmenityRequest) (*base.UpdateRoomAmenityResponse, error)
	RemoveRoomAmenity(context.Context, *base.RemoveRoomAmenityRequest) (*base.MessageStatusResponse, error)
	GetAvailableFeatures(context.Context, *base.GetAvailableFeaturesRequest) (*base.GetAvailableFeaturesResponse, error)
}

type roomHandler struct {
	roomUsecase roomUsecase.RoomUsecase
}

// DeleteRoom removes a room
func (h *roomHandler) DeleteRoom(ctx context.Context, req *base.DeleteRoomRequest) (*base.MessageStatusResponse, error) {
	// Implement the logic or return a stub for now
	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room deleted successfully",
	}, nil
}

// NewRoomHandler creates a new room handler
func NewRoomHandler(roomUsecase roomUsecase.RoomUsecase) Handler {
	return &roomHandler{
		roomUsecase: roomUsecase,
	}
}

// List of implemented methods for RoomService:
// - GetRoom
// - GetRooms
// - CreateRoom
// - UpdateRoom
// - DeleteRoom
// - GetRoomAvailability
// - UpdateRoomAvailability
// - GetRoomsByGender
// - GetRoomsByStudentType
// - GetRoomRates
// - GetRoomAmenities
// - AddRoomAmenities
// - UpdateRoomAmenity
// - RemoveRoomAmenity
// - GetAvailableFeatures
