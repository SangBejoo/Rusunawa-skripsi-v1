package notification

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateNotification creates a new notification
func (h *NotificationHandler) CreateNotification(ctx context.Context, req *base.CreateNotificationRequest) (*base.CreateNotificationResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateNotification", "handler")
	defer span.End()

	// Validate request
	if req.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.TypeId == 0 {
		return nil, status.Error(codes.InvalidArgument, "type_id is required")
	}
	if req.Content == "" {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}

	notification, err := h.notificationUsecase.CreateNotification(
		ctx,
		int(req.UserId),
		int(req.TypeId),
		req.Content,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to create notification: %v", err)
	}

	return &base.CreateNotificationResponse{
		Notification: notification.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Notification created successfully",
		},
	}, nil
}

// GetNotifications retrieves all notifications with pagination
func (h *NotificationHandler) GetNotifications(ctx context.Context, req *base.GetNotificationsRequest) (*base.GetNotificationsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetNotifications", "handler")
	defer span.End()

	notifications, total, err := h.notificationUsecase.GetNotifications(
		ctx,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get notifications: %v", err)
	}

	// Convert to proto
	protoNotifications := make([]*base.Notification, len(notifications))
	for i, notification := range notifications {
		protoNotifications[i] = notification.ToProto()
	}

	return &base.GetNotificationsResponse{
		Notifications: protoNotifications,
		TotalCount:    int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Notifications retrieved successfully",
		},
	}, nil
}

// GetUserNotifications retrieves notifications for a specific user
func (h *NotificationHandler) GetUserNotifications(ctx context.Context, req *base.GetUserNotificationsRequest) (*base.GetNotificationsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetUserNotifications", "handler")
	defer span.End()

	// Validate request
	if req.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	notifications, total, err := h.notificationUsecase.GetUserNotifications(
		ctx,
		int(req.UserId),
		req.IncludeRead,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get user notifications: %v", err)
	}

	// Convert to proto
	protoNotifications := make([]*base.Notification, len(notifications))
	for i, notification := range notifications {
		protoNotifications[i] = notification.ToProto()
	}

	return &base.GetNotificationsResponse{
		Notifications: protoNotifications,
		TotalCount:    int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "User notifications retrieved successfully",
		},
	}, nil
}

// MarkNotificationAsRead marks a notification as read
func (h *NotificationHandler) MarkNotificationAsRead(ctx context.Context, req *base.MarkNotificationAsReadRequest) (*base.MarkNotificationAsReadResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.MarkNotificationAsRead", "handler")
	defer span.End()

	// Validate request
	if req.NotificationId == 0 {
		return nil, status.Error(codes.InvalidArgument, "notification_id is required")
	}

	notification, err := h.notificationUsecase.MarkNotificationAsRead(
		ctx,
		int(req.NotificationId),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to mark notification as read: %v", err)
	}

	return &base.MarkNotificationAsReadResponse{
		Notification: notification.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Notification marked as read successfully",
		},
	}, nil
}

// MarkAllNotificationsAsRead marks all notifications for a user as read
func (h *NotificationHandler) MarkAllNotificationsAsRead(ctx context.Context, req *base.MarkAllNotificationsAsReadRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.MarkAllNotificationsAsRead", "handler")
	defer span.End()

	// Validate request
	if req.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	err := h.notificationUsecase.MarkAllNotificationsAsRead(
		ctx,
		int(req.UserId),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to mark all notifications as read: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "All notifications marked as read successfully",
	}, nil
}

// DeleteNotification removes a notification
func (h *NotificationHandler) DeleteNotification(ctx context.Context, req *base.DeleteNotificationRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteNotification", "handler")
	defer span.End()

	// Validate request
	if req.NotificationId == 0 {
		return nil, status.Error(codes.InvalidArgument, "notification_id is required")
	}

	err := h.notificationUsecase.DeleteNotification(
		ctx,
		int(req.NotificationId),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to delete notification: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Notification deleted successfully",
	}, nil
}
