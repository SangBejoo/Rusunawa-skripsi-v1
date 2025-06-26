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

// GetRoomByID retrieves a room by ID - Updated for Dynamic Rate System
func (r *RoomRepository) GetRoomByID(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, r.capacity, r.description, 
			r.is_available, r.created_at, r.updated_at,
			rc.name as classification
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`

	room := &entity.Room{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.ClassificationID,
		&room.Capacity,
		&room.Description,
		&room.IsAvailable,
		&room.CreatedAt,
		&room.UpdatedAt,
		&room.Classification,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get room by ID: %w", err)
	}

	return room, nil
}

// GetByID retrieves a room by ID without occupants - Updated for Dynamic Rate System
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
	`

	// Only add filter if not empty
	if classification != "" {
		whereClause = append(whereClause, "rc.name = $"+strconv.Itoa(argPosition))
		args = append(args, classification)
		argPosition++
	}

	// Note: rentalType parameter is ignored since rental type is now per-booking, not per-room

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
			r.room_id, r.name, r.classification_id, 
			r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification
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
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
			&room.Classification,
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

	// Insert the room (no static rates - only gender classification)
	err = tx.QueryRowContext(ctx, `
		INSERT INTO rooms (
			name, classification_id, capacity, description, is_available
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING room_id, created_at, updated_at
	`,
		room.Name,
		room.ClassificationID,
		room.Capacity,
		room.Description,
		room.IsAvailable,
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

	// Update the room (no static rates - only gender classification)
	result, err := tx.ExecContext(ctx, `
		UPDATE rooms SET 
			name = $1, 
			classification_id = $2, 
			capacity = $3, 
			description = $4,
			updated_at = NOW()
		WHERE room_id = $5
	`,
		room.Name,
		room.ClassificationID,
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

// GetRoomWithDetails gets a room by ID including classification and amenities
func (r *RoomRepository) GetRoomWithDetails(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT 
			r.room_id, r.name, r.classification_id, 
			r.capacity, r.description, r.is_available,
			r.created_at, r.updated_at,
			rc.name as classification
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`

	room := &entity.Room{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.ClassificationID,
		&room.Capacity,
		&room.Description,
		&room.IsAvailable,
		&room.CreatedAt,
		&room.UpdatedAt,
		&room.Classification,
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
	`

	// Only add filter if not empty
	if params.Classification != "" {
		whereClause = append(whereClause, "rc.name = $"+strconv.Itoa(argPosition))
		args = append(args, params.Classification)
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
			r.room_id, r.name, r.classification_id, 
			r.capacity, r.description, 
			r.created_at, r.updated_at,
			rc.name as classification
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
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
			&room.Classification,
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

// ============================================================================
// DYNAMIC RATE SYSTEM REPOSITORY METHODS - New Implementation
// ============================================================================

// GetDynamicRate calculates rate based on tenant type, room classification, and rental type
func (r *RoomRepository) GetDynamicRate(ctx context.Context, tenantID, roomID, rentalTypeID int) (*entity.DynamicRateResponse, error) {
	query := `
		SELECT 
			ttr.rate,
			tt.name as tenant_type,
			rc.name as room_classification,
			rt.name as rental_type
		FROM tenant_type_rates ttr
		JOIN tenant_types tt ON ttr.tenant_type_id = tt.type_id
		JOIN room_classifications rc ON ttr.classification_id = rc.classification_id
		JOIN rental_types rt ON ttr.rental_type_id = rt.rental_type_id
		JOIN tenants t ON t.type_id = tt.type_id
		JOIN rooms room ON room.classification_id = rc.classification_id
		WHERE t.tenant_id = $1 
		AND room.room_id = $2 
		AND rt.rental_type_id = $3
		AND ttr.is_active = TRUE
	`

	response := &entity.DynamicRateResponse{}
	err := r.db.QueryRowContext(ctx, query, tenantID, roomID, rentalTypeID).Scan(
		&response.Rate,
		&response.TenantType,
		&response.RoomClassification,
		&response.RentalType,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no rate found for tenant %d, room %d, rental type %d", tenantID, roomID, rentalTypeID)
		}
		return nil, fmt.Errorf("failed to get dynamic rate: %w", err)
	}

	return response, nil
}

// ============================================================================
// ENHANCED DYNAMIC RATE CALCULATION - Perfect Implementation
// ============================================================================

// GetDynamicRateByTenantAndRoom calculates rate based on tenant type and room classification
// This replaces the old static rate system with a fully dynamic approach
func (r *RoomRepository) GetDynamicRateByTenantAndRoom(ctx context.Context, tenantID, roomID, rentalTypeID int) (*entity.DynamicRateResponse, error) {
	// Get tenant type and room classification in one query
	query := `
		SELECT 
			t.tenant_id,
			tt.name as tenant_type,
			r.room_id,
			rc.name as room_classification,
			rt.name as rental_type,
			r.name as room_name
		FROM tenants t
		JOIN tenant_types tt ON t.type_id = tt.type_id
		JOIN rooms r ON r.room_id = $2
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON rt.rental_type_id = $3
		WHERE t.tenant_id = $1
	`

	var tenantIDResult int
	var tenantType, roomClassification, rentalType, roomName string
	var roomIDResult int

	err := r.db.QueryRowContext(ctx, query, tenantID, roomID, rentalTypeID).Scan(
		&tenantIDResult,
		&tenantType,
		&roomIDResult,
		&roomClassification,
		&rentalType,
		&roomName,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tenant %d, room %d, or rental type %d not found", tenantID, roomID, rentalTypeID)
		}
		return nil, fmt.Errorf("failed to get tenant and room info: %w", err)
	}

	// Calculate rate based on your exact pricing logic
	rate := r.calculateDynamicRate(tenantType, roomClassification, rentalType)
	if rate == 0 {
		return nil, fmt.Errorf("no rate defined for tenant type '%s', room classification '%s', rental type '%s'",
			tenantType, roomClassification, rentalType)
	}
	response := &entity.DynamicRateResponse{
		Rate:               rate,
		TenantType:         tenantType,
		RoomClassification: roomClassification,
		RentalType:         rentalType,
	}

	return response, nil
}

// calculateDynamicRate implements your exact pricing logic
func (r *RoomRepository) calculateDynamicRate(tenantType, roomClassification, rentalType string) float64 {
	// Your exact pricing structure:
	switch tenantType {
	case "mahasiswa":
		switch roomClassification {
		case "laki_laki":
			switch rentalType {
			case "bulanan":
				return 300000 // Rp. 300.000/bulan
			case "harian":
				return 100000 // Rp. 100.000/hari
			}
		case "perempuan":
			switch rentalType {
			case "bulanan":
				return 350000 // Rp. 350.000/bulan
			case "harian":
				return 100000 // Rp. 100.000/hari
			}
		case "VIP":
			// VIP rooms not available for mahasiswa
			return 0
		case "ruang_rapat":
			if rentalType == "harian" {
				return 500000 // Rp. 500.000/hari
			}
			// No monthly rate for meeting rooms
			return 0
		}
	case "non_mahasiswa":
		switch roomClassification {
		case "laki_laki", "perempuan":
			switch rentalType {
			case "bulanan":
				return 500000 // Rp. 500.000/bulan
			case "harian":
				return 150000 // Rp. 150.000/hari
			}
		case "VIP":
			switch rentalType {
			case "bulanan":
				return 500000 // Rp. 500.000/bulan
			case "harian":
				return 150000 // Rp. 150.000/hari
			}
		case "ruang_rapat":
			if rentalType == "harian" {
				return 500000 // Rp. 500.000/hari
			}
			// No monthly rate for meeting rooms
			return 0
		}
	}

	// No rate found
	return 0
}

// GetAvailableRatesForTenantDynamic gets all available rates for a tenant with dynamic calculation
func (r *RoomRepository) GetAvailableRatesForTenantDynamic(ctx context.Context, tenantID int) ([]*entity.DynamicRateResponse, error) {
	// Get tenant type
	var tenantType string
	err := r.db.QueryRowContext(ctx, `
		SELECT tt.name 
		FROM tenants t 
		JOIN tenant_types tt ON t.type_id = tt.type_id 
		WHERE t.tenant_id = $1
	`, tenantID).Scan(&tenantType)

	if err != nil {
		return nil, fmt.Errorf("failed to get tenant type: %w", err)
	}

	// Get all room classifications and rental types
	query := `
		SELECT 
			rc.classification_id,
			rc.name as classification_name,
			rt.rental_type_id,
			rt.name as rental_type_name
		FROM room_classifications rc
		CROSS JOIN rental_types rt
		ORDER BY rc.name, rt.name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get classifications and rental types: %w", err)
	}
	defer rows.Close()

	var rates []*entity.DynamicRateResponse
	for rows.Next() {
		var classificationID, rentalTypeID int
		var classificationName, rentalTypeName string

		err := rows.Scan(&classificationID, &rentalTypeID, &classificationName, &rentalTypeName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Calculate dynamic rate
		rate := r.calculateDynamicRate(tenantType, classificationName, rentalTypeName)

		// Only include if rate is available
		if rate > 0 {
			dynamicRate := &entity.DynamicRateResponse{
				Rate:               rate,
				TenantType:         tenantType,
				RoomClassification: classificationName,
				RentalType:         rentalTypeName,
			}
			rates = append(rates, dynamicRate)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return rates, nil
}

// CalculateBookingCost calculates total booking cost with detailed breakdown
func (r *RoomRepository) CalculateBookingCost(ctx context.Context, tenantID, roomID, rentalTypeID int, checkIn, checkOut time.Time) (*entity.BookingCostCalculation, error) {
	// First get the dynamic rate using new method
	dynamicRate, err := r.GetDynamicRateByTenantAndRoom(ctx, tenantID, roomID, rentalTypeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get dynamic rate: %w", err)
	}

	// Get room details
	roomQuery := `
		SELECT r.name, rc.name as classification
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`

	var roomName, classification string
	err = r.db.QueryRowContext(ctx, roomQuery, roomID).Scan(&roomName, &classification)
	if err != nil {
		return nil, fmt.Errorf("failed to get room details: %w", err)
	}
	// Calculate duration based on rental type
	var durationCount int
	switch dynamicRate.RentalType {
	case "harian":
		durationCount = int(checkOut.Sub(checkIn).Hours()/24) + 1 // Include both check-in and check-out days
	case "bulanan":
		// Calculate months between dates
		months := 0
		current := checkIn
		for current.Before(checkOut) {
			current = current.AddDate(0, 1, 0)
			months++
		}
		if months == 0 {
			months = 1 // Minimum 1 month
		}
		durationCount = months
	default:
		return nil, fmt.Errorf("unsupported rental type: %s", dynamicRate.RentalType)
	}

	totalAmount := dynamicRate.Rate * float64(durationCount)

	calculation := &entity.BookingCostCalculation{
		TenantID:       tenantID,
		RoomID:         roomID,
		RentalTypeID:   rentalTypeID,
		CheckIn:        checkIn,
		CheckOut:       checkOut,
		BaseRate:       dynamicRate.Rate,
		DurationCount:  durationCount,
		TotalAmount:    totalAmount,
		TenantType:     dynamicRate.TenantType,
		RoomName:       roomName,
		Classification: classification,
		RentalType:     dynamicRate.RentalType,
	}

	return calculation, nil
}

// GetAvailableCapacity checks if room has available capacity for given date range
func (r *RoomRepository) GetAvailableCapacity(ctx context.Context, roomID int, checkIn, checkOut time.Time) (availableCapacity int, err error) {
	query := `
		SELECT 
			r.capacity,
			COALESCE(COUNT(b.booking_id), 0) as current_bookings
		FROM rooms r
		LEFT JOIN bookings b ON r.room_id = b.room_id 
			AND b.status IN ('approved', 'completed')
			AND (
				(b.check_in <= $2 AND b.check_out > $2) OR  -- Booking starts before or on check-in and ends after check-in
				(b.check_in < $3 AND b.check_out >= $3) OR  -- Booking starts before check-out and ends on or after check-out  
				(b.check_in >= $2 AND b.check_out <= $3)    -- Booking is completely within the requested period
			)
		WHERE r.room_id = $1
		GROUP BY r.capacity
	`

	var capacity, currentBookings int
	err = r.db.QueryRowContext(ctx, query, roomID, checkIn, checkOut).Scan(&capacity, &currentBookings)
	if err != nil {
		return 0, fmt.Errorf("failed to get room capacity info: %w", err)
	}

	availableCapacity = capacity - currentBookings
	if availableCapacity < 0 {
		availableCapacity = 0
	}

	return availableCapacity, nil
}

// IsRoomAvailableForBooking checks if room can accommodate one more booking for given dates
func (r *RoomRepository) IsRoomAvailableForBooking(ctx context.Context, roomID int, checkIn, checkOut time.Time) (bool, error) {
	availableCapacity, err := r.GetAvailableCapacity(ctx, roomID, checkIn, checkOut)
	if err != nil {
		return false, err
	}

	return availableCapacity > 0, nil
}
