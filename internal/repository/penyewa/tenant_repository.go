package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type TenantRepository struct {
	db *sql.DB
}

func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{
		db: db,
	}
}

// Create inserts a new tenant into the database
func (r *TenantRepository) Create(ctx context.Context, tenant *entity.Tenant) error {
	// Set created and updated timestamps if not provided
	if tenant.CreatedAt.IsZero() {
		tenant.CreatedAt = time.Now()
		tenant.UpdatedAt = time.Now()
	}

	// Get tenant type ID
	var typeID int
	switch tenant.TenantType {
	case "mahasiswa":
		typeID = 1
	case "non_mahasiswa":
		typeID = 2
	default:
		return errors.New("invalid tenant type")
	}

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Create a user first (tenant is linked to a user)
	var userID int
	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO users (role_id, full_name, email, password_hash, created_at, updated_at) 
		 VALUES ((SELECT role_id FROM roles WHERE name = 'penyewa'), $1, $2, $3, $4, $5) 
		 RETURNING user_id`,
		tenant.Name,
		tenant.Email,
		tenant.Password,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	).Scan(&userID)

	if err != nil {
		log.Printf("Error creating user: %v", err)
		return err
	}

	log.Printf("Created user with ID: %d for tenant: %s", userID, tenant.Email)

	// Now create the tenant record linked to the user
	var tenantID int

	// Handle NIM - set to NULL if empty (for non-mahasiswa)
	var nimValue interface{}
	if tenant.HasNIM() {
		nimValue = tenant.GetNIMValue()
	} else {
		nimValue = nil
	}

	// Handle Jurusan - set to NULL if empty (for non-mahasiswa)
	var jurusanValue interface{}
	if tenant.Jurusan != "" {
		jurusanValue = tenant.Jurusan
	} else {
		jurusanValue = nil
	}

	err = tx.QueryRowContext(
		ctx, `INSERT INTO tenants (
		 user_id, type_id, gender, phone, address, nim, 
		 home_latitude, home_longitude, is_afirmasi, jurusan,
		 created_at, updated_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 RETURNING tenant_id`,
		userID,
		typeID,
		tenant.Gender,
		tenant.Phone,
		tenant.Address,
		nimValue,
		tenant.HomeLatitude,
		tenant.HomeLongitude,
		tenant.IsAfirmasi,
		jurusanValue,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	).Scan(&tenantID)

	if err != nil {
		log.Printf("Error creating tenant: %v", err)
		return err
	}

	log.Printf("Created tenant with ID: %d for user ID: %d", tenantID, userID)

	// Update the tenant with the user_id and tenant_id
	tenant.UserID = userID
	tenant.ID = tenantID
	tenant.TypeID = typeID

	// Calculate distance to campus after tenant is created
	if tenant.HomeLatitude != 0 && tenant.HomeLongitude != 0 {
		// Update the database with distance
		distanceQuery := `
			UPDATE tenants
			SET distance_to_campus = (
				SELECT earth_distance(
					ll_to_earth($1, $2),
					ll_to_earth(latitude, longitude)
				) / 1000
				FROM campus_locations
				WHERE is_default = true
				LIMIT 1
			)
			WHERE tenant_id = $3
			RETURNING distance_to_campus
		`
		var distance float64
		err := tx.QueryRowContext(ctx, distanceQuery,
			tenant.HomeLatitude, tenant.HomeLongitude, tenantID).Scan(&distance)

		if err == nil {
			tenant.DistanceToCampus = distance
			log.Printf("Updated distance to campus for tenant %d: %.2f km", tenantID, distance)
		} else {
			log.Printf("Error calculating distance to campus: %v", err)
		}
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(ctx context.Context, id int) (*entity.Tenant, error) {
	query := `
        SELECT 
            t.tenant_id, t.user_id, t.type_id, t.gender, t.phone, 
            t.address, t.nim, t.home_latitude, t.home_longitude, 
            t.distance_to_campus, t.is_afirmasi, t.jurusan,
            t.created_at, t.updated_at,
            u.full_name, u.email, u.password_hash, u.role_id, 
            u.created_at as user_created_at, u.updated_at as user_updated_at,
            tt.name as tenant_type,
            r.name as role_name,
            t.is_verified -- Added is_verified
        FROM tenants t
        INNER JOIN users u ON t.user_id = u.user_id
        INNER JOIN tenant_types tt ON t.type_id = tt.type_id
        INNER JOIN roles r ON u.role_id = r.role_id
        WHERE t.tenant_id = $1
    `
	tenant := &entity.Tenant{}
	var roleID int
	var roleName string
	// Handle potential NULL values for nullable fields
	var nim sql.NullString
	var jurusan sql.NullString
	var homeLatitude, homeLongitude, distanceToCampus sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.TypeID,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&nim, // Scan into sql.NullString
		&homeLatitude,
		&homeLongitude,
		&distanceToCampus,
		&tenant.IsAfirmasi,
		&jurusan,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
		&tenant.Name,
		&tenant.Email,
		&tenant.Password,
		&roleID,
		&tenant.UserCreatedAt,
		&tenant.UserUpdatedAt,
		&tenant.TenantType,
		&roleName,
		&tenant.IsVerified, // Scan is_verified
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tenant not found with id %d", id)
		}
		return nil, err
	}

	// Assign values from nullable types
	tenant.NIM = nim // nim is already sql.NullString
	if jurusan.Valid {
		tenant.Jurusan = jurusan.String
	}
	if homeLatitude.Valid {
		tenant.HomeLatitude = homeLatitude.Float64
	}
	if homeLongitude.Valid {
		tenant.HomeLongitude = homeLongitude.Float64
	}
	if distanceToCampus.Valid {
		tenant.DistanceToCampus = distanceToCampus.Float64
	}

	// Store role information in tenant
	tenant.RoleID = roleID
	tenant.RoleName = roleName

	return tenant, nil
}

// GetByEmail retrieves a tenant by email address
func (r *TenantRepository) GetByEmail(ctx context.Context, email string) (*entity.Tenant, error) {
	query := `
        SELECT 
            t.tenant_id, t.user_id, t.type_id, t.gender, t.phone, 
            t.address, t.nim, t.home_latitude, t.home_longitude, 
            t.distance_to_campus, t.is_afirmasi, t.jurusan,
            t.created_at, t.updated_at,
            u.full_name, u.email, u.password_hash, u.role_id, 
            u.created_at as user_created_at, u.updated_at as user_updated_at,
            tt.name as tenant_type,
            r.name as role_name,
            t.is_verified -- Added is_verified
        FROM tenants t
        INNER JOIN users u ON t.user_id = u.user_id
        INNER JOIN tenant_types tt ON t.type_id = tt.type_id
        INNER JOIN roles r ON u.role_id = r.role_id
        WHERE u.email = $1
    `
	tenant := &entity.Tenant{}
	var roleID int
	var roleName string
	// Handle potential NULL values for nullable fields
	var nim sql.NullString
	var jurusan sql.NullString
	var homeLatitude, homeLongitude, distanceToCampus sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.TypeID,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&nim, // Scan into sql.NullString
		&homeLatitude,
		&homeLongitude,
		&distanceToCampus,
		&tenant.IsAfirmasi,
		&jurusan,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
		&tenant.Name,
		&tenant.Email,
		&tenant.Password,
		&roleID,
		&tenant.UserCreatedAt,
		&tenant.UserUpdatedAt,
		&tenant.TenantType,
		&roleName,
		&tenant.IsVerified, // Scan is_verified
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tenant not found with email %s", email)
		}
		return nil, err
	}
	// Assign values from nullable types
	tenant.NIM = nim // nim is already sql.NullString
	if jurusan.Valid {
		tenant.Jurusan = jurusan.String
	}
	if homeLatitude.Valid {
		tenant.HomeLatitude = homeLatitude.Float64
	}
	if homeLongitude.Valid {
		tenant.HomeLongitude = homeLongitude.Float64
	}
	if distanceToCampus.Valid {
		tenant.DistanceToCampus = distanceToCampus.Float64
	}

	// Store role information in tenant
	tenant.RoleID = roleID
	tenant.RoleName = roleName

	return tenant, nil
}

// Update updates tenant information
func (r *TenantRepository) Update(ctx context.Context, tenant *entity.Tenant) error {
	tenant.UpdatedAt = time.Now()

	// Start a transaction as we need to update both users and tenants tables
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Update user information
	_, err = tx.ExecContext(
		ctx,
		`UPDATE users SET 
			full_name = $1, 
			email = $2, 
			password_hash = $3, 
			updated_at = $4 
		WHERE user_id = $5`,
		tenant.Name,
		tenant.Email,
		tenant.Password,
		tenant.UpdatedAt,
		tenant.UserID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Get type_id from tenant_type
	var typeID int
	err = tx.QueryRowContext(
		ctx,
		`SELECT type_id FROM tenant_types WHERE name = $1`,
		tenant.TenantType,
	).Scan(&typeID)
	if err != nil {
		tx.Rollback()
		return err
	}
	// Update tenant information
	_, err = tx.ExecContext(
		ctx,
		`UPDATE tenants SET 
			type_id = $1,
			gender = $2,
			phone = $3,
			address = $4,
			is_afirmasi = $5,
			jurusan = $6,
			updated_at = $7
		WHERE tenant_id = $8`,
		typeID,
		tenant.Gender,
		tenant.Phone,
		tenant.Address,
		tenant.IsAfirmasi,
		tenant.Jurusan,
		tenant.UpdatedAt,
		tenant.ID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Delete removes a tenant by ID
func (r *TenantRepository) Delete(ctx context.Context, id int) error {
	// First, get the tenant to find the associated user_id
	tenant, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Delete the tenant first (foreign key constraints)
	_, err = tx.ExecContext(ctx, `DELETE FROM tenants WHERE tenant_id = $1`, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Then delete the associated user
	_, err = tx.ExecContext(ctx, `DELETE FROM users WHERE user_id = $1`, tenant.UserID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// UpdateTenantLocation updates the tenant's location and calculates distance to campus
func (r *TenantRepository) UpdateTenantLocation(ctx context.Context, tenantID int, latitude, longitude float64) error {
	// For debug logging

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will be ignored if tx.Commit() is called

	// Get the default campus location
	var campusLat, campusLong float64
	err = tx.QueryRowContext(ctx, `
        SELECT latitude, longitude
        FROM campus_locations
        WHERE is_default = true
        LIMIT 1
    `).Scan(&campusLat, &campusLong)
	if err != nil {
		return fmt.Errorf("error getting campus location: %w", err)
	}

	// Calculate distance using simple Haversine formula directly in Go
	// This avoids SQL type casting issues
	const earthRadiusKm = 6371.0

	lat1 := latitude * math.Pi / 180.0
	lon1 := longitude * math.Pi / 180.0
	lat2 := campusLat * math.Pi / 180.0
	lon2 := campusLong * math.Pi / 180.0

	dlon := lon2 - lon1
	dlat := lat2 - lat1

	a := math.Sin(dlat/2)*math.Sin(dlat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distanceKm := earthRadiusKm * c


	// Update tenant's location and distance
	_, err = tx.ExecContext(ctx, `
        UPDATE tenants
        SET home_latitude = $1,
            home_longitude = $2,
            distance_to_campus = $3,
            updated_at = $4
        WHERE tenant_id = $5
    `, latitude, longitude, distanceKm, time.Now(), tenantID)
	if err != nil {
		return fmt.Errorf("error updating tenant location: %w", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}


	return nil
}

// UpdateTenantNIM updates the tenant's NIM/Student ID with uniqueness validation
func (r *TenantRepository) UpdateTenantNIM(ctx context.Context, tenantID int, nim string) error {
	// Check if the new NIM already exists (excluding current tenant)
	if nim != "" {
		var count int
		checkQuery := `
			SELECT COUNT(*) 
			FROM tenants t 
			JOIN tenant_types tt ON t.type_id = tt.type_id 
			WHERE t.nim = $1 AND tt.name = 'mahasiswa' AND t.tenant_id != $2
		`

		err := r.db.QueryRowContext(ctx, checkQuery, nim, tenantID).Scan(&count)
		if err != nil {
			return fmt.Errorf("failed to check NIM uniqueness: %w", err)
		}

		if count > 0 {
			return fmt.Errorf("NIM '%s' is already registered by another student", nim)
		}
	}

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will be ignored if tx.Commit() is called

	// Update the NIM directly - handle empty string as NULL for non-mahasiswa
	var nimValue interface{}
	if nim != "" {
		nimValue = nim
	} else {
		nimValue = nil
	}

	_, err = tx.ExecContext(ctx, `
        UPDATE tenants
        SET nim = $1,
            updated_at = $2
        WHERE tenant_id = $3
    `, nimValue, time.Now(), tenantID)
	if err != nil { // Check if this is a NIM uniqueness constraint violation
		if strings.Contains(err.Error(), "idx_tenants_nim_unique") || strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("NIM '%s' is already registered by another student", nim)
		}
		return fmt.Errorf("error updating tenant NIM: %w", err)
	}

	return tx.Commit()
}

// UpdateVerificationStatus updates the email verification status for a tenant
func (r *TenantRepository) UpdateVerificationStatus(ctx context.Context, tenantID int, isVerified bool) error {
	query := `UPDATE tenants SET is_verified = $1, updated_at = $2 WHERE tenant_id = $3`
	_, err := r.db.ExecContext(ctx, query, isVerified, time.Now(), tenantID)
	if err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}
	return nil
}

// List retrieves tenants with pagination
// If limit is 0, returns all tenants (no pagination)
func (r *TenantRepository) List(ctx context.Context, page, limit int) ([]*entity.Tenant, int, error) {
	if page < 1 {
		page = 1
	}

	// Allow unlimited fetch when limit = 0 (for dashboard stats)
	if limit < 0 {
		limit = 10 // Default limit for negative values
	}

	offset := (page - 1) * limit

	// Get total count
	var total int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tenants").Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}
	// Get tenants with pagination - include role information
	var query string
	var rows *sql.Rows
	var err error

	if limit == 0 {
		// No pagination - return all tenants
		query = `SELECT 
					t.tenant_id, 
					t.user_id, 
					u.email, 
					u.full_name as name, 
					tt.name as tenant_type, 
					t.gender, 
					t.phone, 
					t.address,
					t.home_latitude,
					t.home_longitude,
					t.distance_to_campus,
					t.nim,
					t.is_afirmasi,
					t.jurusan,
					u.password_hash,
					t.created_at, 
					t.updated_at,
					u.role_id,
					r.name as role_name
				FROM tenants t
				JOIN users u ON t.user_id = u.user_id
				JOIN tenant_types tt ON t.type_id = tt.type_id
				JOIN roles r ON u.role_id = r.role_id
				ORDER BY t.created_at DESC`

		rows, err = r.db.QueryContext(ctx, query)
	} else {
		// Paginated query
		query = `SELECT 
					t.tenant_id, 
					t.user_id, 
					u.email, 
					u.full_name as name, 
					tt.name as tenant_type, 
					t.gender, 
					t.phone, 
					t.address,
					t.home_latitude,
					t.home_longitude,
					t.distance_to_campus,
					t.nim,
					t.is_afirmasi,
					t.jurusan,
					u.password_hash,
					t.created_at, 
					t.updated_at,
					u.role_id,
					r.name as role_name
				FROM tenants t
				JOIN users u ON t.user_id = u.user_id
				JOIN tenant_types tt ON t.type_id = tt.type_id
				JOIN roles r ON u.role_id = r.role_id
				ORDER BY t.created_at DESC LIMIT $1 OFFSET $2`

		rows, err = r.db.QueryContext(ctx, query, limit, offset)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tenants []*entity.Tenant
	for rows.Next() {
		tenant := &entity.Tenant{}
		var homeLatitude, homeLongitude, distanceToCampus sql.NullFloat64
		var nim sql.NullString     // Use sql.NullString for NIM to handle NULL values
		var jurusan sql.NullString // Use sql.NullString for jurusan to handle NULL values
		var roleID int
		var roleName string

		err := rows.Scan(
			&tenant.ID,
			&tenant.UserID,
			&tenant.Email,
			&tenant.Name,
			&tenant.TenantType,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&homeLatitude,
			&homeLongitude,
			&distanceToCampus,
			&nim,
			&tenant.IsAfirmasi,
			&jurusan,
			&tenant.Password,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
			&roleID,
			&roleName,
		)
		if err != nil {
			return nil, 0, err
		}

		// Store role information
		tenant.RoleID = roleID
		tenant.RoleName = roleName
		// Assign nullable values directly
		tenant.NIM = nim // nim is already sql.NullString
		if jurusan.Valid {
			tenant.Jurusan = jurusan.String
		} else {
			tenant.Jurusan = "" // Use an empty string when NULL
		}

		// Handle other nullable fields
		if homeLatitude.Valid {
			tenant.HomeLatitude = homeLatitude.Float64
		}
		if homeLongitude.Valid {
			tenant.HomeLongitude = homeLongitude.Float64
		}
		if distanceToCampus.Valid {
			tenant.DistanceToCampus = distanceToCampus.Float64
		}

		tenants = append(tenants, tenant)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}

// GetDB returns the database connection
func (r *TenantRepository) GetDB() *sql.DB {
	return r.db
}

// GetCurrentRoomAssignment retrieves the current active room assignment for a tenant
func (r *TenantRepository) GetCurrentRoomAssignment(ctx context.Context, tenantID int) (*entity.RoomAssignment, error) {
	query := `
		SELECT 
			b.booking_id as assignment_id,
			r.room_id,
			b.booking_id,
			r.name as room_name,
			rc.name as classification,
			rt.name as rental_type,
			b.check_in as check_in_date,
			b.check_out as check_out_date,
			CASE 
				WHEN b.check_in <= NOW() AND b.check_out >= NOW() THEN 'active'
				WHEN b.check_in > NOW() THEN 'check_in_pending'
				ELSE 'check_out_pending'
			END as status,
			r.rate as monthly_rate
		FROM 
			bookings b
		JOIN 
			rooms r ON b.room_id = r.room_id
		JOIN 
			room_classifications rc ON r.classification_id = rc.classification_id
		JOIN 
			rental_types rt ON b.rental_type_id = rt.rental_type_id
		WHERE 
			b.tenant_id = $1 
			AND b.status = 'approved'
			AND b.check_out >= CURRENT_DATE
			AND EXISTS (
				-- Check that booking is fully paid
				SELECT 1 FROM invoices i 
				WHERE i.booking_id = b.booking_id 
				AND i.status = 'paid'
			)
		ORDER BY 
			b.check_in DESC
		LIMIT 1
	`

	var assignment entity.RoomAssignment
	err := r.db.QueryRowContext(ctx, query, tenantID).Scan(
		&assignment.AssignmentID,
		&assignment.RoomID,
		&assignment.BookingID,
		&assignment.RoomName,
		&assignment.Classification,
		&assignment.RentalType,
		&assignment.CheckInDate,
		&assignment.CheckOutDate,
		&assignment.Status,
		&assignment.MonthlyRate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No current room assignment
		}
		return nil, fmt.Errorf("error fetching current room assignment: %w", err)
	}

	amenitiesQuery := `
		SELECT room_id, name, custom_feature_name, description, quantity, added_at
		FROM room_amenities
		WHERE room_id = $1
		ORDER BY added_at
	`
	rows, err := r.db.QueryContext(ctx, amenitiesQuery, assignment.RoomID)
	if err != nil {
		return nil, fmt.Errorf("error fetching room amenities: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		amenity := &entity.RoomAmenity{}
		if err := rows.Scan(
			&amenity.RoomID,
			&amenity.Name,
			&amenity.CustomFeatureName,
			&amenity.Description,
			&amenity.Quantity,
			&amenity.AddedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning room amenity: %w", err)
		}
		assignment.Amenities = append(assignment.Amenities, amenity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error fetching room amenities: %w", err)
	}

	return &assignment, nil
}

// CheckNIMExists checks if a NIM already exists for mahasiswa tenants
func (r *TenantRepository) CheckNIMExists(ctx context.Context, nim string) (bool, error) {
	if nim == "" {
		return false, nil // Empty NIM is not considered a duplicate
	}

	var count int
	query := `
		SELECT COUNT(*) 
		FROM tenants t 
		JOIN tenant_types tt ON t.type_id = tt.type_id 
		WHERE t.nim = $1 AND tt.name = 'mahasiswa'
	`

	err := r.db.QueryRowContext(ctx, query, nim).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check NIM existence: %w", err)
	}

	return count > 0, nil
}

// GetTenantByNIM retrieves a mahasiswa tenant by NIM
func (r *TenantRepository) GetTenantByNIM(ctx context.Context, nimValue string) (*entity.Tenant, error) {
	if nimValue == "" {
		return nil, errors.New("NIM cannot be empty")
	}

	query := `
		SELECT t.tenant_id, t.user_id, u.full_name, u.email, 
			   tt.name as tenant_type, t.gender, t.phone, t.address, 
			   t.nim, t.is_afirmasi, t.jurusan, t.home_latitude, t.home_longitude, 
			   t.distance_to_campus, t.is_verified, t.created_at, t.updated_at
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.nim = $1 AND tt.name = 'mahasiswa'
	`

	tenant := &entity.Tenant{}
	var nim sql.NullString
	var isAfirmasi sql.NullBool
	var jurusan sql.NullString
	var homeLatitude, homeLongitude, distanceToCampus sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, nimValue).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Name,
		&tenant.Email,
		&tenant.TenantType,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&nim,
		&isAfirmasi,
		&jurusan,
		&homeLatitude,
		&homeLongitude,
		&distanceToCampus,
		&tenant.IsVerified,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("tenant with this NIM not found")
		}
		return nil, err
	}

	// Handle nullable fields
	tenant.NIM = nim // nim is already sql.NullString
	if isAfirmasi.Valid {
		tenant.IsAfirmasi = isAfirmasi.Bool
	}
	if jurusan.Valid {
		tenant.Jurusan = jurusan.String
	}
	if homeLatitude.Valid {
		tenant.HomeLatitude = homeLatitude.Float64
	}
	if homeLongitude.Valid {
		tenant.HomeLongitude = homeLongitude.Float64
	}
	if distanceToCampus.Valid {
		tenant.DistanceToCampus = distanceToCampus.Float64
	}

	return tenant, nil
}
