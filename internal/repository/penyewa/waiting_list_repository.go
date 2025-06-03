package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// WaitingListRepository handles operations related to the tenant waiting list
type WaitingListRepository struct {
	db *sql.DB
}

// NewWaitingListRepository creates a new waiting list repository
func NewWaitingListRepository(db *sql.DB) *WaitingListRepository {
	return &WaitingListRepository{
		db: db,
	}
}

// AddToWaitingList adds a tenant to the waiting list
func (r *WaitingListRepository) AddToWaitingList(ctx context.Context, tenantID int, notes string) (*entity.WaitingListEntry, error) {
	// Check if tenant is already on the waiting list
	var existingID int
	err := r.db.QueryRowContext(ctx, `
        SELECT waiting_id FROM waiting_list 
        WHERE tenant_id = $1 AND status = 'waiting'
    `, tenantID).Scan(&existingID)

	if err == nil {
		return nil, errors.New("tenant is already on the waiting list")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Get current qualification rank for the tenant
	var rank int
	err = r.db.QueryRowContext(ctx, `
        SELECT COALESCE(rank, 9999) FROM student_qualifications 
        WHERE tenant_id = $1
    `, tenantID).Scan(&rank)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	if errors.Is(err, sql.ErrNoRows) {
		// If no qualification exists, set a default high rank
		rank = 9999
	}

	entry := &entity.WaitingListEntry{
		TenantID:    tenantID,
		Rank:        rank,
		Status:      "waiting",
		Notes:       notes,
		RequestedAt: time.Now(),
	}

	// Insert the waiting list entry
	err = r.db.QueryRowContext(ctx, `
        INSERT INTO waiting_list (tenant_id, rank, status, notes, requested_at)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING waiting_id
    `, entry.TenantID, entry.Rank, entry.Status, entry.Notes, entry.RequestedAt).Scan(&entry.ID)

	if err != nil {
		return nil, err
	}

	// Run the update_waiting_list function to ensure proper ranking
	_, err = r.db.ExecContext(ctx, `SELECT update_waiting_list()`)
	if err != nil {
		return nil, err
	}

	return entry, nil
}

// GetWaitingListStatus retrieves the waiting list entry for a specific tenant
func (r *WaitingListRepository) GetWaitingListStatus(ctx context.Context, tenantID int) (*entity.WaitingListEntry, error) {
	query := `
        SELECT w.waiting_id, w.tenant_id, w.rank, w.status, w.notes, w.requested_at, w.resolved_at
        FROM waiting_list w
        WHERE w.tenant_id = $1
        ORDER BY w.requested_at DESC
        LIMIT 1
    `

	entry := &entity.WaitingListEntry{}
	var resolvedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, tenantID).Scan(
		&entry.ID,
		&entry.TenantID,
		&entry.Rank,
		&entry.Status,
		&entry.Notes,
		&entry.RequestedAt,
		&resolvedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("tenant not found in waiting list")
		}
		return nil, err
	}

	if resolvedAt.Valid {
		entry.ResolvedAt = resolvedAt.Time
	}

	// Load tenant details
	tenant, err := r.getTenantDetails(ctx, tenantID)
	if err == nil {
		entry.Tenant = tenant
	}

	return entry, nil
}

// RemoveFromWaitingList removes a tenant from the waiting list
func (r *WaitingListRepository) RemoveFromWaitingList(ctx context.Context, waitingID int, reason string) error {
	now := time.Now()

	result, err := r.db.ExecContext(ctx, `
        UPDATE waiting_list
        SET status = 'cancelled', 
            notes = COALESCE(notes, '') || ' | Cancelled: ' || $1,
            resolved_at = $2
        WHERE waiting_id = $3 AND status = 'waiting'
    `, reason, now, waitingID)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("waiting list entry not found or already resolved")
	}

	// Update waiting list rankings
	_, err = r.db.ExecContext(ctx, `SELECT update_waiting_list()`)
	return err
}

// GetWaitingList retrieves the waiting list with pagination
func (r *WaitingListRepository) GetWaitingList(ctx context.Context, status string, page, limit int) ([]*entity.WaitingListEntry, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
        FROM waiting_list w
        WHERE 1=1
    `

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery += " AND w.status = $" + string(rune('0'+argIndex))
		args = append(args, status)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get waiting list entries with pagination
	query := `
        SELECT w.waiting_id, w.tenant_id, w.rank, w.status, w.notes, w.requested_at, w.resolved_at
    ` + baseQuery + filterQuery + `
        ORDER BY w.rank, w.requested_at 
        LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []*entity.WaitingListEntry
	for rows.Next() {
		entry := &entity.WaitingListEntry{}
		var resolvedAt sql.NullTime

		err := rows.Scan(
			&entry.ID,
			&entry.TenantID,
			&entry.Rank,
			&entry.Status,
			&entry.Notes,
			&entry.RequestedAt,
			&resolvedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if resolvedAt.Valid {
			entry.ResolvedAt = resolvedAt.Time
		}

		entries = append(entries, entry)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load tenant details for each entry
	for _, entry := range entries {
		tenant, err := r.getTenantDetails(ctx, entry.TenantID)
		if err == nil {
			entry.Tenant = tenant
		}
	}

	return entries, total, nil
}

// Helper to retrieve tenant details
func (r *WaitingListRepository) getTenantDetails(ctx context.Context, tenantID int) (*entity.Tenant, error) {
	query := `
        SELECT 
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
            t.created_at, 
            t.updated_at
        FROM tenants t
        JOIN users u ON t.user_id = u.user_id
        JOIN tenant_types tt ON t.type_id = tt.type_id
        WHERE t.tenant_id = $1
    `

	tenant := &entity.Tenant{}
	var homeLatitude, homeLongitude, distanceToCampus sql.NullFloat64
	var nim sql.NullString

	err := r.db.QueryRowContext(ctx, query, tenantID).Scan(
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
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err != nil {
		return nil, err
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

	if nim.Valid {
		tenant.NIM = nim.String
	}

	return tenant, nil
}
