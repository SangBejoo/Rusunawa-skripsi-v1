package room

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

// Handler interface defines methods for the room handler
type Handler interface {
	base.RoomServiceServer
	RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error
}

// roomHandler implements the Handler interface
type roomHandler struct {
	base.UnimplementedRoomServiceServer
	roomUsecase roomUsecase.RoomUsecase
}

// NewRoomHandler creates a new roomHandler instance
func NewRoomHandler(roomUsecase roomUsecase.RoomUsecase) Handler {
	return &roomHandler{
		roomUsecase: roomUsecase,
	}
}

// RegisterHTTPHandlers registers the room handler with a gRPC-Gateway mux
func (h *roomHandler) RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error {
	return base.RegisterRoomServiceHandlerServer(ctx, mux, h)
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
