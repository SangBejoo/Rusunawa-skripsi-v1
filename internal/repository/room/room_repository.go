package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

	// Get the rate_id based on classification and rental type
	var rateID int
	err = r.db.QueryRowContext(
		ctx,
		`SELECT rate_id FROM room_rates 
		WHERE classification_id = $1 AND rental_type_id = $2`,
		classificationID,
		rentalTypeID,
	).Scan(&rateID)
	if err != nil {
		return fmt.Errorf("failed to find rate_id: %w", err)
	}

	// Insert the room WITH the rate_id
	query := `
		INSERT INTO rooms (
			name, classification_id, rental_type_id, rate_id, rate, capacity, description, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING room_id
	`
	err = r.db.QueryRowContext(
		ctx,
		query,
		room.Name,
		classificationID,
		rentalTypeID,
		rateID, // Now including the rate_id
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
		SELECT r.room_id, r.name, r.classification_id, rc.name, r.rental_type_id, rt.name, r.rate_id, r.rate, r.capacity, r.description, r.created_at, r.updated_at
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE r.room_id = $1
	`

	room := &entity.Room{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.ClassificationID,
		&room.Classification,
		&room.RentalTypeID,
		&room.RentalType,
		&room.RateID,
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

	// Fetch amenities for the room
	amenities, err := r.GetRoomAmenities(ctx, id)
	if err == nil {
		room.Amenities = amenities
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
		SELECT r.room_id, r.name, r.classification_id, rc.name, r.rental_type_id, rt.name, r.rate_id, r.rate, r.capacity, r.description, r.created_at, r.updated_at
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
			&room.ClassificationID,
			&room.Classification,
			&room.RentalTypeID,
			&room.RentalType,
			&room.RateID,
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

	// Fetch amenities for each room
	for _, room := range rooms {
		amenities, err := r.GetRoomAmenities(ctx, room.ID)
		if err == nil {
			room.Amenities = amenities
		}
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
		SELECT r.room_id, r.name, r.classification_id, rc.name, r.rental_type_id, rt.name, r.rate_id, r.rate, r.capacity, r.description, r.created_at, r.updated_at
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
			&room.ClassificationID,
			&room.Classification,
			&room.RentalTypeID,
			&room.RentalType,
			&room.RateID,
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

	// Fetch amenities for each room
	for _, room := range rooms {
		amenities, err := r.GetRoomAmenities(ctx, room.ID)
		if err == nil {
			room.Amenities = amenities
		}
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

	// Get the rate_id based on classification and rental type
	var rateID int
	err = r.db.QueryRowContext(
		ctx,
		`SELECT rate_id FROM room_rates 
		WHERE classification_id = $1 AND rental_type_id = $2`,
		classificationID,
		rentalTypeID,
	).Scan(&rateID)
	if err != nil {
		return fmt.Errorf("failed to find rate_id: %w", err)
	}

	// Update the room WITH the rate_id
	query := `
		UPDATE rooms 
		SET name = $1, classification_id = $2, rental_type_id = $3, 
		    rate_id = $4, rate = $5, capacity = $6, description = $7, updated_at = $8
		WHERE room_id = $9
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		room.Name,
		classificationID,
		rentalTypeID,
		rateID, // Now including the rate_id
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

// AddRoomAmenities adds amenities to a room
func (r *RoomRepository) AddRoomAmenities(ctx context.Context, roomID int, amenities []*entity.RoomAmenity) ([]*entity.RoomAmenity, error) {
	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Insert statement for each amenity
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO room_amenities (room_id, feature_id, quantity) 
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, feature_id) DO UPDATE SET quantity = EXCLUDED.quantity
		RETURNING room_id, feature_id, quantity
	`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	// Execute insert for each amenity
	addedAmenities := make([]*entity.RoomAmenity, 0, len(amenities))
	for _, amenity := range amenities {
		var roomID, featureID, quantity int
		err = stmt.QueryRowContext(ctx, amenity.RoomID, amenity.FeatureID, amenity.Quantity).Scan(
			&roomID, &featureID, &quantity)
		if err != nil {
			return nil, err
		}

		// Get feature details
		feature, err := r.getFeatureByID(ctx, tx, featureID)
		if err != nil {
			return nil, err
		}

		addedAmenity := &entity.RoomAmenity{
			RoomID:    roomID,
			FeatureID: featureID,
			Quantity:  quantity,
			Feature:   feature,
		}
		addedAmenities = append(addedAmenities, addedAmenity)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return addedAmenities, nil
}

// BatchUpdateRoomAmenities updates multiple amenities in a single transaction
func (r *RoomRepository) BatchUpdateRoomAmenities(ctx context.Context, roomID int, amenities []*entity.RoomAmenity) ([]*entity.RoomAmenity, error) {
	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Prepare statement
	stmt, err := tx.PrepareContext(ctx, `
		UPDATE room_amenities 
		SET quantity = $3 
		WHERE room_id = $1 AND feature_id = $2
		RETURNING room_id, feature_id, quantity
	`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	// Execute for each amenity
	updatedAmenities := make([]*entity.RoomAmenity, 0, len(amenities))
	for _, amenity := range amenities {
		var updatedRoomID, updatedFeatureID, updatedQuantity int
		err = stmt.QueryRowContext(ctx, roomID, amenity.FeatureID, amenity.Quantity).Scan(
			&updatedRoomID, &updatedFeatureID, &updatedQuantity)
		if err != nil {
			return nil, err
		}

		// Get feature details
		feature, err := r.getFeatureByID(ctx, tx, updatedFeatureID)
		if err != nil {
			return nil, err
		}

		updatedAmenity := &entity.RoomAmenity{
			RoomID:    updatedRoomID,
			FeatureID: updatedFeatureID,
			Quantity:  updatedQuantity,
			Feature:   feature,
		}
		updatedAmenities = append(updatedAmenities, updatedAmenity)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return updatedAmenities, nil
}

// BatchRemoveRoomAmenities removes multiple amenities in a single transaction
func (r *RoomRepository) BatchRemoveRoomAmenities(ctx context.Context, roomID int, featureIDs []int) error {
	// Start transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Prepare statement
	stmt, err := tx.PrepareContext(ctx, `DELETE FROM room_amenities WHERE room_id = $1 AND feature_id = $2`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	// Execute for each feature ID
	for _, featureID := range featureIDs {
		_, err = stmt.ExecContext(ctx, roomID, featureID)
		if err != nil {
			return err
		}
	}

	// Commit transaction
	return tx.Commit()
}

// GetRoomAmenities retrieves all amenities for a room
func (r *RoomRepository) GetRoomAmenities(ctx context.Context, roomID int) ([]*entity.RoomAmenity, error) {
	query := `
		SELECT ra.room_id, ra.feature_id, ra.quantity, rf.name, rf.description
		FROM room_amenities ra
		JOIN room_features rf ON ra.feature_id = rf.feature_id
		WHERE ra.room_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var amenities []*entity.RoomAmenity
	for rows.Next() {
		amenity := &entity.RoomAmenity{
			Feature: &entity.RoomFeature{},
		}
		err := rows.Scan(
			&amenity.RoomID,
			&amenity.FeatureID,
			&amenity.Quantity,
			&amenity.Feature.Name,
			&amenity.Feature.Description,
		)
		if err != nil {
			return nil, err
		}
		amenity.Feature.ID = amenity.FeatureID
		amenities = append(amenities, amenity)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return amenities, nil
}

// UpdateRoomAmenity updates the quantity of an amenity for a room
func (r *RoomRepository) UpdateRoomAmenity(ctx context.Context, roomID, featureID, quantity int) (*entity.RoomAmenity, error) {
	query := `
		UPDATE room_amenities 
		SET quantity = $3 
		WHERE room_id = $1 AND feature_id = $2
		RETURNING room_id, feature_id, quantity
	`

	var updatedRoomID, updatedFeatureID, updatedQuantity int
	err := r.db.QueryRowContext(ctx, query, roomID, featureID, quantity).Scan(
		&updatedRoomID, &updatedFeatureID, &updatedQuantity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("amenity not found for this room")
		}
		return nil, err
	}

	// Get feature details
	feature, err := r.getFeatureByID(ctx, r.db, updatedFeatureID)
	if err != nil {
		return nil, err
	}

	updatedAmenity := &entity.RoomAmenity{
		RoomID:    updatedRoomID,
		FeatureID: updatedFeatureID,
		Quantity:  updatedQuantity,
		Feature:   feature,
	}

	return updatedAmenity, nil
}

