package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// BookingRepository handles database operations for bookings
type BookingRepository struct {
	db *sql.DB // Change from *sql.DB to *sqlx.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *sql.DB) *BookingRepository { // Update parameter type
	return &BookingRepository{
		db: db,
	}
}

// ErrRoomFull is returned when active bookings already fill room capacity.
var ErrRoomFull = errors.New("room capacity exceeded for the requested dates")

// Create inserts a booking atomically: locks the room row and enforces
// capacity inside one transaction, closing the check-then-insert race.
// The caller must already have validated dates; the tx re-checks capacity
// against committed active bookings.
func (r *BookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	now := time.Now()
	booking.CreatedAt = now
	booking.UpdatedAt = now
	booking.Status = entity.BookingStatusPending

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Serialize capacity checks per room.
	var capacity int
	if err := tx.QueryRowContext(ctx, `SELECT capacity FROM rooms WHERE room_id = $1 FOR UPDATE`, booking.RoomID).Scan(&capacity); err != nil {
		return fmt.Errorf("room not found: %w", err)
	}
	var active int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM bookings
		WHERE room_id = $1 AND status NOT IN ('rejected','cancelled','completed')
		  AND ($2 < check_out AND $3 > check_in)`, booking.RoomID, booking.CheckIn, booking.CheckOut).Scan(&active); err != nil {
		return err
	}
	if active >= capacity {
		return ErrRoomFull
	}

	query := `
		INSERT INTO bookings (tenant_id, room_id, rental_type_id, check_in, check_out, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING booking_id
	`
	err = tx.QueryRowContext(ctx, query,
		booking.TenantID, booking.RoomID, booking.RentalTypeID,
		booking.CheckIn, booking.CheckOut, booking.TotalAmount,
		booking.Status, booking.CreatedAt, booking.UpdatedAt,
	).Scan(&booking.BookingID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// GetByID retrieves a booking by ID with full details
func (r *BookingRepository) GetByID(ctx context.Context, id int) (*entity.Booking, error) {
	// Query booking details with proper column names
	query := `
		SELECT booking_id, tenant_id, room_id, rental_type_id, check_in as start_date, check_out as end_date, 
		       total_amount, status, created_at, updated_at
		FROM bookings
		WHERE booking_id = $1
	`

	booking := &entity.Booking{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.BookingID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.RentalTypeID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.TotalAmount,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Ensure the dates are in the proper format
	booking.CheckIn = booking.CheckIn.UTC()
	booking.CheckOut = booking.CheckOut.UTC()

	// Load related room with all its details
	if err := r.loadRoomDetails(ctx, booking); err != nil {
		// Log error but continue
		log.Printf("Warning: Could not load room details: %v", err)
	}

	// Load room amenities
	if booking.Room != nil {
		if err := r.loadRoomAmenities(ctx, booking.Room); err != nil {
			// Log error but continue
			log.Printf("Warning: Could not load room amenities: %v", err)
		}
	}

	// Load related tenant with complete details
	if err := r.loadTenantDetails(ctx, booking); err != nil {
		// Log error but continue
		log.Printf("Warning: Could not load tenant details: %v", err)
	}

	// Load approvals using BookingID
	approvals, err := r.loadBookingApprovals(ctx, booking.BookingID)
	if err != nil {
		// Log error but continue
		log.Printf("Warning: Could not load booking approvals: %v", err)
	} else {
		booking.Approvals = approvals
	}

	// Load invoice if exists - handle potential schema mismatch errors
	if err := r.loadInvoiceDetails(ctx, booking); err != nil {
		// Log error but don't fail the whole booking retrieval
		log.Printf("Warning: Could not load invoice details: %v", err)
		// Continue without invoice data
	}

	// Call determinePaymentStatus to calculate payment status
	paymentStatus, err := r.determinePaymentStatus(ctx, booking.BookingID)
	if err != nil {
		log.Printf("Warning: Could not determine payment status: %v", err)
		booking.PaymentStatus = "unknown"
	} else {
		booking.PaymentStatus = paymentStatus
	}

	return booking, nil
}

// Helper to determine payment status without requiring invoice data
func (r *BookingRepository) determinePaymentStatus(ctx context.Context, bookingID int) (string, error) {
	// Default status
	status := "unpaid"

	// This query doesn't depend on invoice schema
	query := `
		SELECT CASE 
			WHEN SUM(amount) >= (SELECT total_amount FROM bookings WHERE booking_id = $1) THEN 'paid'
			WHEN SUM(amount) > 0 THEN 'partially_paid'
			ELSE 'unpaid'
		END as payment_status
		FROM payments 
		WHERE booking_id = $1 AND status = 'verified'
	`

	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(&status)
	if err != nil {
		// If error, return default status with the error
		return "unpaid", err
	}

	return status, nil
}

// LoadRoomDetails loads the details of the room associated with the booking - Updated for Dynamic Rate System
func (r *BookingRepository) loadRoomDetails(ctx context.Context, booking *entity.Booking) error {
	// Query to load room details - removed rate and rental_type fields
	roomQuery := `
		SELECT r.room_id, r.name, r.classification_id, rc.name as classification_name, 
		       COALESCE(r.capacity, 4), 
		       COALESCE(r.description, ''), r.created_at, r.updated_at,
		       rc.classification_id
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`
	room := &entity.Room{}
	var classificationName string
	var actualClassificationId int
	err := r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
		&room.ID,
		&room.Name,
		&room.ClassificationID,
		&classificationName,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
		&actualClassificationId,
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("error fetching room data: %w", err)
		}
		// Create a default room if no room found
		room = &entity.Room{
			ID:               booking.RoomID,
			Name:             fmt.Sprintf("Room %d", booking.RoomID),
			ClassificationID: 1,
			Classification:   "unknown",
			Capacity:         4,
			Description:      "",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
	} else {
		// Ensure we have the actual IDs from the database
		room.ClassificationID = actualClassificationId
		room.Classification = classificationName
	}
	booking.Room = room

	return nil
}

// LoadRoomAmenities loads the amenities of the room
func (r *BookingRepository) loadRoomAmenities(ctx context.Context, room *entity.Room) error {
	amenitiesQuery := `
		SELECT ra.room_id, ra.name, COALESCE(ra.custom_feature_name, ''), 
		       COALESCE(ra.description, ''), COALESCE(ra.quantity, 1), ra.added_at
		FROM room_amenities ra
		WHERE ra.room_id = $1
	`
	amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("error fetching room amenities: %w", err)
	}

	var amenities []*entity.RoomAmenity
	if amenitiesRows != nil {
		defer amenitiesRows.Close()
		for amenitiesRows.Next() {
			amenity := &entity.RoomAmenity{}
			err := amenitiesRows.Scan(
				&amenity.RoomID,
				&amenity.Name,
				&amenity.CustomFeatureName,
				&amenity.Description,
				&amenity.Quantity,
				&amenity.AddedAt,
			)
			if err != nil {
				return fmt.Errorf("error scanning room amenity: %w", err)
			}
			amenities = append(amenities, amenity)
		}
	}
	room.Amenities = amenities

	return nil
}

// LoadTenantDetails loads the details of the tenant associated with the booking
func (r *BookingRepository) loadTenantDetails(ctx context.Context, booking *entity.Booking) error {
	// Query to load tenant details - FIXED: Added is_afirmasi and jurusan columns
	tenantQuery := `
		SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
		       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
		       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
		       t.nim, COALESCE(t.is_afirmasi, false), COALESCE(t.jurusan, ''),
		       COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
		       COALESCE(t.distance_to_campus, 0),
		       t.created_at, t.updated_at, u.role_id, COALESCE(r.name, 'user') as role_name, 
		       r.role_id as actual_role_id
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		LEFT JOIN tenant_types tt ON t.type_id = tt.type_id
		LEFT JOIN roles r ON u.role_id = r.role_id
		WHERE t.tenant_id = $1
	`

	tenant := &entity.Tenant{}
	var userName, tenantTypeName, roleName string
	var userID, userRoleID, actualTypeId, actualRoleId int
	var isAfirmasi bool
	var jurusan string
	err := r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
		&tenant.ID,
		&userID,
		&tenant.Email,
		&userName,
		&tenant.TypeID,
		&tenantTypeName,
		&actualTypeId,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&tenant.NIM,
		&isAfirmasi, // NEW
		&jurusan,    // NEW
		&tenant.HomeLatitude,
		&tenant.HomeLongitude,
		&tenant.DistanceToCampus,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
		&userRoleID,
		&roleName,
		&actualRoleId,
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("error fetching tenant data: %w", err)
		}
		// Create a default tenant if no tenant found
		tenant = &entity.Tenant{
			ID:               booking.TenantID,
			UserID:           0,
			Name:             "Unknown User",
			Email:            "unknown@example.com",
			TypeID:           1,
			Gender:           "U",
			Phone:            "",
			Address:          "",
			NIM:              sql.NullString{String: "", Valid: false},
			IsAfirmasi:       false, // NEW: Default isAfirmasi
			Jurusan:          "",    // NEW: Default jurusan
			HomeLatitude:     0,
			HomeLongitude:    0,
			DistanceToCampus: 0,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
			TenantType:       "unknown",
			RoleID:           1,
			RoleName:         "user",
		}
	} else {
		// Properly populate the tenant object
		tenant.UserID = userID
		tenant.TypeID = actualTypeId
		tenant.Name = userName
		tenant.TenantType = tenantTypeName
		tenant.RoleID = actualRoleId
		tenant.RoleName = roleName
		tenant.IsAfirmasi = isAfirmasi // NEW: Set isAfirmasi
		tenant.Jurusan = jurusan       // NEW: Set jurusan
	}

	// No need to create separate User and TenantType objects
	// as they're already part of the Tenant struct

	booking.Tenant = tenant

	return nil
}

// LoadBookingApprovals loads the approval records for a booking
func (r *BookingRepository) loadBookingApprovals(ctx context.Context, bookingID int) ([]*entity.BookingApproval, error) {
	approvalsQuery := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, 
		       COALESCE(ba.comments, ''), ba.acted_at,
		       u.user_id, COALESCE(u.full_name, 'Unknown'), COALESCE(u.email, ''), 
		       COALESCE(r.name, 'user') as role_name, COALESCE(r.role_id, 1) as role_id
		FROM booking_approvals ba
		LEFT JOIN users u ON ba.approver_id = u.user_id
		LEFT JOIN roles r ON u.role_id = r.role_id
		WHERE ba.booking_id = $1
		ORDER BY ba.acted_at DESC
	`
	approvalsRows, err := r.db.QueryContext(ctx, approvalsQuery, bookingID) // Use BookingID instead of ID
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("error fetching booking approvals: %w", err)
	}

	var approvals []*entity.BookingApproval
	if approvalsRows != nil {
		defer approvalsRows.Close()

		for approvalsRows.Next() {
			approval := &entity.BookingApproval{}
			approver := &entity.User{}
			var approverName, approverEmail, approverRole string
			var approverID, approverRoleID int
			err := approvalsRows.Scan(
				&approval.ApprovalID, // Use ApprovalID instead of ID
				&approval.BookingID,
				&approval.ApproverID,
				&approval.Approved,
				&approval.Comments,
				&approval.ActedAt,
				&approverID,
				&approverName,
				&approverEmail,
				&approverRole,
				&approverRoleID,
			)
			if err != nil {
				return nil, fmt.Errorf("error scanning booking approval: %w", err)
			}
			approver.ID = approverID // Direct integer assignment, not string conversion
			approver.Name = approverName
			approver.Email = approverEmail
			approver.Role = approverRole
			approver.RoleID = approverRoleID // Add role ID to the User object
			approval.Approver = approver
			approvals = append(approvals, approval)
		}
	}
	return approvals, nil
}

