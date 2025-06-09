package booking // Make sure package name is 'booking' and not 'bookinghandler'

import (
	"context"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	bookingUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/booking"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	checkInDate := req.CheckInDate.AsTime()
	checkOutDate := req.CheckOutDate.AsTime()

	// Pass tenant_id and room_id as integers to usecase
	booking, err := h.bookingUsecase.CreateBooking(ctx, int(req.TenantId), int(req.RoomId), checkInDate, checkOutDate)
	if err != nil {
		return &base.CreateBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert entity to proto using the entity's method
	// Handle potential errors during conversion due to related data issues
	var bookingProto *base.Booking

	// Set invoice and related data to nil to avoid DB schema issues
	booking.Invoices = nil

	bookingProto = booking.ToProto()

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
	// Convert booking_id from int32 to int for usecase
	booking, err := h.bookingUsecase.GetBooking(ctx, int(req.BookingId))
	if err != nil {
		return &base.GetBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert entity to proto using the entity's method
	bookingProto := booking.ToProto()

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

	bookings, total, err := h.bookingUsecase.GetBookings(
		ctx,
		req.Status,
		startDate,
		endDate,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetBookingsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert all bookings to proto format
	protoBookings := make([]*base.Booking, len(bookings))
	for i, booking := range bookings {
		protoBookings[i] = booking.ToProto()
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
	// Convert tenant_id from int32 to int for usecase
	tenantID := int(req.TenantId)

	// Call usecase with integer tenant ID
	bookings, totalCount, err := h.bookingUsecase.GetTenantBookings(
		ctx,
		tenantID,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetBookingsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert all bookings to proto format
	bookingsProto := make([]*base.Booking, len(bookings))
	for i, booking := range bookings {
		bookingsProto[i] = booking.ToProto()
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
	// Convert booking_id from int32 to int for usecase
	booking, err := h.bookingUsecase.UpdateBookingStatus(ctx, int(req.BookingId), req.Status)
	if err != nil {
		return &base.UpdateBookingStatusResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert entity to proto using the entity's method
	bookingProto := booking.ToProto()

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
	// Convert IDs from int32 to int for usecase
	approval, err := h.bookingUsecase.ApproveBooking(
		ctx,
		int(req.BookingId),
		int(req.ApproverId),
		req.Approved,
		req.Comments,
	)
	if err != nil {
		return &base.ApproveBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert approval entity to proto
	approvalProto := approval.ToProto()

	return &base.ApproveBookingResponse{
		Approval: approvalProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Booking %s successfully", getApprovalMessage(approval.Approved)),
		},
	}, nil
}

// GetBookingPaymentStatus retrieves payment status information for a booking
func (h *BookingHandler) GetBookingPaymentStatus(ctx context.Context, req *base.GetBookingPaymentStatusRequest) (*base.GetBookingPaymentStatusResponse, error) {
	bookingID := int(req.GetBookingId())

	paymentStatus, totalAmount, paidAmount, lastPaymentDate, payments, err := h.bookingUsecase.GetBookingPaymentStatus(ctx, bookingID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get booking payment status: %v", err)
	}

	var protoLastPaymentDate *timestamppb.Timestamp
	if lastPaymentDate != nil {
		protoLastPaymentDate = timestamppb.New(*lastPaymentDate)
	}

	protoPayments := make([]*base.Payment, len(payments))
	for i, p := range payments {
		protoPayments[i] = p.ToProto()
	}

	if paymentStatus == nil {
		// Handle case where paymentStatus might be nil, though the usecase should ideally always return a valid status string or error.
		// Defaulting to "unknown" or handling as an error might be appropriate.
		// For now, let's assume it's an error if nil, or the usecase guarantees non-nil.
		// If it can be nil and that's valid, convert appropriately.
		// For this fix, assuming it's non-nil if no error.
		return &base.GetBookingPaymentStatusResponse{
			PaymentStatus:   "unknown", // Or handle error appropriately
			TotalAmount:     totalAmount,
			PaidAmount:      paidAmount,
			PendingAmount:   totalAmount - paidAmount,
			LastPaymentDate: protoLastPaymentDate,
			Payments:        protoPayments,
			Status: &base.MessageStatusResponse{
				Message: "Payment status retrieved with nil status",
				Status:  "warning",
			},
		}, nil
	}

	return &base.GetBookingPaymentStatusResponse{
		PaymentStatus:   string(*paymentStatus), // Corrected: Convert *entity.BookingPaymentStatus to string
		TotalAmount:     totalAmount,
		PaidAmount:      paidAmount,
		PendingAmount:   totalAmount - paidAmount,
		LastPaymentDate: protoLastPaymentDate,
		Payments:        protoPayments,
		Status: &base.MessageStatusResponse{
			Message: "Payment status retrieved successfully",
			Status:  "success",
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
