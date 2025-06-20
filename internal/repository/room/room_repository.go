package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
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

// GetRoomByID retrieves a room by ID
func (r *RoomRepository) GetRoomByID(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, r.rental_type_id, 
			r.rate_id, r.rate, r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification, rt.name as rental_type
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
		&room.RentalTypeID,
		&room.RateID,
		&room.Rate,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
		&room.Classification,
		&room.RentalType,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, err
	}
	// Get room amenities
	amenities, err := r.GetRoomAmenities(ctx, room.ID)
	if err == nil {
		room.Amenities = amenities
	}

	// Get room images (without binary data for listing)
	images, err := r.GetRoomImages(ctx, room.ID)
	if err == nil {
		room.Images = images
	}

	return room, nil
}

// GetByID retrieves a room by ID without occupants
func (r *RoomRepository) GetByID(ctx context.Context, id int) (*entity.Room, error) {
	// Get the room with basic details
	room, err := r.GetRoomWithDetails(ctx, id)
	if err != nil {
		return nil, err
	}

	// Clear occupants to ensure they're not included
	room.Occupants = nil

	return room, nil
}

// GetRooms retrieves rooms with optional filtering
func (r *RoomRepository) GetRooms(ctx context.Context, classification, rentalType string, page, limit int) ([]*entity.Room, int, error) {
	// Apply sensible defaults
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Build query with optional filters
	whereClause := []string{}
	args := []interface{}{}
	argPosition := 1

	baseQuery := `
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
	`

	// Only add filter if not empty
	if classification != "" {
		whereClause = append(whereClause, "rc.name = $"+strconv.Itoa(argPosition))
		args = append(args, classification)
		argPosition++
	}

	if rentalType != "" {
		whereClause = append(whereClause, "rt.name = $"+strconv.Itoa(argPosition))
		args = append(args, rentalType)
		argPosition++
	}

	// Construct where clause if filters are applied
	whereStr := ""
	if len(whereClause) > 0 {
		whereStr = "WHERE " + strings.Join(whereClause, " AND ")
	}

	// Get total count
	countQuery := "SELECT COUNT(*) " + baseQuery + whereStr
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// If no results, return empty slice instead of null
	if total == 0 {
		return []*entity.Room{}, 0, nil
	}

	// Build final query with pagination
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, r.rental_type_id, 
			r.rate_id, r.rate, r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification, rt.name as rental_type
	` + baseQuery + whereStr + `
		ORDER BY r.name
		LIMIT $` + strconv.Itoa(argPosition) + ` OFFSET $` + strconv.Itoa(argPosition+1)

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
			&room.RentalTypeID,
			&room.RateID,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
			&room.Classification,
			&room.RentalType,
		)
		if err != nil {
			return nil, 0, err
		}

		// Get room amenities
		amenities, err := r.GetRoomAmenities(ctx, room.ID)
		if err == nil {
			room.Amenities = amenities
		}

		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

// GetRoomsByGender retrieves rooms filtered by gender-specific classification
func (r *RoomRepository) GetRoomsByGender(ctx context.Context, gender string, page, limit int) ([]*entity.Room, int, error) {
	var classification string

	// Map gender parameter to classification name
	switch gender {
	case "L":
		classification = "laki_laki"
	case "P":
		classification = "perempuan"
	default:
		// If gender is not L or P, return all rooms
		return r.GetRooms(ctx, "", "", page, limit)
	}

	return r.GetRooms(ctx, classification, "", page, limit)
}

// Helper function to check if any image is marked as primary
func hasPrimaryImage(images []*entity.RoomImage) bool {
	for _, img := range images {
		if img.IsPrimary {
			return true
		}
	}
	return false
}

// CreateRoom creates a new room
func (r *RoomRepository) CreateRoom(ctx context.Context, room *entity.Room) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get rate for the classification and rental type
	var rateID int
	var rate float64
	err = tx.QueryRowContext(ctx, `
		SELECT rate_id, rate FROM room_rates 
		WHERE classification_id = $1 AND rental_type_id = $2
	`, room.ClassificationID, room.RentalTypeID).Scan(&rateID, &rate)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// If no rate found, use default rate from room
	if errors.Is(err, sql.ErrNoRows) {
		rateID = 0 // Use NULL for rate_id
	} else {
		room.RateID = rateID
		room.Rate = rate
	}

	// Insert the room
	err = tx.QueryRowContext(ctx, `
		INSERT INTO rooms (
			name, classification_id, rental_type_id, 
			rate_id, rate, capacity, description
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING room_id, created_at, updated_at
	`,
		room.Name,
		room.ClassificationID,
		room.RentalTypeID,
		sql.NullInt32{Int32: int32(rateID), Valid: rateID > 0},
		room.Rate,
		room.Capacity,
		room.Description,
	).Scan(&room.ID, &room.CreatedAt, &room.UpdatedAt)
	if err != nil {
		return err
	}

	// If amenities are provided, add them
	if len(room.Amenities) > 0 {
		for _, amenity := range room.Amenities {
			amenity.RoomID = room.ID
			_, err := tx.ExecContext(ctx, `
				INSERT INTO room_amenities (room_id, name, custom_feature_name, description, quantity)
				VALUES ($1, $2, $3, $4, $5)
			`, amenity.RoomID, amenity.Name, amenity.CustomFeatureName, amenity.Description, amenity.Quantity)
			if err != nil {
				return err
			}
		}
	}

	// If images are provided, add them
	if len(room.Images) > 0 {
		for i, image := range room.Images {
			image.RoomID = room.ID

			// Only the first image or explicitly marked image can be primary
			if i == 0 && !hasPrimaryImage(room.Images) {
				image.IsPrimary = true
			}

			// If this is set as primary, unset other primary images
			if image.IsPrimary {
				_, err = tx.ExecContext(ctx, `
					UPDATE room_images SET is_primary = false WHERE room_id = $1
				`, room.ID)
				if err != nil {
					return err
				}
			}

			// Insert the image
			err = tx.QueryRowContext(ctx, `
				INSERT INTO room_images (room_id, image_data, image_name, content_type, file_size, is_primary)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING image_id, uploaded_at
			`,
				image.RoomID,
				image.ImageData,
				image.ImageName,
				image.ContentType,
				len(image.ImageData),
				image.IsPrimary,
			).Scan(&image.ImageID, &image.UploadedAt)

			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// UpdateRoom updates an existing room
func (r *RoomRepository) UpdateRoom(ctx context.Context, room *entity.Room) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get rate for the classification and rental type if they've changed
	var rateID int
	var rate float64
	err = tx.QueryRowContext(ctx, `
		SELECT rate_id, rate FROM room_rates 
		WHERE classification_id = $1 AND rental_type_id = $2
	`, room.ClassificationID, room.RentalTypeID).Scan(&rateID, &rate)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// If no rate found, use room's specified rate
	if !errors.Is(err, sql.ErrNoRows) {
		room.RateID = rateID
		room.Rate = rate
	}

	// Update the room
	result, err := tx.ExecContext(ctx, `
		UPDATE rooms SET 
			name = $1, 
			classification_id = $2, 
			rental_type_id = $3, 
			rate_id = $4, 
			rate = $5, 
			capacity = $6, 
			description = $7,
			updated_at = NOW()
		WHERE room_id = $8
	`,
		room.Name,
		room.ClassificationID,
		room.RentalTypeID,
		sql.NullInt32{Int32: int32(rateID), Valid: rateID > 0},
		room.Rate,
		room.Capacity,
		room.Description,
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
	// If amenities are provided, update them
	if len(room.Amenities) > 0 {
		// First delete existing amenities
		_, err = tx.ExecContext(ctx, `DELETE FROM room_amenities WHERE room_id = $1`, room.ID)
		if err != nil {
			return err
		}

		// Then insert the new ones
		for _, amenity := range room.Amenities {
			amenity.RoomID = room.ID
			_, err := tx.ExecContext(ctx, `
				INSERT INTO room_amenities (room_id, name, custom_feature_name, description, quantity)
				VALUES ($1, $2, $3, $4, $5)
			`, amenity.RoomID, amenity.Name, amenity.CustomFeatureName, amenity.Description, amenity.Quantity)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// DeleteRoom deletes a room by ID
func (r *RoomRepository) DeleteRoom(ctx context.Context, id int) error {
	// Check if room is referenced in any bookings
	var bookingCount int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM bookings WHERE room_id = $1
	`, id).Scan(&bookingCount)

	if err != nil {
		return err
	}

	if bookingCount > 0 {
		return errors.New("cannot delete room that is referenced in bookings")
	}

	// Delete the room (will cascade delete amenities due to FK constraint)
	result, err := r.db.ExecContext(ctx, `DELETE FROM rooms WHERE room_id = $1`, id)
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

// GetRoomAmenities gets all amenities for a room
func (r *RoomRepository) GetRoomAmenities(ctx context.Context, roomID int) ([]*entity.RoomAmenity, error) {
	query := `
		SELECT room_id, name, custom_feature_name, description, quantity, added_at
		FROM room_amenities 
		WHERE room_id = $1
		ORDER BY added_at
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var amenities []*entity.RoomAmenity
	for rows.Next() {
		amenity := &entity.RoomAmenity{}

		err := rows.Scan(
			&amenity.RoomID,
			&amenity.Name,
			&amenity.CustomFeatureName,
			&amenity.Description,
			&amenity.Quantity,
			&amenity.AddedAt,
		)

		if err != nil {
			return nil, err
		}
		amenities = append(amenities, amenity)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return amenities, nil
}

// AddRoomAmenity adds an amenity to a room
func (r *RoomRepository) AddRoomAmenity(ctx context.Context, amenity *entity.RoomAmenity) error {
	// Verify the room exists
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rooms WHERE room_id = $1`, amenity.RoomID).Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		return errors.New("room not found")
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO room_amenities (room_id, name, custom_feature_name, description, quantity)
		VALUES ($1, $2, $3, $4, $5)
	`, amenity.RoomID, amenity.Name, amenity.CustomFeatureName, amenity.Description, amenity.Quantity)

	return err
}

// UpdateRoomAmenity updates a room amenity quantity
func (r *RoomRepository) UpdateRoomAmenity(ctx context.Context, roomID int, amenityName string, quantity int) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE room_amenities 
		SET quantity = $3
		WHERE room_id = $1 AND name = $2
	`, roomID, amenityName, quantity)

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

