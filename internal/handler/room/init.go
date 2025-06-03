package room

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
)

// roomHandler implements the RoomService
type roomHandler struct {
	base.UnimplementedRoomServiceServer
	roomUsecase *roomUsecase.RoomUsecase
}

// NewRoomHandler creates a new roomHandler instance
func NewRoomHandler(roomUsecase *roomUsecase.RoomUsecase) *roomHandler {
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
