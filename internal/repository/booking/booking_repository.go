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

// Create inserts a new booking into the database
func (r *BookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	now := time.Now()
	booking.CreatedAt = now
	booking.UpdatedAt = now
	booking.Status = entity.BookingStatusPending // Default status is pending

	// total_amount is now calculated in the usecase and passed in the booking entity
	query := `
		INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING booking_id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		booking.TenantID,
		booking.RoomID,
		booking.CheckIn,
		booking.CheckOut,
		booking.TotalAmount,
		booking.Status,
		booking.CreatedAt,
		booking.UpdatedAt,
	).Scan(&booking.BookingID)

	return err
}

// GetByID retrieves a booking by ID with full details
func (r *BookingRepository) GetByID(ctx context.Context, id int) (*entity.Booking, error) {
	// Query booking details with proper column names
	query := `
		SELECT booking_id, tenant_id, room_id, check_in as start_date, check_out as end_date, 
		       total_amount, status, created_at, updated_at
		FROM bookings
		WHERE booking_id = $1
	`

	booking := &entity.Booking{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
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
		return nil, fmt.Errorf("error fetching booking: %w", err)
	}

	// Ensure the dates are in the proper format
	booking.CheckIn = booking.CheckIn.UTC()
	booking.CheckOut = booking.CheckOut.UTC()

	// Load related room with all its details
	roomQuery := `
		SELECT r.room_id, r.name, r.classification_id, rc.name as classification_name, 
		       r.rental_type_id, rt.name as rental_type_name, 
		       COALESCE(r.rate_id, 0), r.rate, COALESCE(r.capacity, 4), 
		       COALESCE(r.description, ''), r.created_at, r.updated_at,
		       rc.classification_id, rt.rental_type_id
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE r.room_id = $1
	`
	room := &entity.Room{}
	var classificationName, rentalTypeName string
	var actualClassificationId, actualRentalTypeId int
	err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
		&room.ID,
		&room.Name,
		&room.ClassificationID,
		&classificationName,
		&room.RentalTypeID,
		&rentalTypeName,
		&room.RateID,
		&room.Rate,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
		&actualClassificationId,
		&actualRentalTypeId,
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("error fetching room data: %w", err)
		}
		// Create a default room if no room found
		room = &entity.Room{
			ID:               booking.RoomID,
			Name:             fmt.Sprintf("Room %d", booking.RoomID),
			ClassificationID: 1,
			Classification:   "unknown",
			RentalTypeID:     1,
			RentalType:       "unknown",
			RateID:           1,
			Rate:             booking.TotalAmount,
			Capacity:         4,
			Description:      "",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
	} else {
		// Ensure we have the actual IDs from the database
		room.ClassificationID = actualClassificationId
		room.RentalTypeID = actualRentalTypeId
		room.Classification = classificationName
		room.RentalType = rentalTypeName
	}
	booking.Room = room

	// Load room amenities
	amenitiesQuery := `
		SELECT ra.room_id, ra.feature_id, COALESCE(ra.quantity, 1), 
		       rf.name, COALESCE(rf.description, '')
		FROM room_amenities ra
		JOIN room_features rf ON ra.feature_id = rf.feature_id
		WHERE ra.room_id = $1
	`
	amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("error fetching room amenities: %w", err)
	}

	var amenities []*entity.RoomAmenity
	if amenitiesRows != nil {
		defer amenitiesRows.Close()

		for amenitiesRows.Next() {
			amenity := &entity.RoomAmenity{}
			feature := &entity.RoomFeature{}
			err := amenitiesRows.Scan(
				&amenity.RoomID,
				&amenity.FeatureID,
				&amenity.Quantity,
				&feature.Name,
				&feature.Description,
			)
			if err != nil {
				return nil, fmt.Errorf("error scanning room amenity: %w", err)
			}
			feature.ID = amenity.FeatureID
			amenity.Feature = feature
			amenities = append(amenities, amenity)
		}
	}
	room.Amenities = amenities

	// Load related tenant with complete details
	tenantQuery := `
		SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
		       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
		       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
		       COALESCE(t.nim, ''), COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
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
			return nil, fmt.Errorf("error fetching tenant data: %w", err)
		}
		// Create a default tenant if no tenant found
		tenant = &entity.Tenant{
			ID:               booking.TenantID,
			UserID:           0, // Changed from "0" to integer 0
			Name:             "Unknown User",
			Email:            "unknown@example.com",
			TypeID:           1,
			Gender:           "U",
			Phone:            "",
			Address:          "",
			NIM:              "",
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
		tenant.UserID = userID // Direct integer assignment, not string conversion
		tenant.TypeID = actualTypeId
		tenant.Name = userName
		tenant.TenantType = tenantTypeName
		tenant.RoleID = actualRoleId
		tenant.RoleName = roleName
	}

	// No need to create separate User and TenantType objects
	// as they're already part of the Tenant struct

	booking.Tenant = tenant

	// Load approvals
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
	approvalsRows, err := r.db.QueryContext(ctx, approvalsQuery, booking.BookingID) // Use BookingID instead of ID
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
	booking.Approvals = approvals

	// Load invoice if exists
	invoiceQuery := `
		SELECT i.invoice_id, i.booking_id, COALESCE(i.payment_method, 'Bank Transfer'), 
		       COALESCE(i.invoice_no, ''), i.issued_at, 
		       COALESCE(i.due_date, now() + interval '7 days'), 
		       i.amount, COALESCE(i.status, 'pending'), 
		       COALESCE(i.midtrans_payment_id, ''), 
		       COALESCE(i.receipt_url, ''), 
		       COALESCE(i.paid_at, '0001-01-01'::timestamp), 
		       i.updated_at
		FROM invoices i
		WHERE i.booking_id = $1
		LIMIT 1
	`
	invoice := &entity.Invoice{}
	err = r.db.QueryRowContext(ctx, invoiceQuery, booking.BookingID).Scan( // Use BookingID instead of ID
		&invoice.InvoiceID, // Use InvoiceID instead of ID
		&invoice.BookingID,
		&invoice.PaymentMethod,
		&invoice.InvoiceNo,
		&invoice.IssuedAt,
		&invoice.DueDate,
		&invoice.Amount,
		&invoice.Status,
		&invoice.MidtransPaymentID,
		&invoice.ReceiptURL,
		&invoice.PaidAt,
		&invoice.UpdatedAt,
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("error fetching invoice data: %w", err)
		}
		// No invoice found, leave it as nil
		booking.Invoices = nil // Use Invoices instead of Invoice (slice)
	} else {
		booking.Invoices = []*entity.Invoice{invoice} // Add to invoice slice
	}

	return booking, nil
}

