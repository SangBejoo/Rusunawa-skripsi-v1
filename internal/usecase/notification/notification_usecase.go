package notification

import (
	"context"
	"errors"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	notificationRepo "github.com/SangBejoo/Rusunawa/internal/repository/notification"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
)

// NotificationUsecase handles notification-related business logic
type NotificationUsecase struct {
	notificationRepo *notificationRepo.NotificationRepository
	userRepo         *userRepo.UserRepository
}

// NewNotificationUsecase creates a new notification usecase
func NewNotificationUsecase(
	notificationRepo *notificationRepo.NotificationRepository,
	userRepo *userRepo.UserRepository,
) *NotificationUsecase {
	return &NotificationUsecase{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

// CreateNotification creates a new notification
func (u *NotificationUsecase) CreateNotification(ctx context.Context, userID int, typeID int, content string) (*entity.Notification, error) {
	// Verify the user exists
	_, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Verify the notification type exists
	notificationType, err := u.notificationRepo.GetNotificationType(ctx, typeID)
	if err != nil {
		return nil, err
	}

	notification := &entity.Notification{
		UserID:  userID,
		TypeID:  typeID,
		Content: content,
		IsRead:  false,
	}

	// Store the notification
	err = u.notificationRepo.Create(ctx, notification)
	if err != nil {
		return nil, err
	}

	// Set the notification type for the response
	notification.Type = notificationType

	return notification, nil
}

// GetNotification retrieves a notification by ID
func (u *NotificationUsecase) GetNotification(ctx context.Context, id int) (*entity.Notification, error) {
	return u.notificationRepo.GetByID(ctx, id)
}

// GetNotifications retrieves all notifications with pagination
func (u *NotificationUsecase) GetNotifications(ctx context.Context, page, limit int) ([]*entity.Notification, int, error) {
	return u.notificationRepo.GetAllNotifications(ctx, page, limit)
}

// GetUserNotifications retrieves notifications for a specific user
func (u *NotificationUsecase) GetUserNotifications(ctx context.Context, userID int, includeRead bool, page, limit int) ([]*entity.Notification, int, error) {
	// Verify the user exists
	_, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, 0, errors.New("user not found")
	}

	return u.notificationRepo.GetUserNotifications(ctx, userID, includeRead, page, limit)
}

// MarkNotificationAsRead marks a notification as read
func (u *NotificationUsecase) MarkNotificationAsRead(ctx context.Context, id int) (*entity.Notification, error) {
	err := u.notificationRepo.MarkAsRead(ctx, id)
	if err != nil {
		return nil, err
	}

	return u.notificationRepo.GetByID(ctx, id)
}

// MarkAllNotificationsAsRead marks all notifications for a user as read
func (u *NotificationUsecase) MarkAllNotificationsAsRead(ctx context.Context, userID int) error {
	// Verify the user exists
	_, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	return u.notificationRepo.MarkAllAsRead(ctx, userID)
}

// DeleteNotification deletes a notification
func (u *NotificationUsecase) DeleteNotification(ctx context.Context, id int) error {
	return u.notificationRepo.Delete(ctx, id)
}

// Add payment notification types
const (
	NotificationTypePaymentSuccess   = "payment_success"
	NotificationTypePaymentFailed    = "payment_failed"
	NotificationTypePaymentPending   = "payment_pending"
	NotificationTypeInvoiceGenerated = "invoice_generated"
	NotificationTypePaymentVerified  = "payment_verified"
)
