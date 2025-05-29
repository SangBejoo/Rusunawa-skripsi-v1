package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// QualificationRepository handles operations related to tenant qualification
type QualificationRepository struct {
	db *sql.DB
}

// NewQualificationRepository creates a new qualification repository
func NewQualificationRepository(db *sql.DB) *QualificationRepository {
	return &QualificationRepository{
		db: db,
	}
}

// CalculateQualificationScore calculates and stores the qualification score for a tenant
func (r *QualificationRepository) CalculateQualificationScore(ctx context.Context, tenantID int) (*entity.QualificationScore, error) {
	fmt.Printf("Calculating qualification score for tenant ID: %d\n", tenantID)

	// Validate tenant ID - don't proceed with ID 0
	if tenantID <= 0 {
		return nil, fmt.Errorf("invalid tenant ID: %d", tenantID)
	}

	// First check if the student_qualifications table exists
	var tableExists bool
	err := r.db.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'student_qualifications'
        )
    `).Scan(&tableExists)

	if err != nil {
		return nil, err
	}

	if !tableExists {
		return nil, errors.New("student_qualifications table does not exist")
	}

	// Check if the tenant exists
	var exists bool
	err = r.db.QueryRowContext(ctx, `
        SELECT EXISTS(SELECT 1 FROM tenants WHERE tenant_id = $1)
    `, tenantID).Scan(&exists)

	if err != nil {
		return nil, fmt.Errorf("error checking tenant existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("tenant with ID %d not found", tenantID)
	}

	// Use PostgreSQL function to calculate the score
	var totalScore float64
	err = r.db.QueryRowContext(ctx, `
        SELECT calculate_student_qualification($1)
    `, tenantID).Scan(&totalScore)

	if err != nil {
		return nil, fmt.Errorf("error calculating score: %w", err)
	}

	fmt.Printf("Calculated score for tenant ID %d: %.2f\n", tenantID, totalScore)

	// Get the stored qualification data
	return r.GetTenantQualification(ctx, tenantID)
}

// GetTenantQualification retrieves the qualification score for a specific tenant
func (r *QualificationRepository) GetTenantQualification(ctx context.Context, tenantID int) (*entity.QualificationScore, error) {
	// First check if the student_qualifications table exists
	var tableExists bool
	err := r.db.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'student_qualifications'
        )
    `).Scan(&tableExists)

	if err != nil {
		return nil, err
	}

	if !tableExists {
		return nil, errors.New("student_qualifications table does not exist")
	}

	query := `
        SELECT sq.qualification_id, sq.tenant_id, sq.rank, sq.distance_score,
               sq.total_score, sq.qualified, sq.notes
        FROM student_qualifications sq
        WHERE sq.tenant_id = $1
        ORDER BY sq.total_score DESC
        LIMIT 1
    `

	qualification := &entity.QualificationScore{}
	err = r.db.QueryRowContext(ctx, query, tenantID).Scan(
		&qualification.ID,
		&qualification.TenantID,
		&qualification.Rank,
		&qualification.DistanceScore,
		&qualification.TotalScore,
		&qualification.Qualified,
		&qualification.Notes,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("qualification score not found for tenant")
		}
		return nil, err
	}

	// Load tenant details
	tenant, err := r.getTenantDetails(ctx, tenantID)
	if err == nil {
		qualification.Tenant = tenant
	}

	return qualification, nil
}

// GetQualificationResults retrieves all qualification scores with pagination
func (r *QualificationRepository) GetQualificationResults(ctx context.Context, qualifiedOnly bool, page, limit int) ([]*entity.QualificationScore, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
        FROM student_qualifications sq
        WHERE 1=1
    `

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if qualifiedOnly {
		filterQuery += " AND sq.qualified = true"
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get qualifications with pagination
	query := `
        SELECT sq.qualification_id, sq.tenant_id, sq.rank, sq.distance_score, 
               sq.total_score, sq.qualified, sq.notes
    ` + baseQuery + filterQuery + `
        ORDER BY sq.rank, sq.total_score DESC
        LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var qualifications []*entity.QualificationScore
	for rows.Next() {
		qualification := &entity.QualificationScore{}

		err := rows.Scan(
			&qualification.ID,
			&qualification.TenantID,
			&qualification.Rank,
			&qualification.DistanceScore,
			&qualification.TotalScore,
			&qualification.Qualified,
			&qualification.Notes,
		)
		if err != nil {
			return nil, 0, err
		}

		qualifications = append(qualifications, qualification)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load tenant details for each qualification
	for _, qualification := range qualifications {
		tenant, err := r.getTenantDetails(ctx, qualification.TenantID)
		if err == nil {
			qualification.Tenant = tenant
		}
	}

	return qualifications, total, nil
}

// Helper to retrieve tenant details
func (r *QualificationRepository) getTenantDetails(ctx context.Context, tenantID int) (*entity.Tenant, error) {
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

// FindNumericTenantID attempts to find the numeric tenant ID from various inputs
// This is a helper to handle cases where tenant IDs are UUID strings
func (r *QualificationRepository) FindNumericTenantID(ctx context.Context, tenantIDStr string) (int, error) {
	if tenantIDStr == "" {
		return 0, errors.New("empty tenant ID provided")
	}

	// First try direct conversion
	if directID, err := strconv.Atoi(tenantIDStr); err == nil {
		// Verify this ID actually exists
		var exists bool
		err = r.db.QueryRowContext(ctx, `
            SELECT EXISTS(SELECT 1 FROM tenants WHERE tenant_id = $1)
        `, directID).Scan(&exists)

		if err == nil && exists {
			return directID, nil
		}
	}

	// Try looking up by email if it appears to be an email
	if strings.Contains(tenantIDStr, "@") {
		var tenantID int
		err := r.db.QueryRowContext(ctx, `
            SELECT t.tenant_id 
            FROM tenants t
            JOIN users u ON t.user_id = u.user_id
            WHERE u.email = $1
        `, tenantIDStr).Scan(&tenantID)

		if err == nil {
			return tenantID, nil
		}
	}

	// Try looking up by user_id
	var tenantID int
	err := r.db.QueryRowContext(ctx, `
        SELECT tenant_id FROM tenants 
        WHERE user_id::text = $1
    `, tenantIDStr).Scan(&tenantID)

	if err == nil {
		return tenantID, nil
	}

	return 0, fmt.Errorf("could not find tenant with ID: %s", tenantIDStr)
}