// Helper method to load invoice details with error handling
func (r *BookingRepository) loadInvoiceDetails(ctx context.Context, booking *entity.Booking) error {
	query := `
		SELECT i.invoice_id, i.booking_id, i.tenant_id, 
		       i.invoice_number, 
		       i.total_amount, 
		       i.status, 
		       i.issue_date,
		       i.due_date, 
		       i.paid_date,
		       COALESCE(i.notes, '') as notes, i.created_at, i.updated_at -- Handle NULL notes
		FROM invoices i
		WHERE i.booking_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, booking.BookingID)
	if err != nil {
		return fmt.Errorf("error fetching invoice data: %w", err)
	}
	defer rows.Close()

	invoices := []*entity.Invoice{}

	for rows.Next() {
		invoice := &entity.Invoice{}
		err := rows.Scan(
			&invoice.ID, // Corrected: Was InvoiceID
			&invoice.BookingID,
			&invoice.TenantID,
			&invoice.InvoiceNumber,
			&invoice.TotalAmount,
			&invoice.Status,
			&invoice.IssueDate,
			&invoice.DueDate,
			&invoice.PaidDate,
			&invoice.Notes,
			&invoice.CreatedAt,
			&invoice.UpdatedAt, // Scan UpdatedAt
		)
		if err != nil {
			return fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Remove assignments to deprecated/compatibility fields
		// invoice.InvoiceNo = invoice.InvoiceNumber
		// invoice.Amount = invoice.TotalAmount
		// invoice.IssuedAt = invoice.IssueDate
		// if invoice.PaidDate != nil {
		// 	paidAt := *invoice.PaidDate
		// 	invoice.PaidAt = &paidAt
		// }

		invoices = append(invoices, invoice)
	}

	booking.Invoices = invoices
	return nil
}

// GetAll retrieves all bookings
func (r *BookingRepository) GetAll(ctx context.Context) ([]*entity.Booking, error) {
	query := `
		SELECT booking_id, tenant_id, room_id, rental_type_id, start_date, end_date, total_amount, status, created_at, updated_at
		FROM bookings
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.RentalTypeID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.TotalAmount,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Get complete booking with all details
		completeBooking, err := r.GetByID(ctx, booking.BookingID)
		if err != nil {
			log.Printf("Error loading details for booking %d: %v", booking.BookingID, err)
			// Still add the basic booking without details if there's an error
			bookings = append(bookings, booking)
		} else {
			bookings = append(bookings, completeBooking)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

// List retrieves bookings with pagination and optional filters
func (r *BookingRepository) List(ctx context.Context, status string, startDate, endDate time.Time, page, limit int) ([]*entity.Booking, int, error) {
	if page < 1 {
		page = 1
	}

	// Allow unlimited fetch when limit = 0 (for dashboard stats)
	// If limit is negative, use default of 10
	// If limit is positive, use it for pagination
	applyLimit := limit > 0
	if limit < 0 {
		limit = 10 // Default limit for negative values
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM bookings b
		WHERE 1=1
	`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND b.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	if !startDate.IsZero() {
		filterQuery += fmt.Sprintf(" AND b.check_in >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}

	if !endDate.IsZero() {
		filterQuery += fmt.Sprintf(" AND b.check_out <= $%d", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get bookings with conditional pagination
	var query string
	var rows *sql.Rows

	if applyLimit {
		// Apply pagination
		query = fmt.Sprintf(`
			SELECT b.booking_id, b.tenant_id, b.room_id, b.rental_type_id, b.check_in, b.check_out, 
			       b.total_amount, b.status, b.created_at, b.updated_at
			%s %s
			ORDER BY b.created_at DESC 
			LIMIT $%d OFFSET $%d
		`, baseQuery, filterQuery, len(args)+1, len(args)+2)

		args = append(args, limit, offset)
		rows, err = r.db.QueryContext(ctx, query, args...)
	} else {
		// No pagination - return all bookings
		query = fmt.Sprintf(`
			SELECT b.booking_id, b.tenant_id, b.room_id, b.rental_type_id, b.check_in, b.check_out, 
			       b.total_amount, b.status, b.created_at, b.updated_at
			%s %s
			ORDER BY b.created_at DESC
		`, baseQuery, filterQuery)

		rows, err = r.db.QueryContext(ctx, query, args...)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.RentalTypeID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.TotalAmount, // Added TotalAmount
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		// Validate dates - this is crucial
		if booking.CheckIn.IsZero() {
			booking.CheckIn = time.Now() // Provide a default value for debugging
		}

		if booking.CheckOut.IsZero() {
			booking.CheckOut = time.Now().AddDate(0, 0, 1) // Provide a default value for debugging
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load room details - updated for dynamic rate system
	for _, booking := range bookings {
		roomQuery := `
			SELECT r.room_id, r.name, 
			       rc.classification_id, rc.name AS classification_name, 
			       r.capacity, r.description, 
			       r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		var classificationName string
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.ClassificationID,
			&classificationName,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, 0, err
		}

		if !errors.Is(err, sql.ErrNoRows) {
			room.Classification = classificationName

			// Fetch amenities for the room
			amenitiesQuery := `
				SELECT room_id, name, COALESCE(description, ''), COALESCE(quantity, 1)
				FROM room_amenities
				WHERE room_id = $1
			`
			amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
			if err == nil {
				defer amenitiesRows.Close()

				var amenities []*entity.RoomAmenity
				for amenitiesRows.Next() {
					amenity := &entity.RoomAmenity{}
					err := amenitiesRows.Scan(
						&amenity.RoomID,
						&amenity.Name,
						&amenity.Description,
						&amenity.Quantity,
					)
					if err == nil {
						amenities = append(amenities, amenity)
					}
				}
				room.Amenities = amenities
			} else {
				room.Amenities = []*entity.RoomAmenity{} // Initialize with empty slice instead of nil
			}

			booking.Room = room
		} else {
			// Create default room with available fields only
			booking.Room = &entity.Room{
				ID:               booking.RoomID,
				Name:             fmt.Sprintf("Room %d", booking.RoomID),
				ClassificationID: 1,
				Classification:   "unknown",
				Capacity:         4,
				Description:      "",
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				Amenities:        []*entity.RoomAmenity{}, // Initialize with empty slice
			}
		}

		// Load related tenant with complete details including is_afirmasi and jurusan
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
			       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
			       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
			       COALESCE(t.nim, ''), COALESCE(t.is_afirmasi, false), COALESCE(t.jurusan, ''),
			       COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
			       COALESCE(t.distance_to_campus, 0),
			       t.created_at, t.updated_at, u.role_id, COALESCE(r.name, 'user') as role_name, 
			       r.role_id as actual_role_id
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			LEFT JOIN tenant_types tt ON t.type_id = tt.type_id
			LEFT JOIN roles r ON u.role_id = r.role_id
			WHERE t.tenant_id = $1
		`
		tenant := &entity.Tenant{}
		var userName, tenantTypeName, roleName string
		var userID, userRoleID, actualTypeId, actualRoleId int
		var isAfirmasi bool
		var jurusan string
		err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
			&tenant.ID,
			&userID,
			&tenant.Email,
			&userName,
			&tenant.TypeID,
			&tenantTypeName,
			&actualTypeId,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.NIM,
			&isAfirmasi, // NEW
			&jurusan,    // NEW
			&tenant.HomeLatitude,
			&tenant.HomeLongitude,
			&tenant.DistanceToCampus,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
			&userRoleID,
			&roleName,
			&actualRoleId,
		)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, 0, fmt.Errorf("error fetching tenant data: %w", err)
			}
			// Create a default tenant if no tenant found
			tenant = &entity.Tenant{
				ID:               booking.TenantID,
				UserID:           0,
				Name:             "Unknown User",
				Email:            "unknown@example.com",
				TypeID:           1,
				Gender:           "U",
				Phone:            "",
				Address:          "",
				NIM:              sql.NullString{String: "", Valid: false},
				IsAfirmasi:       false, // NEW: Default isAfirmasi
				Jurusan:          "",    // NEW: Default jurusan
				HomeLatitude:     0,
				HomeLongitude:    0,
				DistanceToCampus: 0,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				TenantType:       "unknown",
				RoleID:           1,
				RoleName:         "user",
			}
		} else {
			// Properly populate the tenant object
			tenant.UserID = userID
			tenant.TypeID = actualTypeId
			tenant.Name = userName
			tenant.TenantType = tenantTypeName
			tenant.RoleID = actualRoleId
			tenant.RoleName = roleName
			tenant.IsAfirmasi = isAfirmasi // NEW: Set isAfirmasi
			tenant.Jurusan = jurusan       // NEW: Set jurusan
		}

		booking.Tenant = tenant
	}

	return bookings, total, nil
}

// GetByTenantID retrieves bookings for a specific tenant with pagination
func (r *BookingRepository) GetByTenantID(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM bookings b
		WHERE b.tenant_id = $1
	`

	// Add filters if provided
	args := []interface{}{tenantID}
	filterQuery := ""

	if status != "" {
		filterQuery += " AND b.status = $2"
		args = append(args, status)
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get bookings with pagination
	// Corrected query construction
	query := fmt.Sprintf(`
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
		       b.total_amount, b.status, b.created_at, b.updated_at
		%s %s
		ORDER BY b.created_at DESC
		LIMIT $%d OFFSET $%d
	`, baseQuery, filterQuery, len(args)+1, len(args)+2) // argIndex is now len(args) + 1 and len(args) + 2

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.TotalAmount, // Added TotalAmount
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load room details - updated for dynamic rate system
	for _, booking := range bookings {
		roomQuery := `
			SELECT r.room_id, r.name, 
			       rc.classification_id, rc.name AS classification_name, 
			       r.capacity, r.description, 
			       r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		var classificationName string
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.ClassificationID,
			&classificationName,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, 0, err
		}

		if !errors.Is(err, sql.ErrNoRows) {
			room.Classification = classificationName

			// Fetch amenities for the room
			amenitiesQuery := `
				SELECT room_id, name, COALESCE(description, ''), COALESCE(quantity, 1)
				FROM room_amenities
				WHERE room_id = $1
			`
			amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
			if err == nil {
				defer amenitiesRows.Close()

				var amenities []*entity.RoomAmenity
				for amenitiesRows.Next() {
					amenity := &entity.RoomAmenity{}
					err := amenitiesRows.Scan(
						&amenity.RoomID,
						&amenity.Name,
						&amenity.Description,
						&amenity.Quantity,
					)
					if err == nil {
						amenities = append(amenities, amenity)
					}
				}
				room.Amenities = amenities
			} else {
				room.Amenities = []*entity.RoomAmenity{} // Initialize with empty slice instead of nil
			}

			booking.Room = room
		} else {
			// Create default room with available fields only
			booking.Room = &entity.Room{
				ID:               booking.RoomID,
				Name:             fmt.Sprintf("Room %d", booking.RoomID),
				ClassificationID: 1,
				Classification:   "unknown",
				Capacity:         4,
				Description:      "",
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				Amenities:        []*entity.RoomAmenity{}, // Initialize with empty slice
			}
		}

		// Load related tenant with complete details including is_afirmasi and jurusan
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
			       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
			       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
			       COALESCE(t.nim, ''), COALESCE(t.is_afirmasi, false), COALESCE(t.jurusan, ''),
			       COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
			       COALESCE(t.distance_to_campus, 0),
			       t.created_at, t.updated_at, u.role_id, COALESCE(r.name, 'user') as role_name, 
			       r.role_id as actual_role_id
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			LEFT JOIN tenant_types tt ON t.type_id = tt.type_id
			LEFT JOIN roles r ON u.role_id = r.role_id
			WHERE t.tenant_id = $1
		`
		tenant := &entity.Tenant{}
		var userName, tenantTypeName, roleName string
		var userID, userRoleID, actualTypeId, actualRoleId int
		var isAfirmasi bool
		var jurusan string
		err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
			&tenant.ID,
			&userID,
			&tenant.Email,
			&userName,
			&tenant.TypeID,
			&tenantTypeName,
			&actualTypeId,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.NIM,
			&isAfirmasi, // NEW
			&jurusan,    // NEW
			&tenant.HomeLatitude,
			&tenant.HomeLongitude,
			&tenant.DistanceToCampus,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
			&userRoleID,
			&roleName,
			&actualRoleId,
		)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, 0, fmt.Errorf("error fetching tenant data: %w", err)
			}
			// Create a default tenant if no tenant found
			tenant = &entity.Tenant{
				ID:               booking.TenantID,
				UserID:           0,
				Name:             "Unknown User",
				Email:            "unknown@example.com",
				TypeID:           1,
				Gender:           "U",
				Phone:            "",
				Address:          "",
				NIM:              sql.NullString{String: "", Valid: false},
				IsAfirmasi:       false, // NEW: Default isAfirmasi
				Jurusan:          "",    // NEW: Default jurusan
				HomeLatitude:     0,
				HomeLongitude:    0,
				DistanceToCampus: 0,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				TenantType:       "unknown",
				RoleID:           1,
				RoleName:         "user",
			}
		} else {
			// Properly populate the tenant object
			tenant.UserID = userID
			tenant.TypeID = actualTypeId
			tenant.Name = userName
			tenant.TenantType = tenantTypeName
			tenant.RoleID = actualRoleId
			tenant.RoleName = roleName
			tenant.IsAfirmasi = isAfirmasi // NEW: Set isAfirmasi
			tenant.Jurusan = jurusan       // NEW: Set jurusan
		}

		booking.Tenant = tenant
	}

	return bookings, total, nil
}

