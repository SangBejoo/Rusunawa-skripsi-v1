package payment

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// NotificationServiceImpl concrete implementation of NotificationService
type NotificationServiceImpl struct {
	emailEnabled bool
	smsEnabled   bool
	appBaseURL   string
}

// NewNotificationServiceImpl creates a new notification service implementation
func NewNotificationServiceImpl(emailEnabled, smsEnabled bool, appBaseURL string) *NotificationServiceImpl {
	return &NotificationServiceImpl{
		emailEnabled: emailEnabled,
		smsEnabled:   smsEnabled,
		appBaseURL:   appBaseURL,
	}
}

// NotificationData represents notification information
type NotificationData struct {
	Type      string                 `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// SendPaymentCreated sends notification when payment is created
func (n *NotificationServiceImpl) SendPaymentCreated(flow *PaymentFlow) error {
	notification := &NotificationData{
		Type:    "payment_created",
		Title:   "Payment Created",
		Message: fmt.Sprintf("Payment for booking %d has been created. Amount: %.2f", flow.BookingID, flow.TotalAmount),
		Data: map[string]interface{}{
			"flow_id":    flow.ID,
			"booking_id": flow.BookingID,
			"tenant_id":  flow.TenantID,
			"amount":     flow.TotalAmount,
			"method":     flow.PaymentMethod,
		},
		Timestamp: time.Now(),
	}

	return n.sendNotification(notification)
}

// SendPaymentVerified sends notification when payment is verified
func (n *NotificationServiceImpl) SendPaymentVerified(flow *PaymentFlow) error {
	notification := &NotificationData{
		Type:    "payment_verified",
		Title:   "Payment Verified",
		Message: fmt.Sprintf("Payment for booking %d has been verified successfully. Amount: %.2f", flow.BookingID, flow.TotalAmount),
		Data: map[string]interface{}{
			"flow_id":    flow.ID,
			"booking_id": flow.BookingID,
			"tenant_id":  flow.TenantID,
			"amount":     flow.TotalAmount,
			"method":     flow.PaymentMethod,
		},
		Timestamp: time.Now(),
	}

	return n.sendNotification(notification)
}

// SendPaymentFailed sends notification when payment fails
func (n *NotificationServiceImpl) SendPaymentFailed(flow *PaymentFlow, reason string) error {
	notification := &NotificationData{
		Type:    "payment_failed",
		Title:   "Payment Failed",
		Message: fmt.Sprintf("Payment for booking %d has failed. Reason: %s", flow.BookingID, reason),
		Data: map[string]interface{}{
			"flow_id":    flow.ID,
			"booking_id": flow.BookingID,
			"tenant_id":  flow.TenantID,
			"amount":     flow.TotalAmount,
			"method":     flow.PaymentMethod,
			"reason":     reason,
		},
		Timestamp: time.Now(),
	}

	return n.sendNotification(notification)
}

// SendInstallmentReminder sends reminder for installment payments
func (n *NotificationServiceImpl) SendInstallmentReminder(installment *InstallmentPlan) error {
	notification := &NotificationData{
		Type:    "installment_reminder",
		Title:   "Installment Payment Reminder",
		Message: fmt.Sprintf("Your installment payment of %.2f is due on %s", installment.Amount, installment.DueDate.Format("2006-01-02")),
		Data: map[string]interface{}{
			"installment_id": installment.ID,
			"flow_id":        installment.PaymentFlowID,
			"amount":         installment.Amount,
			"due_date":       installment.DueDate.Format("2006-01-02"),
			"sequence":       installment.InstallmentNumber,
		},
		Timestamp: time.Now(),
	}

	return n.sendNotification(notification)
}

// sendNotification processes and sends notification through available channels
func (n *NotificationServiceImpl) sendNotification(notification *NotificationData) error {
	// Log notification for debugging
	notificationJSON, _ := json.MarshalIndent(notification, "", "  ")
	log.Printf("Sending notification:\n%s", string(notificationJSON))

	// In a real implementation, you would:
	// 1. Send in-app notification (store in database)
	// 2. Send email if enabled
	// 3. Send SMS if enabled
	// 4. Send push notification if configured

	// For now, just log the notification
	log.Printf("Notification sent: %s - %s", notification.Type, notification.Title)

	// TODO: Implement actual notification delivery
	// Examples:
	// - Store in notifications table for in-app display
	// - Send email via email service
	// - Send SMS via SMS gateway
	// - Send push notification via FCM/APNS

	return nil
}

// SendBulkNotification sends notifications to multiple recipients
func (n *NotificationServiceImpl) SendBulkNotification(tenantIDs []int, notification *NotificationData) error {
	for _, tenantID := range tenantIDs {
		// Add tenant-specific data
		notificationCopy := *notification
		notificationCopy.Data["tenant_id"] = tenantID

		if err := n.sendNotification(&notificationCopy); err != nil {
			log.Printf("Failed to send notification to tenant %d: %v", tenantID, err)
			// Continue with other notifications even if one fails
		}
	}

	return nil
}

// SendSystemNotification sends system-wide notifications
func (n *NotificationServiceImpl) SendSystemNotification(title, message string, data map[string]interface{}) error {
	notification := &NotificationData{
		Type:      "system_notification",
		Title:     title,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}

	return n.sendNotification(notification)
}

// GetNotificationHistory retrieves notification history for a tenant (placeholder)
func (n *NotificationServiceImpl) GetNotificationHistory(tenantID int, limit int) ([]NotificationData, error) {
	// TODO: Implement database query to retrieve notification history
	log.Printf("Getting notification history for tenant %d (limit: %d)", tenantID, limit)

	// For now, return empty slice
	return []NotificationData{}, nil
}

// MarkNotificationAsRead marks notification as read (placeholder)
func (n *NotificationServiceImpl) MarkNotificationAsRead(notificationID string, tenantID int) error {
	// TODO: Implement database update to mark notification as read
	log.Printf("Marking notification %s as read for tenant %d", notificationID, tenantID)

	return nil
}
