package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// NotificationRepository handles database operations for notifications
type NotificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{
		db: db,
	}
}

// Create inserts a new notification into the database
func (r *NotificationRepository) Create(ctx context.Context, notification *entity.Notification) error {
	query := `
		INSERT INTO notifications (
			user_id, type_id, content, is_read, created_at
		) VALUES (
			$1, $2, $3, $4, $5
		) RETURNING notification_id
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		notification.UserID,
		notification.TypeID,
		notification.Content,
		notification.IsRead,
		time.Now(),
	).Scan(&notification.ID)

	return err
}

// GetByID retrieves a notification by ID
func (r *NotificationRepository) GetByID(ctx context.Context, id int) (*entity.Notification, error) {
	query := `
		SELECT 
			n.notification_id, n.user_id, n.type_id, n.content, n.is_read, 
			n.created_at, n.read_at,
			nt.name as type_name, nt.template, nt.channel
		FROM notifications n
		JOIN notification_types nt ON n.type_id = nt.type_id
		WHERE n.notification_id = $1
	`

	notification := &entity.Notification{}
	notificationType := &entity.NotificationType{}

	var readAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&notification.ID,
		&notification.UserID,
		&notification.TypeID,
		&notification.Content,
		&notification.IsRead,
		&notification.CreatedAt,
		&readAtNull,
		&notificationType.Name,
		&notificationType.Template,
		&notificationType.Channel,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("notification not found")
		}
		return nil, err
	}

	if readAtNull.Valid {
		notification.ReadAt = readAtNull.Time
	}

	notificationType.ID = notification.TypeID
	notification.Type = notificationType

	return notification, nil
}

// GetUserNotifications retrieves notifications for a specific user
func (r *NotificationRepository) GetUserNotifications(ctx context.Context, userID int, includeRead bool, page, limit int) ([]*entity.Notification, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	baseQuery := `
		FROM notifications n
		JOIN notification_types nt ON n.type_id = nt.type_id
		WHERE n.user_id = $1
	`

	args := []interface{}{userID}
	argIndex := 2

	// Add filter for unread messages if needed
	filterQuery := ""
	if !includeRead {
		filterQuery = " AND n.is_read = false"
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get notifications with pagination
	query := `
		SELECT 
			n.notification_id, n.user_id, n.type_id, n.content, n.is_read, 
			n.created_at, n.read_at,
			nt.name as type_name, nt.template, nt.channel
	` + baseQuery + filterQuery + `
		ORDER BY n.created_at DESC 
		LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*entity.Notification
	for rows.Next() {
		notification := &entity.Notification{}
		notificationType := &entity.NotificationType{}

		var readAtNull sql.NullTime

		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.TypeID,
			&notification.Content,
			&notification.IsRead,
			&notification.CreatedAt,
			&readAtNull,
			&notificationType.Name,
			&notificationType.Template,
			&notificationType.Channel,
		)
		if err != nil {
			return nil, 0, err
		}

		if readAtNull.Valid {
			notification.ReadAt = readAtNull.Time
		}

		notificationType.ID = notification.TypeID
		notification.Type = notificationType

		notifications = append(notifications, notification)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// GetAllNotifications retrieves all notifications with pagination
func (r *NotificationRepository) GetAllNotifications(ctx context.Context, page, limit int) ([]*entity.Notification, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get total count
	var total int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM notifications").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get notifications with pagination
	query := `
		SELECT 
			n.notification_id, n.user_id, n.type_id, n.content, n.is_read, 
			n.created_at, n.read_at,
			nt.name as type_name, nt.template, nt.channel
		FROM notifications n
		JOIN notification_types nt ON n.type_id = nt.type_id
		ORDER BY n.created_at DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*entity.Notification
	for rows.Next() {
		notification := &entity.Notification{}
		notificationType := &entity.NotificationType{}

		var readAtNull sql.NullTime

		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.TypeID,
			&notification.Content,
			&notification.IsRead,
			&notification.CreatedAt,
			&readAtNull,
			&notificationType.Name,
			&notificationType.Template,
			&notificationType.Channel,
		)
		if err != nil {
			return nil, 0, err
		}

		if readAtNull.Valid {
			notification.ReadAt = readAtNull.Time
		}

		notificationType.ID = notification.TypeID
		notification.Type = notificationType

		notifications = append(notifications, notification)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// MarkAsRead marks a notification as read
func (r *NotificationRepository) MarkAsRead(ctx context.Context, id int) error {
	query := `
		UPDATE notifications
		SET is_read = true, read_at = $1
		WHERE notification_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return errors.New("notification not found")
	}

	return nil
}

// MarkAllAsRead marks all notifications for a user as read
func (r *NotificationRepository) MarkAllAsRead(ctx context.Context, userID int) error {
	query := `
		UPDATE notifications
		SET is_read = true, read_at = $1
		WHERE user_id = $2 AND is_read = false
	`

	_, err := r.db.ExecContext(ctx, query, time.Now(), userID)
	return err
}

// Delete removes a notification
func (r *NotificationRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM notifications WHERE notification_id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return errors.New("notification not found")
	}

	return nil
}

// GetNotificationType retrieves a notification type by ID
func (r *NotificationRepository) GetNotificationType(ctx context.Context, typeID int) (*entity.NotificationType, error) {
	query := `
		SELECT type_id, name, template, channel
		FROM notification_types
		WHERE type_id = $1
	`

	notificationType := &entity.NotificationType{}
	err := r.db.QueryRowContext(ctx, query, typeID).Scan(
		&notificationType.ID,
		&notificationType.Name,
		&notificationType.Template,
		&notificationType.Channel,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("notification type not found")
		}
		return nil, err
	}

	return notificationType, nil
}
