package repository

import (
	"context"
	"database/sql"
	"errors"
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

	query := `INSERT INTO tenants (id, email, name, phone, address, password, created_at, updated_at) 
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(
		ctx,
		query,
		tenant.ID,
		tenant.Email,
		tenant.Name,
		tenant.Phone,
		tenant.Address,
		tenant.Password,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	)
	return err
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(ctx context.Context, id string) (*entity.Tenant, error) {
	query := `SELECT id, email, name, phone, address, password, created_at, updated_at FROM tenants WHERE id = $1`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.Email,
		&tenant.Name,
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
	query := `SELECT id, email, name, phone, address, password, created_at, updated_at FROM tenants WHERE email = $1`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&tenant.ID,
		&tenant.Email,
		&tenant.Name,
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

	query := `UPDATE tenants SET name = $1, email = $2, phone = $3, address = $4, password = $5, updated_at = $6 WHERE id = $7`
	_, err := r.db.ExecContext(
		ctx,
		query,
		tenant.Name,
		tenant.Email,
		tenant.Phone,
		tenant.Address,
		tenant.Password,
		tenant.UpdatedAt,
		tenant.ID,
	)
	return err
}

// Delete removes a tenant by ID
func (r *TenantRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM tenants WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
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
	query := `SELECT id, email, name, phone, address, password, created_at, updated_at FROM tenants ORDER BY created_at DESC LIMIT $1 OFFSET $2`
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
			&tenant.Email,
			&tenant.Name,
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
