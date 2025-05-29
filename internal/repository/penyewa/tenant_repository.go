package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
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
	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}

	now := time.Now()
	tenant.CreatedAt = now
	tenant.UpdatedAt = now

	// First get the appropriate type_id for the tenant_type
	var typeID int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT type_id FROM tenant_types WHERE name = $1`,
		tenant.TenantType,
	).Scan(&typeID)

	if err != nil {
		return err
	}

	// Create a user first (tenant is linked to a user)
	var userID int
	err = r.db.QueryRowContext(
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
		return err
	}

	// Now create the tenant record linked to the user - Adding new fields
	_, err = r.db.ExecContext(
		ctx,
		`INSERT INTO tenants (
		 user_id, type_id, gender, phone, address, nim, 
		 home_latitude, home_longitude, created_at, updated_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		userID,
		typeID,
		tenant.Gender,
		tenant.Phone,
		tenant.Address,
		tenant.NIM,           // Added NIM field
		tenant.HomeLatitude,  // Added home_latitude field
		tenant.HomeLongitude, // Added home_longitude field
		tenant.CreatedAt,
		tenant.UpdatedAt,
	)
	// Update the tenant with the user_id
	tenant.UserID = strconv.Itoa(userID)

	// If coordinates are provided, calculate distance to campus
	if tenant.HomeLatitude != 0 && tenant.HomeLongitude != 0 {
		var tenantID int
		err = r.db.QueryRowContext(ctx,
			`SELECT tenant_id FROM tenants WHERE user_id = $1`,
			userID,
		).Scan(&tenantID)

		if err == nil {
			// Calculate distance asynchronously but capture the tenant database ID
			go func(dbID int) {
				tenantIDStr := strconv.Itoa(dbID)
				_ = r.UpdateTenantLocation(context.Background(), tenantIDStr, tenant.HomeLatitude, tenant.HomeLongitude)
			}(tenantID)
		}
	}

	return err
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(ctx context.Context, id string) (*entity.Tenant, error) {
	query := `SELECT 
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
				u.password_hash,
				t.created_at, 
				t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE t.tenant_id = $1`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Email,
		&tenant.Name,
		&tenant.TenantType,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&tenant.HomeLatitude,
		&tenant.HomeLongitude,
		&tenant.DistanceToCampus,
		&tenant.NIM,
		&tenant.Password,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("tenant not found")
		}
		return nil, err
	}

	return tenant, nil
}