// RemoveRoomAmenity removes an amenity from a room
func (r *RoomRepository) RemoveRoomAmenity(ctx context.Context, roomID int, amenityName string) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM room_amenities 
		WHERE room_id = $1 AND name = $2
	`, roomID, amenityName)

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

// ============================================================================
// ROOM IMAGE METHODS
// ============================================================================

// GetRoomImages gets all images for a room (WITH binary data for preview)
func (r *RoomRepository) GetRoomImages(ctx context.Context, roomID int) ([]*entity.RoomImage, error) {
	query := `
		SELECT image_id, room_id, image_data, image_name, content_type, file_size, is_primary, uploaded_at
		FROM room_images 
		WHERE room_id = $1 
		ORDER BY is_primary DESC, uploaded_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []*entity.RoomImage
	for rows.Next() {
		image := &entity.RoomImage{}
		err := rows.Scan(
			&image.ImageID,
			&image.RoomID,
			&image.ImageData, // Now includes binary data
			&image.ImageName,
			&image.ContentType,
			&image.FileSize,
			&image.IsPrimary,
			&image.UploadedAt,
		)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return images, nil
}

// GetRoomImageByID gets a single room image with binary data
func (r *RoomRepository) GetRoomImageByID(ctx context.Context, imageID int) (*entity.RoomImage, error) {
	query := `
		SELECT image_id, room_id, image_data, image_name, content_type, file_size, is_primary, uploaded_at
		FROM room_images 
		WHERE image_id = $1
	`

	image := &entity.RoomImage{}
	err := r.db.QueryRowContext(ctx, query, imageID).Scan(
		&image.ImageID,
		&image.RoomID,
		&image.ImageData,
		&image.ImageName,
		&image.ContentType,
		&image.FileSize,
		&image.IsPrimary,
		&image.UploadedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("room image not found")
		}
		return nil, err
	}

	return image, nil
}

