package repository

import (
	"context"
	"database/sql"
	"errors"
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

	// Now create the tenant record linked to the user
	_, err = r.db.ExecContext(
		ctx,
		`INSERT INTO tenants (user_id, type_id, gender, nim, phone, address, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		userID,
		typeID,
		tenant.Gender,
		tenant.NIM,
		tenant.Phone,
		tenant.Address,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	)
	// Update the tenant with the user_id
	tenant.UserID = strconv.Itoa(userID)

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
				t.nim, 
				t.phone, 
				t.address, 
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
		&tenant.NIM,
		&tenant.Phone,
		&tenant.Address,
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
				t.nim, 
				t.phone, 
				t.address, 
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
		&tenant.NIM,
		&tenant.Phone,
		&tenant.Address,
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
			nim = $3,
			phone = $4,
			address = $5,
			updated_at = $6
		WHERE tenant_id = $7`,
		typeID,
		tenant.Gender,
		tenant.NIM,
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
				t.nim, 
				t.phone, 
				t.address, 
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
			&tenant.NIM,
			&tenant.Phone,
			&tenant.Address,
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