// GetRoomBookings retrieves bookings for a specific room
func (r *BookingRepository) GetRoomBookings(ctx context.Context, roomID int) ([]*entity.Booking, int, error) { // Adjusted signature
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
		       b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.room_id = $1
		ORDER BY b.check_in DESC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, 0, err // Adjusted return
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err // Adjusted return
		}

		// Load tenant details - fix the query to use tenant_id instead of id
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, u.email, u.full_name as name, tt.name as tenant_type,
				t.gender, t.phone, t.address, t.created_at, t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE t.tenant_id = $1
		`
		tenant := &entity.Tenant{}
		err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
			&tenant.ID,
			&tenant.UserID,
			&tenant.Email,
			&tenant.Name,
			&tenant.TenantType,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		)
		if err == nil {
			booking.Tenant = tenant
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err // Adjusted return
	}

	return bookings, len(bookings), nil // Adjusted return
}

// GetOverlappingBookings checks for bookings that overlap with the given date range for a specific room.
func (r *BookingRepository) GetOverlappingBookings(ctx context.Context, roomID int, startDate, endDate time.Time, excludeBookingID ...int) ([]*entity.Booking, int, error) { // Adjusted signature
	query := `
		SELECT booking_id, tenant_id, room_id, check_in, check_out, total_amount, status, created_at, updated_at
		FROM bookings
		WHERE room_id = $1
		  AND status NOT IN ('rejected', 'cancelled', 'completed') 
		  AND ($2 < check_out AND $3 > check_in)
	`
	args := []interface{}{roomID, startDate, endDate}

	// Exclude a specific booking ID if provided (for update scenarios)
	if len(excludeBookingID) > 0 && excludeBookingID[0] > 0 {
		query += fmt.Sprintf(" AND booking_id != $%d", len(args)+1)
		args = append(args, excludeBookingID[0])
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err // Adjusted return
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.TotalAmount,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err // Adjusted return
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err // Adjusted return
	}

	return bookings, len(bookings), nil // Adjusted return
}

// CountActiveBookingsForRoom counts active bookings for a room in a date range
func (r *BookingRepository) CountActiveBookingsForRoom(ctx context.Context, roomID int, startDate, endDate time.Time) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM bookings b
		WHERE b.room_id = $1
		  AND b.status NOT IN ('rejected', 'cancelled', 'completed') 
		  AND ($2 < b.check_out AND $3 > b.check_in)
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, roomID, startDate, endDate).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count active bookings: %w", err)
	}

	return count, nil
}

// HasOverlappingBookingForTenant checks if a tenant already has a booking in the given date range
func (r *BookingRepository) HasOverlappingBookingForTenant(ctx context.Context, tenantID int, startDate, endDate time.Time, excludeBookingID ...int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM bookings b
			WHERE b.tenant_id = $1
			  AND b.status NOT IN ('rejected', 'cancelled', 'completed')
			  AND ($2 < b.check_out AND $3 > b.check_in)
		)
	`

	// Add exclusion for specific booking if needed
	if len(excludeBookingID) > 0 {
		query = query[:len(query)-1] + " AND b.booking_id != $4)"
	}

	var exists bool
	var err error

	if len(excludeBookingID) > 0 {
		err = r.db.QueryRowContext(ctx, query, tenantID, startDate, endDate, excludeBookingID[0]).Scan(&exists)
	} else {
		err = r.db.QueryRowContext(ctx, query, tenantID, startDate, endDate).Scan(&exists)
	}

	if err != nil {
		return false, fmt.Errorf("failed to check tenant overlapping bookings: %w", err)
	}

	return exists, nil
}