// RemoveRoomAmenity removes an amenity from a room
func (r *RoomRepository) RemoveRoomAmenity(ctx context.Context, roomID, featureID int) error {
	query := `DELETE FROM room_amenities WHERE room_id = $1 AND feature_id = $2`
	result, err := r.db.ExecContext(ctx, query, roomID, featureID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("amenity not found for this room")
	}

	return nil
}

// GetAvailableFeatures retrieves all available room features that can be added as amenities
func (r *RoomRepository) GetAvailableFeatures(ctx context.Context) ([]*entity.RoomFeature, error) {
	query := `SELECT feature_id, name, description FROM room_features ORDER BY name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var features []*entity.RoomFeature
	for rows.Next() {
		feature := &entity.RoomFeature{}
		err := rows.Scan(
			&feature.ID,
			&feature.Name,
			&feature.Description,
		)
		if err != nil {
			return nil, err
		}
		features = append(features, feature)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return features, nil
}

// Helper method to get a feature by ID
func (r *RoomRepository) getFeatureByID(ctx context.Context, db interface{}, featureID int) (*entity.RoomFeature, error) {
	query := `SELECT feature_id, name, description FROM room_features WHERE feature_id = $1`

	var row *sql.Row

	switch dbConn := db.(type) {
	case *sql.DB:
		row = dbConn.QueryRowContext(ctx, query, featureID)
	case *sql.Tx:
		row = dbConn.QueryRowContext(ctx, query, featureID)
	default:
		return nil, errors.New("invalid database connection type")
	}

	feature := &entity.RoomFeature{}
	err := row.Scan(
		&feature.ID,
		&feature.Name,
		&feature.Description,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("feature not found")
		}
		return nil, err
	}

	return feature, nil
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

// GetClassificationName returns the name of a room classification by its ID
func (r *RoomRepository) GetClassificationName(ctx context.Context, classificationID int) (string, error) {
	var name string
	query := "SELECT name FROM room_classifications WHERE classification_id = $1"

	err := r.db.QueryRowContext(ctx, query, classificationID).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("failed to get classification name: %w", err)
	}

	return name, nil
}

// GetRentalTypeName returns the name of a rental type by its ID
func (r *RoomRepository) GetRentalTypeName(ctx context.Context, rentalTypeID int) (string, error) {
	var name string
	query := "SELECT name FROM rental_types WHERE rental_type_id = $1"

	err := r.db.QueryRowContext(ctx, query, rentalTypeID).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("failed to get rental type name: %w", err)
	}

	return name, nil
}