// AddRoomImage adds a new image to a room
func (r *RoomRepository) AddRoomImage(ctx context.Context, image *entity.RoomImage) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// If this is set as primary, unset other primary images for this room
	if image.IsPrimary {
		_, err = tx.ExecContext(ctx, `
			UPDATE room_images SET is_primary = false WHERE room_id = $1
		`, image.RoomID)
		if err != nil {
			return err
		}
	}

	// Insert the new image
	err = tx.QueryRowContext(ctx, `
		INSERT INTO room_images (room_id, image_data, image_name, content_type, file_size, is_primary)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING image_id, uploaded_at
	`,
		image.RoomID,
		image.ImageData,
		image.ImageName,
		image.ContentType,
		image.FileSize,
		image.IsPrimary,
	).Scan(&image.ImageID, &image.UploadedAt)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteRoomImage deletes a room image
func (r *RoomRepository) DeleteRoomImage(ctx context.Context, imageID int) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM room_images WHERE image_id = $1
	`, imageID)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("room image not found")
	}

	return nil
}

// SetPrimaryRoomImage sets an image as the primary image for a room
func (r *RoomRepository) SetPrimaryRoomImage(ctx context.Context, imageID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get the room ID for this image
	var roomID int
	err = tx.QueryRowContext(ctx, `
		SELECT room_id FROM room_images WHERE image_id = $1
	`, imageID).Scan(&roomID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("room image not found")
		}
		return err
	}

	// Unset all primary images for this room
	_, err = tx.ExecContext(ctx, `
		UPDATE room_images SET is_primary = false WHERE room_id = $1
	`, roomID)
	if err != nil {
		return err
	}

	// Set the specified image as primary
	result, err := tx.ExecContext(ctx, `
		UPDATE room_images SET is_primary = true WHERE image_id = $1
	`, imageID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("room image not found")
	}

	return tx.Commit()
}

// ============================================================================

// GetRoomRates gets rates for specific classifications and rental types
func (r *RoomRepository) GetRoomRates(ctx context.Context, classificationID, rentalTypeID int) ([]*entity.RoomRate, error) {
	query := `
		SELECT 
			rr.rate_id, rr.classification_id, rr.rental_type_id, rr.rate,
			rc.name as classification_name, 
			rt.name as rental_type_name
		FROM room_rates rr
		JOIN room_classifications rc ON rr.classification_id = rc.classification_id
		JOIN rental_types rt ON rr.rental_type_id = rt.rental_type_id
	`

	args := []interface{}{}
	whereClause := []string{}

	if classificationID > 0 {
		whereClause = append(whereClause, "rr.classification_id = $1")
		args = append(args, classificationID)
	}

	if rentalTypeID > 0 {
		paramNum := len(args) + 1
		whereClause = append(whereClause, fmt.Sprintf("rr.rental_type_id = $%d", paramNum))
		args = append(args, rentalTypeID)
	}

	if len(whereClause) > 0 {
		query += " WHERE " + strings.Join(whereClause, " AND ")
	}

	query += " ORDER BY rc.name, rt.name"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rates []*entity.RoomRate
	for rows.Next() {
		rate := &entity.RoomRate{
			Classification: &entity.RoomClassification{},
			RentalType:     &entity.RentalType{},
		}

		err := rows.Scan(
			&rate.RateID,
			&rate.ClassificationID,
			&rate.RentalTypeID,
			&rate.Rate,
			&rate.Classification.Name,
			&rate.RentalType.Name,
		)

		if err != nil {
			return nil, err
		}

		// Set the ID fields directly with the correct field names
		rate.Classification.ClassificationID = int(rate.ClassificationID) // Convert to int explicitly
		rate.RentalType.RentalTypeID = rate.RentalTypeID

		rates = append(rates, rate)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return rates, nil
}

// Add struct for room occupant data
type RoomOccupant struct {
	BookingID int       `db:"booking_id"`
	TenantID  int       `db:"tenant_id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Gender    string    `db:"gender"`
	CheckIn   time.Time `db:"check_in"`
	CheckOut  time.Time `db:"check_out"`
	Status    string    `db:"status"`
}