// GetCurrentAndUpcomingBookingsByTenant retrieves current and upcoming bookings for a tenant.
func (r *BookingRepository) GetCurrentAndUpcomingBookingsByTenant(ctx context.Context, tenantID string) ([]*entity.Booking, int, error) { // Adjusted signature
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, b.total_amount, b.status, b.created_at, b.updated_at,
		       r.name as room_name, rc.name as room_classification, rt.name as room_rental_type
		FROM bookings b
		JOIN rooms r ON b.room_id = r.room_id
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON b.rental_type_id = rt.rental_type_id
		WHERE b.tenant_id = $1
		  AND b.status IN ('approved', 'pending') 
		  AND b.check_out >= $2 
		ORDER BY b.check_in ASC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, time.Now())
	if err != nil {
		return nil, 0, err // Adjusted return
	}
	defer rows.Close()
	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{Room: &entity.Room{}}
		err := rows.Scan(
			&booking.BookingID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.TotalAmount,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
			&booking.Room.Name,
			&booking.Room.Classification,
		)
		if err != nil {
			return nil, 0, err // Adjusted return
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err // Adjusted return
	}

	return bookings, len(bookings), nil // Adjusted return
}

// GetActiveBookingByTenantAndRoom retrieves an active booking for a specific tenant and room.
func (r *BookingRepository) GetActiveBookingByTenantAndRoom(ctx context.Context, tenantID string, roomID int) (*entity.Booking, error) {
	query := `
		SELECT booking_id, tenant_id, room_id, check_in, check_out, total_amount, status, created_at, updated_at
		FROM bookings
		WHERE tenant_id = $1
		  AND room_id = $2
		  AND status = 'approved' 
		  AND check_out >= $3 
		ORDER BY check_in ASC
		LIMIT 1
	`

	booking := &entity.Booking{}
	err := r.db.QueryRowContext(ctx, query, tenantID, roomID, time.Now()).Scan(
		&booking.BookingID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.TotalAmount, // Added TotalAmount
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no active booking found for this tenant and room")
		}
		return nil, err
	}

	return booking, nil
}

