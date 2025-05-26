package booking // Make sure package name is 'booking' and not 'bookinghandler'

import (
	"context"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/booking"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BookingHandler implements the BookingService gRPC interface
type BookingHandler struct {
	bookingUsecase *bookingUsecase.BookingUsecase
	base.UnimplementedBookingServiceServer
}

// NewBookingHandler creates a new bookingHandler instance
func NewBookingHandler(bookingUsecase *bookingUsecase.BookingUsecase) *BookingHandler {
	return &BookingHandler{
		bookingUsecase: bookingUsecase,
	}
}

// CreateBooking implements the CreateBooking RPC method
func (h *BookingHandler) CreateBooking(ctx context.Context, req *base.CreateBookingRequest) (*base.CreateBookingResponse, error) {
	// Parse timestamps
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Call usecase
	booking, err := h.bookingUsecase.CreateBooking(ctx, req.TenantId, int(req.RoomId), startDate, endDate)
	if err != nil {
		return &base.CreateBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	bookingProto := entityToProtoBooking(booking)

	return &base.CreateBookingResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking created successfully",
		},
	}, nil
}

// GetBooking implements the GetBooking RPC method
func (h *BookingHandler) GetBooking(ctx context.Context, req *base.GetBookingRequest) (*base.GetBookingResponse, error) {
	// Call usecase
	booking, err := h.bookingUsecase.GetBooking(ctx, int(req.BookingId))
	if err != nil {
		return &base.GetBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	bookingProto := entityToProtoBooking(booking)

	return &base.GetBookingResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking retrieved successfully",
		},
	}, nil
}

// GetBookings gets a list of bookings with optional filters
func (h *BookingHandler) GetBookings(ctx context.Context, req *base.GetBookingsRequest) (*base.GetBookingsResponse, error) {
	var startDate, endDate time.Time

	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	}

	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	}

	bookings, total, err := h.bookingUsecase.GetBookings(ctx, req.Status, startDate, endDate, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, fmt.Errorf("error getting bookings: %w", err)
	}

	protoBookings := make([]*base.Booking, len(bookings))
	for i, booking := range bookings {
		protoBookings[i] = booking.ToProto()

		// Double check if start_date and end_date are properly converted
		fmt.Printf("Booking %d dates: %v to %v => Proto: %v to %v\n",
			booking.ID,
			booking.StartDate, booking.EndDate,
			protoBookings[i].StartDate, protoBookings[i].EndDate)
	}

	return &base.GetBookingsResponse{
		Bookings:   protoBookings,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Bookings retrieved successfully",
		},
	}, nil
}

// GetTenantBookings implements the GetTenantBookings RPC method
func (h *BookingHandler) GetTenantBookings(ctx context.Context, req *base.GetTenantBookingsRequest) (*base.GetBookingsResponse, error) {
	// Call usecase
	bookings, totalCount, err := h.bookingUsecase.GetTenantBookings(ctx, req.TenantId, req.Status, int(req.Page), int(req.Limit))
	if err != nil {
		return &base.GetBookingsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	bookingsProto := make([]*base.Booking, 0, len(bookings))
	for _, booking := range bookings {
		bookingsProto = append(bookingsProto, entityToProtoBooking(booking))
	}

	return &base.GetBookingsResponse{
		Bookings:   bookingsProto,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant bookings retrieved successfully",
		},
	}, nil
}

// UpdateBookingStatus implements the UpdateBookingStatus RPC method
func (h *BookingHandler) UpdateBookingStatus(ctx context.Context, req *base.UpdateBookingStatusRequest) (*base.UpdateBookingStatusResponse, error) {
	// Call usecase
	booking, err := h.bookingUsecase.UpdateBookingStatus(ctx, int(req.BookingId), req.Status)
	if err != nil {
		return &base.UpdateBookingStatusResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	bookingProto := entityToProtoBooking(booking)

	return &base.UpdateBookingStatusResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking status updated successfully",
		},
	}, nil
}