// GetByEmail retrieves a tenant by email
func (r *TenantRepository) GetByEmail(ctx context.Context, email string) (*entity.Tenant, error) {
	query := `SELECT 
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
				u.password_hash,
				t.created_at, 
				t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE u.email = $1`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Email,
		&tenant.Name,
		&tenant.TenantType,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&tenant.HomeLatitude,
		&tenant.HomeLongitude,
		&tenant.DistanceToCampus,
		&tenant.NIM,
		&tenant.Password,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("tenant not found")
		}
		return nil, err
	}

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
			updated_at = $5
		WHERE tenant_id = $6`,
		typeID,
		tenant.Gender,
		tenant.Phone,
		tenant.Address,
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
func (r *TenantRepository) Delete(ctx context.Context, id string) error {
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
func (r *TenantRepository) UpdateTenantLocation(ctx context.Context, tenantID string, latitude, longitude float64) error {
	// For debug logging
	fmt.Printf("Attempting to update location for tenant ID: %s\n", tenantID)

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will be ignored if tx.Commit() is called

	// Step 1: Try to find the tenant via email (most reliable approach)
	// This is helpful when original request contains UUID but DB uses integers
	var realTenantID int
	var found bool

	// First, look for a user with this email
	var email string
	err = tx.QueryRowContext(ctx, `
        SELECT email FROM users WHERE user_id IN (
            SELECT user_id FROM users
            WHERE user_id::text = $1
            UNION
            SELECT user_id FROM tenants
            WHERE tenant_id::text = $1
        )
    `, tenantID).Scan(&email)

	if err == nil && email != "" {
		// If we found an email, get the tenant by email
		err = tx.QueryRowContext(ctx, `
            SELECT t.tenant_id 
            FROM tenants t
            JOIN users u ON t.user_id = u.user_id
            WHERE u.email = $1
        `, email).Scan(&realTenantID)

		if err == nil {
			found = true
			fmt.Printf("Found tenant by email: %s -> ID: %d\n", email, realTenantID)
		}
	}

	// Step 2: If not found by email, try direct integer conversion
	if !found {
		if directID, err := strconv.Atoi(tenantID); err == nil {
			// Check if this integer ID exists
			var exists bool
			err = tx.QueryRowContext(ctx, `
                SELECT EXISTS(SELECT 1 FROM tenants WHERE tenant_id = $1)
            `, directID).Scan(&exists)

			if err == nil && exists {
				realTenantID = directID
				found = true
				fmt.Printf("Found tenant by direct ID: %d\n", realTenantID)
			}
		}
	}

	// Step 3: If still not found, try looking up by user_id
	if !found {
		err = tx.QueryRowContext(ctx, `
            SELECT tenant_id FROM tenants 
            WHERE user_id::text = $1
        `, tenantID).Scan(&realTenantID)

		if err == nil {
			found = true
			fmt.Printf("Found tenant by user_id mapping: %s -> ID: %d\n", tenantID, realTenantID)
		}
	}

	// Step 4: As a last resort, try to find any tenant
	// Only use this in development/debugging
	if !found {
		err = tx.QueryRowContext(ctx, `
            SELECT tenant_id FROM tenants 
            ORDER BY tenant_id 
            LIMIT 1
        `).Scan(&realTenantID)

		if err == nil {
			found = true
			fmt.Printf("WARNING: Using fallback tenant ID: %d\n", realTenantID)
		}
	}

	if !found {
		return fmt.Errorf("tenant not found with ID: %s", tenantID)
	}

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

	fmt.Printf("Calculated distance: %.2f km\n", distanceKm)

	// Update tenant's location and distance
	_, err = tx.ExecContext(ctx, `
        UPDATE tenants
        SET home_latitude = $1,
            home_longitude = $2,
            distance_to_campus = $3,
            updated_at = $4
        WHERE tenant_id = $5
    `, latitude, longitude, distanceKm, time.Now(), realTenantID)
	if err != nil {
		return fmt.Errorf("error updating tenant location: %w", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	// Try to calculate qualification score asynchronously
	go func(tenantID int) {
		qualificationRepo := NewQualificationRepository(r.db)
		_, err := qualificationRepo.CalculateQualificationScore(context.Background(), tenantID)
		if err != nil {
			fmt.Printf("Error calculating qualification score: %v\n", err)
		} else {
			fmt.Printf("Successfully calculated qualification score for tenant ID: %d\n", tenantID)
		}
	}(realTenantID)

	return nil
}

// UpdateTenantNIM updates the tenant's NIM/Student ID
func (r *TenantRepository) UpdateTenantNIM(ctx context.Context, tenantID, nim string) error {
	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will be ignored if tx.Commit() is called

	// Similar tenant lookup logic as UpdateTenantLocation
	var realTenantID int
	var found bool

	// First, look for a user with this email
	var email string
	err = tx.QueryRowContext(ctx, `
        SELECT email FROM users WHERE user_id IN (
            SELECT user_id FROM users
            WHERE user_id::text = $1
            UNION
            SELECT user_id FROM tenants
            WHERE tenant_id::text = $1
        )
    `, tenantID).Scan(&email)

	if err == nil && email != "" {
		err = tx.QueryRowContext(ctx, `
            SELECT t.tenant_id 
            FROM tenants t
            JOIN users u ON t.user_id = u.user_id
            WHERE u.email = $1
        `, email).Scan(&realTenantID)

		if err == nil {
			found = true
		}
	}

	// Try direct integer conversion
	if !found {
		if directID, err := strconv.Atoi(tenantID); err == nil {
			var exists bool
			err = tx.QueryRowContext(ctx, `
                SELECT EXISTS(SELECT 1 FROM tenants WHERE tenant_id = $1)
            `, directID).Scan(&exists)

			if err == nil && exists {
				realTenantID = directID
				found = true
			}
		}
	}

	// Try looking up by user_id
	if !found {
		err = tx.QueryRowContext(ctx, `
            SELECT tenant_id FROM tenants 
            WHERE user_id::text = $1
        `, tenantID).Scan(&realTenantID)

		if err == nil {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("tenant not found with ID: %s", tenantID)
	}

	// Update the NIM
	_, err = tx.ExecContext(ctx, `
        UPDATE tenants
        SET nim = $1,
            updated_at = $2
        WHERE tenant_id = $3
    `, nim, time.Now(), realTenantID)
	if err != nil {
		return fmt.Errorf("error updating tenant NIM: %w", err)
	}

	return tx.Commit()
}

// List retrieves tenants with pagination
func (r *TenantRepository) List(ctx context.Context, page, limit int) ([]*entity.Tenant, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get total count
	var total int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tenants").Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}

	// Get tenants with pagination
	query := `SELECT 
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
				u.password_hash,
				t.created_at, 
				t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			ORDER BY t.created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tenants []*entity.Tenant
	for rows.Next() {
		tenant := &entity.Tenant{}
		err := rows.Scan(
			&tenant.ID,
			&tenant.UserID,
			&tenant.Email,
			&tenant.Name,
			&tenant.TenantType,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.HomeLatitude,
			&tenant.HomeLongitude,
			&tenant.DistanceToCampus,
			&tenant.NIM,
			&tenant.Password,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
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