// GetRoomWithDetails gets a room by ID including classification, rental type, amenities, and occupants
func (r *RoomRepository) GetRoomWithDetails(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, r.rental_type_id, 
			r.rate_id, r.rate, r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification, rt.name as rental_type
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
		&room.RentalTypeID,
		&room.RateID,
		&room.Rate,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
		&room.Classification,
		&room.RentalType,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("room not found")
		}
		return nil, err
	}

	// Get room amenities
	amenities, err := r.GetRoomAmenities(ctx, room.ID)
	if err == nil {
		room.Amenities = amenities
	}

	// After getting the room, fetch its occupants
	occupants, err := r.getRoomOccupants(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error fetching room occupants: %w", err)
	}

	room.Occupants = occupants
	return room, nil
}

// getRoomOccupants gets active occupants for a specific room
func (r *RoomRepository) getRoomOccupants(ctx context.Context, roomID int) ([]*entity.RoomOccupant, error) {
	query := `
		SELECT 
			b.booking_id,
			t.tenant_id,
			u.full_name AS name,
			u.email,
			t.gender,
			b.check_in,
			b.check_out,
			b.status,
			COALESCE(
				(CASE 
					WHEN SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) >= b.total_amount THEN 'paid'
					WHEN SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) > 0 THEN 'partially_paid'
					ELSE 'unpaid'
				END),
				'unpaid'
			) as payment_status
		FROM 
			bookings b
		JOIN 
			tenants t ON b.tenant_id = t.tenant_id
		JOIN
			users u ON t.user_id = u.user_id
		LEFT JOIN
			payments p ON b.booking_id = p.booking_id
		WHERE 
			b.room_id = $1 
			AND b.status IN ('approved', 'completed')
			AND (b.check_out >= CURRENT_DATE OR b.status = 'approved')
		GROUP BY 
			b.booking_id, t.tenant_id, u.full_name, u.email, t.gender, b.check_in, b.check_out, b.status
		ORDER BY 
			b.check_in ASC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var occupants []*entity.RoomOccupant
	for rows.Next() {
		occupant := &entity.RoomOccupant{}
		err := rows.Scan(
			&occupant.BookingID,
			&occupant.TenantID,
			&occupant.Name,
			&occupant.Email,
			&occupant.Gender,
			&occupant.CheckIn,
			&occupant.CheckOut,
			&occupant.Status,
			&occupant.PaymentStatus,
		)
		if err != nil {
			return nil, err
		}
		occupants = append(occupants, occupant)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return occupants, nil
}

// ListRooms gets a list of rooms with filters including occupants
func (r *RoomRepository) ListRooms(ctx context.Context, params *entity.RoomQueryParams) ([]*entity.Room, int, error) {
	// Apply sensible defaults
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 10
	}

	offset := (params.Page - 1) * params.Limit

	// Build query with optional filters
	whereClause := []string{}
	args := []interface{}{}
	argPosition := 1

	baseQuery := `
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
	`

	// Only add filter if not empty
	if params.Classification != "" {
		whereClause = append(whereClause, "rc.name = $"+strconv.Itoa(argPosition))
		args = append(args, params.Classification)
		argPosition++
	}

	if params.RentalType != "" {
		whereClause = append(whereClause, "rt.name = $"+strconv.Itoa(argPosition))
		args = append(args, params.RentalType)
		argPosition++
	}

	// Construct where clause if filters are applied
	whereStr := ""
	if len(whereClause) > 0 {
		whereStr = "WHERE " + strings.Join(whereClause, " AND ")
	}

	// Get total count
	countQuery := "SELECT COUNT(*) " + baseQuery + whereStr
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// If no results, return empty slice instead of null
	if total == 0 {
		return []*entity.Room{}, 0, nil
	}

	// Build final query with pagination
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, r.rental_type_id, 
			r.rate_id, r.rate, r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification, rt.name as rental_type
	` + baseQuery + whereStr + `
		ORDER BY r.name
		LIMIT $` + strconv.Itoa(argPosition) + ` OFFSET $` + strconv.Itoa(argPosition+1)

	args = append(args, params.Limit, offset)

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
			&room.RentalTypeID,
			&room.RateID,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
			&room.Classification,
			&room.RentalType,
		)
		if err != nil {
			return nil, 0, err
		}

		// Get room amenities
		amenities, err := r.GetRoomAmenities(ctx, room.ID)
		if err == nil {
			room.Amenities = amenities
		}

		// Get occupants for the room
		occupants, err := r.getRoomOccupants(ctx, room.ID)
		if err == nil {
			room.Occupants = occupants
		}

		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

