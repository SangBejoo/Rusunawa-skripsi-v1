package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// RoomAvailabilityRepository handles database operations for room availability
type RoomAvailabilityRepository struct {
	db *sql.DB
}

// NewRoomAvailabilityRepository creates a new room availability repository
func NewRoomAvailabilityRepository(db *sql.DB) *RoomAvailabilityRepository {
	return &RoomAvailabilityRepository{
		db: db,
	}
}

// GetRoomAvailability retrieves availability for a room within a date range
func (r *RoomAvailabilityRepository) GetRoomAvailability(ctx context.Context, roomID int, startDate, endDate time.Time) ([]*entity.RoomAvailability, error) {
	query := `
		SELECT availability_id, room_id, date, is_available
		FROM room_availability
		WHERE room_id = $1 AND date BETWEEN $2 AND $3
		ORDER BY date
	`

	rows, err := r.db.QueryContext(ctx, query, roomID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var availabilities []*entity.RoomAvailability
	for rows.Next() {
		availability := &entity.RoomAvailability{}
		err := rows.Scan(
			&availability.AvailabilityID,
			&availability.RoomID,
			&availability.Date,
			&availability.IsAvailable,
		)
		if err != nil {
			return nil, err
		}
		availabilities = append(availabilities, availability)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// If no entries found for some dates in the range, create them with default availability (true)
	if len(availabilities) == 0 {
		// Create entries for each date in the range
		err = r.populateRoomAvailability(ctx, roomID, startDate, endDate)
		if err != nil {
			return nil, err
		}

		// Query again to get the populated data
		return r.GetRoomAvailability(ctx, roomID, startDate, endDate)
	}

	return availabilities, nil
}

// UpdateRoomAvailability updates or creates availability for a room on a specific date
func (r *RoomAvailabilityRepository) UpdateRoomAvailability(ctx context.Context, roomID int, date time.Time, isAvailable bool) (*entity.RoomAvailability, error) {
	// Check if the room exists
	checkQuery := `SELECT COUNT(*) FROM rooms WHERE room_id = $1`
	var count int
	err := r.db.QueryRowContext(ctx, checkQuery, roomID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("room not found")
	}

	// Use upsert to either insert or update
	query := `
		INSERT INTO room_availability (room_id, date, is_available)
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, date) DO UPDATE
		SET is_available = $3
		RETURNING availability_id, room_id, date, is_available
	`

	availability := &entity.RoomAvailability{
		RoomID:      roomID,
		Date:        date,
		IsAvailable: isAvailable,
	}

	err = r.db.QueryRowContext(
		ctx,
		query,
		availability.RoomID,
		availability.Date,
		availability.IsAvailable,
	).Scan(
		&availability.AvailabilityID,
		&availability.RoomID,
		&availability.Date,
		&availability.IsAvailable,
	)

	if err != nil {
		return nil, err
	}

	return availability, nil
}

// populateRoomAvailability creates availability entries for missing dates in range
func (r *RoomAvailabilityRepository) populateRoomAvailability(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	// Use a transaction for bulk insert
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Prepare the insert statement
	insertStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO room_availability (room_id, date, is_available)
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, date) DO NOTHING
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer insertStmt.Close()

	// Insert records for each date in the range
	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
		_, err = insertStmt.ExecContext(ctx, roomID, date, true)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// IsRoomAvailable checks if a room is available for the entire date range
func (r *RoomAvailabilityRepository) IsRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) (bool, error) {
	query := `
		SELECT COUNT(*)
		FROM room_availability
		WHERE room_id = $1 AND date BETWEEN $2 AND $3 AND is_available = false
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, roomID, startDate, endDate).Scan(&count)
	if err != nil {
		return false, err
	}

	// If count is 0, there are no unavailable dates in the range
	return count == 0, nil
}

// MarkRoomUnavailable marks room as unavailable for a date range (typically used for bookings)
func (r *RoomAvailabilityRepository) MarkRoomUnavailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	// Use a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// First ensure all dates in the range have entries
	err = r.populateRoomAvailability(ctx, roomID, startDate, endDate)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Then update all dates to unavailable
	query := `
		UPDATE room_availability
		SET is_available = false
		WHERE room_id = $1 AND date BETWEEN $2 AND $3
	`

	_, err = tx.ExecContext(ctx, query, roomID, startDate, endDate)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// MarkRoomAvailable marks room as available for a date range (typically used for cancellations)
func (r *RoomAvailabilityRepository) MarkRoomAvailable(ctx context.Context, roomID int, startDate, endDate time.Time) error {
	query := `
		UPDATE room_availability
		SET is_available = true
		WHERE room_id = $1 AND date BETWEEN $2 AND $3
	`

	_, err := r.db.ExecContext(ctx, query, roomID, startDate, endDate)
	if err != nil {
		return err
	}

	return nil
}
