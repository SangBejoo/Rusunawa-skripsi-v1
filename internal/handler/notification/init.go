package notification

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	notificationUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/notification"
)

// NotificationHandler implements the NotificationService
type NotificationHandler struct {
	base.UnimplementedNotificationServiceServer
	notificationUsecase *notificationUsecase.NotificationUsecase
}

// NewNotificationHandler creates a new notification handler instance
func NewNotificationHandler(notificationUsecase *notificationUsecase.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{
		notificationUsecase: notificationUsecase,
	}
}