// ListRoomsWithOccupants gets a list of rooms including occupants
func (r *RoomRepository) ListRoomsWithOccupants(ctx context.Context, params *entity.RoomQueryParams) ([]*entity.Room, int, error) {
	// Get rooms with basic details
	rooms, total, err := r.ListRooms(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	// Fetch occupants for each room
	for _, room := range rooms {
		occupants, err := r.getRoomOccupants(ctx, room.ID)
		if err != nil {
			// Log error but continue with other rooms
			log.Printf("Error fetching occupants for room %d: %v", room.ID, err)
			continue
		}
		room.Occupants = occupants
	}

	return rooms, total, nil
}

// GetRoomStats retrieves room statistics
func (r *RoomRepository) GetRoomStats(ctx context.Context) (*entity.RoomStats, error) {
	stats := &entity.RoomStats{
		ClassificationBreakdown: make(map[string]int),
		RentalTypeBreakdown:     make(map[string]int),
	}

	// Get total rooms count
	var totalRooms int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM rooms").Scan(&totalRooms)
	if err != nil {
		return nil, fmt.Errorf("failed to get total rooms count: %w", err)
	}
	stats.TotalRooms = totalRooms

	// Get room status breakdown (available, occupied, maintenance)
	// For now, we'll consider rooms with active bookings as occupied
	var occupiedRooms int
	occupiedQuery := `
		SELECT COUNT(DISTINCT r.room_id) 
		FROM rooms r
		INNER JOIN bookings b ON r.room_id = b.room_id
		WHERE b.status = 'approved' 
		AND b.check_in_date <= NOW() 
		AND b.check_out_date >= NOW()
	`
	err = r.db.QueryRowContext(ctx, occupiedQuery).Scan(&occupiedRooms)
	if err != nil {
		return nil, fmt.Errorf("failed to get occupied rooms count: %w", err)
	}
	stats.OccupiedRooms = occupiedRooms

	// For simplicity, assume no rooms are in maintenance for now
	stats.MaintenanceRooms = 0
	stats.AvailableRooms = totalRooms - occupiedRooms - stats.MaintenanceRooms

	// Calculate occupancy rate
	if totalRooms > 0 {
		stats.OccupancyRate = float64(occupiedRooms) / float64(totalRooms) * 100
	}

	// Get classification breakdown
	classificationQuery := `
		SELECT rc.name, COUNT(r.room_id) 
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		GROUP BY rc.name
	`
	rows, err := r.db.QueryContext(ctx, classificationQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get classification breakdown: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var classification string
		var count int
		if err := rows.Scan(&classification, &count); err != nil {
			return nil, fmt.Errorf("failed to scan classification breakdown: %w", err)
		}
		stats.ClassificationBreakdown[classification] = count
	}

	// Get rental type breakdown
	rentalTypeQuery := `
		SELECT rt.name, COUNT(r.room_id) 
		FROM rooms r
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		GROUP BY rt.name
	`
	rows, err = r.db.QueryContext(ctx, rentalTypeQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get rental type breakdown: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var rentalType string
		var count int
		if err := rows.Scan(&rentalType, &count); err != nil {
			return nil, fmt.Errorf("failed to scan rental type breakdown: %w", err)
		}
		stats.RentalTypeBreakdown[rentalType] = count
	}

	// Get average rate
	var avgRate sql.NullFloat64
	err = r.db.QueryRowContext(ctx, "SELECT AVG(rate) FROM rooms").Scan(&avgRate)
	if err != nil {
		return nil, fmt.Errorf("failed to get average rate: %w", err)
	}
	if avgRate.Valid {
		stats.AverageRate = avgRate.Float64
	}

	return stats, nil
}
