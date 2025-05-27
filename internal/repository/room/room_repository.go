package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// RoomRepository handles database operations for rooms
type RoomRepository struct {
	db *sql.DB
}

// NewRoomRepository creates a new room repository
func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{
		db: db,
	}
}

// Create inserts a new room into the database
func (r *RoomRepository) Create(ctx context.Context, room *entity.Room) error {
	now := time.Now()
	room.CreatedAt = now
	room.UpdatedAt = now

	// Get classification_id from classification name
	var classificationID int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT classification_id FROM room_classifications WHERE name = $1`,
		room.Classification,
	).Scan(&classificationID)
	if err != nil {
		return err
	}

	// Get rental_type_id from rental_type name
	var rentalTypeID int
	err = r.db.QueryRowContext(
		ctx,
		`SELECT rental_type_id FROM rental_types WHERE name = $1`,
		room.RentalType,
	).Scan(&rentalTypeID)
	if err != nil {
		return err
	}

	// Insert the room
	query := `
		INSERT INTO rooms (name, classification_id, rental_type_id, rate, capacity, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING room_id
	`
	err = r.db.QueryRowContext(
		ctx,
		query,
		room.Name,
		classificationID,
		rentalTypeID,
		room.Rate,
		room.Capacity,
		room.Description,
		room.CreatedAt,
		room.UpdatedAt,
	).Scan(&room.ID)

	return err
}

// GetByID retrieves a room by ID
func (r *RoomRepository) GetByID(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE r.room_id = $1
	`

	room := &entity.Room{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.Classification,
		&room.RentalType,
		&room.Rate,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, err
	}

	return room, nil
}

// List retrieves rooms with pagination and optional filters
func (r *RoomRepository) List(ctx context.Context, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE 1=1
	`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if classification != "" {
		filterQuery += ` AND rc.name = $` + string(rune('0'+argIndex))
		args = append(args, classification)
		argIndex++
	}

	if rentalType != "" {
		filterQuery += ` AND rt.name = $` + string(rune('0'+argIndex))
		args = append(args, rentalType)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get rooms with pagination
	query := `
		SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
	` + baseQuery + filterQuery + `
		ORDER BY r.created_at DESC LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rooms []*entity.Room
	for rows.Next() {
		room := &entity.Room{}
		err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Classification,
			&room.RentalType,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

// ListByGender retrieves rooms with pagination and optional filters, restricted by gender
func (r *RoomRepository) ListByGender(ctx context.Context, gender string, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE 1=1
	`

	// Add gender restriction based on user gender
	// L (Laki-laki) can only access laki_laki rooms
	// P (Perempuan) can only access perempuan rooms
	// Both genders can access ruang_rapat
	genderFilter := ""
	if gender == "L" {
		genderFilter = ` AND (rc.name = 'laki_laki' OR rc.name = 'ruang_rapat')`
	} else if gender == "P" {
		genderFilter = ` AND (rc.name = 'perempuan' OR rc.name = 'ruang_rapat')`
	}
	// If no valid gender is provided, don't add any gender filter

	baseQuery += genderFilter

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if classification != "" {
		filterQuery += ` AND rc.name = $` + string(rune('0'+argIndex))
		args = append(args, classification)
		argIndex++
	}

	if rentalType != "" {
		filterQuery += ` AND rt.name = $` + string(rune('0'+argIndex))
		args = append(args, rentalType)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get rooms with pagination
	query := `
		SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
	` + baseQuery + filterQuery + `
		ORDER BY r.created_at DESC LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rooms []*entity.Room
	for rows.Next() {
		room := &entity.Room{}
		err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Classification,
			&room.RentalType,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

// Update updates room information
func (r *RoomRepository) Update(ctx context.Context, room *entity.Room) error {
	room.UpdatedAt = time.Now()

	// Get classification_id from classification name
	var classificationID int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT classification_id FROM room_classifications WHERE name = $1`,
		room.Classification,
	).Scan(&classificationID)
	if err != nil {
		return err
	}

	// Get rental_type_id from rental_type name
	var rentalTypeID int
	err = r.db.QueryRowContext(
		ctx,
		`SELECT rental_type_id FROM rental_types WHERE name = $1`,
		room.RentalType,
	).Scan(&rentalTypeID)
	if err != nil {
		return err
	}

	// Update the room
	query := `
		UPDATE rooms 
		SET name = $1, classification_id = $2, rental_type_id = $3, rate = $4, capacity = $5, description = $6, updated_at = $7
		WHERE room_id = $8
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		room.Name,
		classificationID,
		rentalTypeID,
		room.Rate,
		room.Capacity,
		room.Description,
		room.UpdatedAt,
		room.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("room not found")
	}

	return nil
}

// Delete removes a room by ID
func (r *RoomRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM rooms WHERE room_id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("room not found")
	}

	return nil
}

// GetRateByClassificationAndType retrieves the fixed rate for a given classification and rental type
func (r *RoomRepository) GetRateByClassificationAndType(ctx context.Context, classification string, rentalType string) (float64, error) {
	query := `
		SELECT rr.rate
		FROM room_rates rr
		JOIN room_classifications rc ON rr.classification_id = rc.classification_id
		JOIN rental_types rt ON rr.rental_type_id = rt.rental_type_id
		WHERE rc.name = $1 AND rt.name = $2
	`

	var rate float64
	err := r.db.QueryRowContext(ctx, query, classification, rentalType).Scan(&rate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("no rate found for the specified classification and rental type")
		}
		return 0, err
	}

	return rate, nil
}

// ValidateRoomGenderMatch checks if a room's gender classification matches the tenant's gender
func (r *RoomRepository) ValidateRoomGenderMatch(ctx context.Context, roomID int, gender string) error {
	query := `
		SELECT rc.name
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`

	var classification string
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(&classification)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("room not found")
		}
		return err
	}

	// Meeting rooms (ruang_rapat) are available to all genders
	if classification == "ruang_rapat" {
		return nil
	}

	// Match gender with room classification
	if (gender == "L" && classification == "laki_laki") ||
		(gender == "P" && classification == "perempuan") {
		return nil
	}

	return errors.New("room gender classification does not match tenant gender")
}
