package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// Create inserts a new user into the database
func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	// Note: Replace the column name "id" with "user_id" to match the database schema
	query := `
        INSERT INTO users (role_id, full_name, email, password_hash, created_at, updated_at)
        VALUES (
            (SELECT role_id FROM roles WHERE name = $1),
            $2, $3, $4, $5, $6
        )
        RETURNING user_id
    `

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Role,
		user.Name,
		user.Email,
		user.Password,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)

	return err
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id int) (*entity.User, error) {
	// Use user_id instead of id in the WHERE clause
	query := `
        SELECT u.user_id, u.role_id, r.name, u.full_name, u.email, u.password_hash, u.created_at, u.updated_at
        FROM users u
        JOIN roles r ON u.role_id = r.role_id
        WHERE u.user_id = $1
    `

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.RoleID,
		&user.Role,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found with id %d", id)
		}
		return nil, err
	}

	return user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `
        SELECT u.user_id, u.role_id, r.name, u.full_name, u.email, u.password_hash, u.created_at, u.updated_at
        FROM users u
        JOIN roles r ON u.role_id = r.role_id
        WHERE u.email = $1
    `

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.RoleID,
		&user.Role,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found with email %s", email)
		}
		return nil, err
	}

	return user, nil
}

// Update updates user information
func (r *UserRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
        UPDATE users
        SET full_name = $1, email = $2, password_hash = $3, updated_at = $4, 
            role_id = (SELECT role_id FROM roles WHERE name = $5)
        WHERE user_id = $6
    `
	_, err := r.db.ExecContext(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Password,
		user.UpdatedAt,
		user.Role,
		user.ID,
	)
	return err
}

// Delete removes a user
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE user_id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// List retrieves users with pagination
func (r *UserRepository) List(ctx context.Context, page, limit int) ([]*entity.User, int, error) {
	// Default pagination values
	if page < 1 {
		page = 1
	}
	// If limit is 0 or negative, return all users (no pagination)
	// If limit is positive, use it for pagination
	applyLimit := limit > 0
	if !applyLimit {
		limit = 0 // Set to 0 for unlimited query
	}
	offset := (page - 1) * limit

	// Get total count
	var total int
	countErr := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}

	// Build query with optional LIMIT/OFFSET
	query := `
        SELECT u.user_id, u.role_id, r.name, u.full_name, u.email, u.password_hash, u.created_at, u.updated_at
        FROM users u
        JOIN roles r ON u.role_id = r.role_id
        ORDER BY u.created_at DESC
    `

	var rows *sql.Rows
	var err error

	if applyLimit {
		// Apply pagination
		query += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.QueryContext(ctx, query, limit, offset)
	} else {
		// No pagination, return all users
		rows, err = r.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		user := &entity.User{}
		err := rows.Scan(
			&user.ID,
			&user.RoleID,
			&user.Role,
			&user.Name,
			&user.Email,
			&user.Password,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