// GetAll retrieves all bookings
func (r *BookingRepository) GetAll(ctx context.Context) ([]*entity.Booking, error) {
	query := `
		SELECT booking_id, tenant_id, room_id, start_date, end_date, total_amount, status, created_at, updated_at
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
	if limit < 1 {
		limit = 10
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

	// Get bookings with pagination
	// Corrected query construction using placeholders that are part of the baseQuery and filterQuery strings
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

		// Validate dates - this is crucial
		if booking.CheckIn.IsZero() {
			booking.CheckIn = time.Now() // Provide a default value for debugging
			fmt.Printf("Warning: Booking %d has zero check_in\n", booking.BookingID)
		}

		if booking.CheckOut.IsZero() {
			booking.CheckOut = time.Now().AddDate(0, 0, 1) // Provide a default value for debugging
			fmt.Printf("Warning: Booking %d has zero check_out\n", booking.BookingID)
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load room details with all necessary IDs
	for _, booking := range bookings {
		roomQuery := `
			SELECT r.room_id, r.name, 
			       rc.classification_id, rc.name AS classification_name, 
			       rt.rental_type_id, rt.name AS rental_type_name, 
			       COALESCE(r.rate_id, 1) AS rate_id, 
			       r.rate, r.capacity, r.description, 
			       r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		var classificationName, rentalTypeName string
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.ClassificationID,
			&classificationName,
			&room.RentalTypeID,
			&rentalTypeName,
			&room.RateID,
			&room.Rate,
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
			room.RentalType = rentalTypeName

			// Fetch amenities for the room
			amenitiesQuery := `
				SELECT ra.room_id, ra.feature_id, COALESCE(ra.quantity, 1),
				       rf.name, COALESCE(rf.description, '')
				FROM room_amenities ra
				JOIN room_features rf ON ra.feature_id = rf.feature_id
				WHERE ra.room_id = $1
			`
			amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
			if err == nil {
				defer amenitiesRows.Close()

				var amenities []*entity.RoomAmenity
				for amenitiesRows.Next() {
					amenity := &entity.RoomAmenity{}
					feature := &entity.RoomFeature{}
					err := amenitiesRows.Scan(
						&amenity.RoomID,
						&amenity.FeatureID,
						&amenity.Quantity,
						&feature.Name,
						&feature.Description,
					)
					if err == nil {
						feature.ID = amenity.FeatureID
						amenity.Feature = feature
						amenities = append(amenities, amenity)
					}
				}
				room.Amenities = amenities
			} else {
				room.Amenities = []*entity.RoomAmenity{} // Initialize with empty slice instead of nil
			}

			booking.Room = room
		} else {
			// Create default room with non-zero IDs
			booking.Room = &entity.Room{
				ID:               booking.RoomID,
				Name:             fmt.Sprintf("Room %d", booking.RoomID),
				ClassificationID: 1,
				Classification:   "unknown",
				RentalTypeID:     1,
				RentalType:       "unknown",
				RateID:           1,
				Rate:             booking.TotalAmount,
				Capacity:         4,
				Description:      "",
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				Amenities:        []*entity.RoomAmenity{}, // Initialize with empty slice
			}
		}

		// Load related tenant with complete details
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
			       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
			       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
			       COALESCE(t.nim, ''), COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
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
				NIM:              "",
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

	// Load room details with all necessary IDs
	for _, booking := range bookings {
		roomQuery := `
			SELECT r.room_id, r.name, 
			       rc.classification_id, rc.name AS classification_name, 
			       rt.rental_type_id, rt.name AS rental_type_name, 
			       COALESCE(r.rate_id, 1) AS rate_id, 
			       r.rate, r.capacity, r.description, 
			       r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		var classificationName, rentalTypeName string
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.ClassificationID,
			&classificationName,
			&room.RentalTypeID,
			&rentalTypeName,
			&room.RateID,
			&room.Rate,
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
			room.RentalType = rentalTypeName

			// Fetch amenities for the room
			amenitiesQuery := `
				SELECT ra.room_id, ra.feature_id, COALESCE(ra.quantity, 1),
				       rf.name, COALESCE(rf.description, '')
				FROM room_amenities ra
				JOIN room_features rf ON ra.feature_id = rf.feature_id
				WHERE ra.room_id = $1
			`
			amenitiesRows, err := r.db.QueryContext(ctx, amenitiesQuery, room.ID)
			if err == nil {
				defer amenitiesRows.Close()

				var amenities []*entity.RoomAmenity
				for amenitiesRows.Next() {
					amenity := &entity.RoomAmenity{}
					feature := &entity.RoomFeature{}
					err := amenitiesRows.Scan(
						&amenity.RoomID,
						&amenity.FeatureID,
						&amenity.Quantity,
						&feature.Name,
						&feature.Description,
					)
					if err == nil {
						feature.ID = amenity.FeatureID
						amenity.Feature = feature
						amenities = append(amenities, amenity)
					}
				}
				room.Amenities = amenities
			} else {
				room.Amenities = []*entity.RoomAmenity{} // Initialize with empty slice instead of nil
			}

			booking.Room = room
		} else {
			// Create default room with non-zero IDs
			booking.Room = &entity.Room{
				ID:               booking.RoomID,
				Name:             fmt.Sprintf("Room %d", booking.RoomID),
				ClassificationID: 1,
				Classification:   "unknown",
				RentalTypeID:     1,
				RentalType:       "unknown",
				RateID:           1,
				Rate:             booking.TotalAmount,
				Capacity:         4,
				Description:      "",
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
				Amenities:        []*entity.RoomAmenity{}, // Initialize with empty slice
			}
		}

		// Load related tenant with complete details
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, '') as name, 
			       t.type_id, COALESCE(tt.name, 'unknown') as tenant_type, tt.type_id,
			       COALESCE(t.gender, 'U'), COALESCE(t.phone, ''), COALESCE(t.address, ''), 
			       COALESCE(t.nim, ''), COALESCE(t.home_latitude, 0), COALESCE(t.home_longitude, 0), 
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
				NIM:              "",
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
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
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
			&booking.Room.RentalType,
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
func (r *BookingRepository) GetBookingPaymentStatus(ctx context.Context, bookingID int) (*entity.BookingPaymentStatus, error) {
	status := &entity.BookingPaymentStatus{
		BookingID: bookingID,
		Status:    "unpaid", // Default status
	}

	// Query to get the total amount for the booking
	bookingQuery := `SELECT total_amount FROM bookings WHERE booking_id = $1`
	err := r.db.QueryRowContext(ctx, bookingQuery, bookingID).Scan(&status.TotalAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking total amount: %w", err)
	}

	// Query to sum all verified payments for this booking
	verifiedQuery := `
		SELECT COALESCE(SUM(amount), 0) 
		FROM payments 
		WHERE booking_id = $1 AND status = 'verified'
	`
	err = r.db.QueryRowContext(ctx, verifiedQuery, bookingID).Scan(&status.PaidAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified payment amount: %w", err)
	}

	// Query to sum all pending payments for this booking
	pendingQuery := `
		SELECT COALESCE(SUM(amount), 0) 
		FROM payments 
		WHERE booking_id = $1 AND status = 'pending'
	`
	err = r.db.QueryRowContext(ctx, pendingQuery, bookingID).Scan(&status.PendingAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payment amount: %w", err)
	}

	// Get latest payment date
	dateQuery := `
		SELECT COALESCE(MAX(payment_date), NULL)
		FROM payments
		WHERE booking_id = $1 AND payment_date IS NOT NULL
	`
	var lastPaymentDate sql.NullTime
	err = r.db.QueryRowContext(ctx, dateQuery, bookingID).Scan(&lastPaymentDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get last payment date: %w", err)
	}

	if lastPaymentDate.Valid {
		status.LastPaymentDate = &lastPaymentDate.Time
	}

	// Determine payment status based on amounts
	if status.PaidAmount >= status.TotalAmount {
		status.Status = "paid"
	} else if status.PaidAmount > 0 {
		status.Status = "partially_paid"
	} else {
		status.Status = "unpaid"
	}

	// Get payments for this booking (using manual scan instead of SelectContext)
	paymentsQuery := `
		SELECT p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount, 
		       p.status, p.payment_method, p.payment_channel, p.transaction_id,
		       p.payment_url, p.payment_date, p.verified_at, p.verified_by, 
		       p.notes, p.created_at, p.updated_at
		FROM payments p
		WHERE p.booking_id = $1
		ORDER BY p.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, paymentsQuery, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to query payments: %w", err)
	}
	defer rows.Close()

	payments := []*entity.Payment{}
	for rows.Next() {
		payment := &entity.Payment{}
		var invoiceID, verifiedBy sql.NullInt32
		var paymentDate, verifiedAt sql.NullTime

		err := rows.Scan(
			&payment.PaymentID,
			&payment.BookingID,
			&payment.TenantID,
			&invoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment: %w", err)
		}

		// Handle nullable fields
		if invoiceID.Valid {
			invID := int(invoiceID.Int32)
			payment.InvoiceID = &invID
		}

		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			vBy := int(verifiedBy.Int32)
			payment.VerifiedBy = &vBy
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating payment rows: %w", err)
	}

	status.Payments = payments

	return status, nil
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
