package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// NotificationType represents a type of notification
type NotificationType struct {
	ID       int    `db:"type_id" json:"type_id"`
	Name     string `db:"name" json:"name"`
	Template string `db:"template" json:"template"`
	Channel  string `db:"channel" json:"channel"`
}

// Notification represents a notification to a user
type Notification struct {
	ID        int               `db:"notification_id" json:"notification_id"`
	UserID    int               `db:"user_id" json:"user_id"`
	TypeID    int               `db:"type_id" json:"type_id"`
	Content   string            `db:"content" json:"content"`
	IsRead    bool              `db:"is_read" json:"is_read"`
	CreatedAt time.Time         `db:"created_at" json:"created_at"`
	ReadAt    time.Time         `db:"read_at" json:"read_at"`
	Type      *NotificationType `db:"-" json:"type,omitempty"`
	User      *User             `db:"-" json:"user,omitempty"`
}

// ToProto converts a Notification to a proto message
func (n *Notification) ToProto() *base.Notification {
	if n == nil {
		return nil
	}

	notification := &base.Notification{
		NotificationId: int32(n.ID),
		UserId:         int32(n.UserID),
		TypeId:         int32(n.TypeID),
		Content:        n.Content,
		IsRead:         n.IsRead,
		CreatedAt:      timestamppb.New(n.CreatedAt),
	}

	if !n.ReadAt.IsZero() {
		notification.ReadAt = timestamppb.New(n.ReadAt)
	}

	if n.Type != nil {
		notification.NotificationType = &base.NotificationType{
			TypeId:   int32(n.Type.ID),
			Name:     n.Type.Name,
			Template: n.Type.Template,
			Channel:  n.Type.Channel,
		}
	}

	if n.User != nil {
		notification.User = n.User.ToProto()
	}

	return notification
}

// NotificationList represents a list of notifications
type NotificationList []*Notification

// ToProto converts a NotificationList to a slice of proto Notification messages
func (nl NotificationList) ToProto() []*base.Notification {
	if nl == nil {
		return nil
	}

	notifications := make([]*base.Notification, len(nl))
	for i, notification := range nl {
		notifications[i] = notification.ToProto()
	}

	return notifications
}