// ApproveBooking implements the ApproveBooking RPC method
func (h *BookingHandler) ApproveBooking(ctx context.Context, req *base.ApproveBookingRequest) (*base.ApproveBookingResponse, error) {
	// Call usecase
	// req.ApproverId is now int32, convert to int for usecase
	approval, err := h.bookingUsecase.ApproveBooking(ctx, int(req.BookingId), int(req.ApproverId), req.Approved, req.Comments)
	if err != nil {
		return &base.ApproveBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to protobuf response
	approvalProto := &base.BookingApproval{
		ApprovalId: int32(approval.ID),
		BookingId:  int32(approval.BookingID),
		ApproverId: int32(approval.ApproverID), // Ensure this is int32
		Approved:   approval.Approved,
		Comments:   approval.Comments,
		ActedAt:    timestamppb.New(approval.ActedAt),
	}

	if approval.Approver != nil {
		approvalProto.Approver = &base.User{
			Id:    approval.Approver.ID, // Assuming Approver.ID is string
			Name:  approval.Approver.Name,
			Email: approval.Approver.Email,
			Role:  approval.Approver.Role,
		}
	}

	return &base.ApproveBookingResponse{
		Approval: approvalProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking " + getApprovalMessage(approval.Approved) + " successfully",
		},
	}, nil
}

// Helper function to get approval message
func getApprovalMessage(approved bool) string {
	if approved {
		return "approved"
	}
	return "rejected"
}

// Helper function to convert entity booking to proto booking
func entityToProtoBooking(booking *entity.Booking) *base.Booking {
	bookingProto := &base.Booking{
		BookingId: int32(booking.ID),
		TenantId:  booking.TenantID,
		RoomId:    int32(booking.RoomID),
		StartDate: timestamppb.New(booking.StartDate),
		EndDate:   timestamppb.New(booking.EndDate),
		Status:    booking.Status,
		CreatedAt: timestamppb.New(booking.CreatedAt),
		UpdatedAt: timestamppb.New(booking.UpdatedAt),
	}

	// Add room if available
	if booking.Room != nil {
		bookingProto.Room = &base.Room{
			RoomId:         int32(booking.Room.ID),
			Name:           booking.Room.Name,
			Classification: booking.Room.Classification,
			RentalType:     booking.Room.RentalType,
			Rate:           booking.Room.Rate,
			Capacity:       int32(booking.Room.Capacity),
			Description:    booking.Room.Description,
			CreatedAt:      timestamppb.New(booking.Room.CreatedAt),
			UpdatedAt:      timestamppb.New(booking.Room.UpdatedAt),
		}
	}

	// Add tenant if available
	if booking.Tenant != nil {
		bookingProto.Tenant = &base.Tenant{
			Id:         booking.Tenant.ID,
			Email:      booking.Tenant.Email,
			Name:       booking.Tenant.Name,
			TenantType: booking.Tenant.TenantType,
			Gender:     booking.Tenant.Gender,
			Phone:      booking.Tenant.Phone,
			Address:    booking.Tenant.Address,
			CreatedAt:  timestamppb.New(booking.Tenant.CreatedAt),
			UpdatedAt:  timestamppb.New(booking.Tenant.UpdatedAt),
		}
	}

	// Add approvals if available
	if booking.Approvals != nil {
		bookingProto.Approvals = make([]*base.BookingApproval, 0, len(booking.Approvals))
		for _, approval := range booking.Approvals {
			approvalProto := &base.BookingApproval{
				ApprovalId: int32(approval.ID),
				BookingId:  int32(approval.BookingID),
				ApproverId: int32(approval.ApproverID), // Ensure this is int32
				Approved:   approval.Approved,
				Comments:   approval.Comments,
				ActedAt:    timestamppb.New(approval.ActedAt),
			}

			if approval.Approver != nil {
				approvalProto.Approver = &base.User{
					Id:    approval.Approver.ID, // Assuming Approver.ID is string
					Name:  approval.Approver.Name,
					Email: approval.Approver.Email,
					Role:  approval.Approver.Role,
				}
			}

			bookingProto.Approvals = append(bookingProto.Approvals, approvalProto)
		}
	}

	return bookingProto
}