// GetBookingPaymentStatus retrieves payment status information for a booking
func (r *BookingRepository) GetBookingPaymentStatus(ctx context.Context, bookingID int) (*entity.BookingPaymentStatus, float64, float64, *time.Time, error) {
	var totalAmount, paidAmount float64
	var lastPaymentDate sql.NullTime // Use sql.NullTime for nullable time

	// Get total amount for the booking
	err := r.db.QueryRowContext(ctx, "SELECT total_amount FROM bookings WHERE booking_id = $1", bookingID).Scan(&totalAmount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0.0, 0.0, nil, fmt.Errorf("booking not found with ID %d", bookingID)
		}
		return nil, 0.0, 0.0, nil, fmt.Errorf("error fetching total amount for booking %d: %w", bookingID, err)
	}

	// Get sum of verified payments and the latest payment date
	query := `
		SELECT COALESCE(SUM(amount), 0), MAX(payment_date)
		FROM payments
		WHERE booking_id = $1 AND status = 'verified'
	`
	err = r.db.QueryRowContext(ctx, query, bookingID).Scan(&paidAmount, &lastPaymentDate)
	if err != nil && !errors.Is(err, sql.ErrNoRows) { // sql.ErrNoRows is fine if no payments yet
		return nil, 0.0, 0.0, nil, fmt.Errorf("error fetching paid amount for booking %d: %w", bookingID, err)
	}

	// Determine payment status
	var paymentStatus string
	if paidAmount >= totalAmount && totalAmount > 0 { // ensure totalAmount is not zero to avoid division by zero or incorrect "paid" status for 0 amount bookings
		paymentStatus = string(entity.BookingPaymentStatusPaid)
	} else if paidAmount > 0 {
		paymentStatus = string(entity.BookingPaymentStatusPartiallyPaid)
	} else {
		paymentStatus = string(entity.BookingPaymentStatusUnpaid)
	}

	var lastPaymentTimePtr *time.Time
	if lastPaymentDate.Valid {
		lastPaymentTimePtr = &lastPaymentDate.Time
	}

	// Calculate pending amount
	pendingAmount := totalAmount - paidAmount
	if pendingAmount < 0 {
		pendingAmount = 0
	}

	// Create BookingPaymentStatus struct
	bookingPaymentStatus := &entity.BookingPaymentStatus{
		BookingID:       bookingID,
		TotalAmount:     totalAmount,
		PaidAmount:      paidAmount,
		PendingAmount:   pendingAmount,
		PaymentStatus:   paymentStatus,
		LastPaymentDate: lastPaymentTimePtr,
		Payments:        []entity.Payment{},  // Initialize empty, will be populated by usecase if needed
		Invoices:        []*entity.Invoice{}, // Initialize empty, will be populated by usecase if needed
	}

	return bookingPaymentStatus, totalAmount, paidAmount, lastPaymentTimePtr, nil
}

// UpdatePaymentStatusForBooking updates the payment status for a booking
func (r *BookingRepository) UpdatePaymentStatusForBooking(ctx context.Context, bookingID int, status string) error {
	query := `
        UPDATE bookings 
        SET payment_status = $1,
            updated_at = $2
        WHERE booking_id = $3
    `
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), bookingID)
	if err != nil {
		return fmt.Errorf("failed to update booking payment status: %w", err)
	}

	return nil
}

// UpdateStatus updates the status of a booking
func (r *BookingRepository) UpdateStatus(ctx context.Context, bookingID int, status string) error {
	query := `
        UPDATE bookings 
        SET status = $1, updated_at = $2
        WHERE booking_id = $3
    `
	result, err := r.db.ExecContext(ctx, query, status, time.Now(), bookingID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("booking not found")
	}

	return nil
}

// Update updates a booking in the database
func (r *BookingRepository) Update(ctx context.Context, booking *entity.Booking) error {
	booking.UpdatedAt = time.Now()

	query := `
		UPDATE bookings
		SET tenant_id = $1,
			room_id = $2,
			check_in = $3,
			check_out = $4,
			total_amount = $5,
			status = $6,
			payment_status = $7,
			updated_at = $8
		WHERE booking_id = $9
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		booking.TenantID,
		booking.RoomID,
		booking.CheckIn,
		booking.CheckOut,
		booking.TotalAmount,
		booking.Status,
		booking.PaymentStatus,
		booking.UpdatedAt,
		booking.BookingID,
	)

	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	return nil
}

// SynchronizeBookingStatus updates the booking status based on payment status
func (r *BookingRepository) SynchronizeBookingStatus(ctx context.Context, bookingID int, paymentStatus string) error {
	query := `
        UPDATE bookings
        SET 
            payment_status = $1,
            status = CASE 
                WHEN $1 = 'paid' AND status = 'pending' THEN 'approved'::booking_status
                ELSE status
            END,
            updated_at = NOW()
        WHERE booking_id = $2
    `
	_, err := r.db.ExecContext(ctx, query, paymentStatus, bookingID)
	return err
}

// UpdateStatusWithApproval updates the status and approval fields of a booking
func (r *BookingRepository) UpdateStatusWithApproval(ctx context.Context, bookingID int, status string, approverID int, approverRole string, notes string) error {
	query := `
        UPDATE bookings 
        SET status = $1, 
            approved_by_user_id = $2,
            approved_by_role = $3,
            approval_notes = $4,
            approved_at = $5,
            updated_at = $6
        WHERE booking_id = $7
    `
	now := time.Now()

	// Handle approval fields based on status
	var approvedByUserID interface{}
	var approvedByRole interface{}
	var approvalNotes interface{}
	var approvedAt interface{}

	switch status {
	case "approved":
		approvedByUserID = approverID
		approvedByRole = approverRole
		approvalNotes = notes
		approvedAt = now
	case "rejected":
		// For rejected bookings, still record who rejected it
		approvedByUserID = approverID
		approvedByRole = approverRole
		approvalNotes = notes
		approvedAt = now
	}
	// For other statuses (pending, etc.), leave approval fields as NULL

	result, err := r.db.ExecContext(ctx, query, status, approvedByUserID, approvedByRole, approvalNotes, approvedAt, now, bookingID)
	if err != nil {
		return fmt.Errorf("failed to update booking status with approval: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("booking with ID %d not found", bookingID)
	}

	return nil
}
