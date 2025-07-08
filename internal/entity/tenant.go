package entity

import (
	"database/sql"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TenantRelatedData holds related data for comprehensive tenant details
type TenantRelatedData struct {
	Bookings  []*Booking  `json:"bookings,omitempty"`
	Payments  []Payment   `json:"payments,omitempty"`
	Invoices  []Invoice   `json:"invoices,omitempty"`
	Documents []*Document `json:"documents,omitempty"`
}

// Tenant represents a tenant entity in the system
type Tenant struct {
	ID                int            `db:"tenant_id" json:"id"`
	UserID            int            `db:"user_id" json:"user_id"`
	TypeID            int            `db:"type_id" json:"type_id"`
	Email             string         `db:"email" json:"email"`             // From users table
	Name              string         `db:"name" json:"name"`               // From users table (full_name)
	TenantType        string         `db:"tenant_type" json:"tenant_type"` // mahasiswa, non_mahasiswa
	Gender            string         `db:"gender" json:"gender"`           // 'L' or 'P'
	Phone             string         `db:"phone" json:"phone"`
	Address           string         `db:"address" json:"address"`
	HomeLatitude      float64        `db:"home_latitude" json:"home_latitude"`
	HomeLongitude     float64        `db:"home_longitude" json:"home_longitude"`
	DistanceToCampus  float64        `db:"distance_to_campus" json:"distance_to_campus"`
	NIM               sql.NullString `db:"nim" json:"nim"`                 // Student ID number (nullable for non-mahasiswa)
	IsAfirmasi        bool           `db:"is_afirmasi" json:"is_afirmasi"` // Whether student is afirmasi (only for mahasiswa)
	Jurusan           string         `db:"jurusan" json:"jurusan"`         // Student's major/department (only for mahasiswa)
	Password          string         `db:"password" json:"-"`              // Hashed password, not returned in API responses
	IsVerified        bool           `db:"is_verified" json:"is_verified"` // Whether the email is verified
	VerificationToken string         `db:"verification_token" json:"-"`    // Email verification token
	TokenExpiresAt    time.Time      `db:"token_expires_at" json:"-"`      // When the verification token expires
	CreatedAt         time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at" json:"updated_at"`

	// User-related fields (added)
	RoleID        int       `db:"role_id" json:"role_id"`
	RoleName      string    `db:"role_name" json:"role_name"`
	UserCreatedAt time.Time `db:"user_created_at" json:"user_created_at"`
	UserUpdatedAt time.Time `db:"user_updated_at" json:"user_updated_at"`

	// RelatedData holds temporary related data for the tenant
	RelatedData *TenantRelatedData `json:"related_data,omitempty"`

	// CurrentRoomAssignment holds the tenant's current room assignment (populated separately)
	CurrentRoomAssignment *RoomAssignment `json:"current_room_assignment,omitempty"`
}

// Helper methods for NIM handling
// GetNIMValue returns the NIM value as a string, empty string if NULL
func (t *Tenant) GetNIMValue() string {
	if t.NIM.Valid {
		return t.NIM.String
	}
	return ""
}

// SetNIMValue sets the NIM value from a string
func (t *Tenant) SetNIMValue(nim string) {
	if nim == "" {
		t.NIM = sql.NullString{String: "", Valid: false}
	} else {
		t.NIM = sql.NullString{String: nim, Valid: true}
	}
}

// HasNIM returns true if the tenant has a valid NIM (typically mahasiswa)
func (t *Tenant) HasNIM() bool {
	return t.NIM.Valid && t.NIM.String != ""
}

// ToProto converts a Tenant entity to a Tenant proto message
func (t *Tenant) ToProto() *base.Tenant {
	if t == nil {
		fmt.Println("ToProto called with nil tenant")
		return nil
	}

	// Debug logging
	fmt.Printf("Converting tenant to proto - ID: %d, Name: %s, Type: %s, RoleID: %d, RoleName: %s\n",
		t.ID, t.Name, t.TenantType, t.RoleID, t.RoleName)

	// No need to convert IDs since they're already integers
	tenantId := int32(t.ID)
	userId := int32(t.UserID)

	// Simplified tenant type mapping
	typeId := int32(t.TypeID)
	if typeId == 0 {
		switch t.TenantType {
		case "mahasiswa":
			typeId = 1
		case "non_mahasiswa":
			typeId = 2
		default:
			typeId = 0 // Unknown type
		}
	}

	// Ensure we have valid timestamps
	createdAt := t.CreatedAt
	updatedAt := t.UpdatedAt
	userCreatedAt := t.UserCreatedAt
	userUpdatedAt := t.UserUpdatedAt

	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}
	if userCreatedAt.IsZero() {
		userCreatedAt = time.Now()
	}
	if userUpdatedAt.IsZero() {
		userUpdatedAt = time.Now()
	}

	// Create user object with complete information
	user := &base.User{
		UserId:   userId,
		RoleId:   int32(t.RoleID),
		FullName: t.Name,
		Email:    t.Email,
		// Don't include password hash in responses
		CreatedAt: timestamppb.New(userCreatedAt),
		UpdatedAt: timestamppb.New(userUpdatedAt),
		Role: &base.Role{
			RoleId: int32(t.RoleID),
			Name:   t.RoleName,
		},
	}
	protoTenant := &base.Tenant{
		TenantId:     tenantId,
		UserId:       userId,
		TypeId:       typeId,
		Gender:       t.Gender,
		Phone:        t.Phone,
		Address:      t.Address,
		HomeLatitude: t.HomeLatitude, HomeLongitude: t.HomeLongitude,
		DistanceToCampus: t.DistanceToCampus,
		Nim:              t.GetNIMValue(),
		IsAfirmasi:       t.IsAfirmasi,
		Jurusan:          t.Jurusan,
		CreatedAt:        timestamppb.New(createdAt),
		UpdatedAt:        timestamppb.New(updatedAt),
		// Populate nested objects
		TenantType: &base.TenantType{
			TypeId: typeId,
			Name:   t.TenantType,
		},
		User: user,
	}

	fmt.Printf("Successfully converted tenant ID %d to proto with tenant_id %d\n", t.ID, tenantId)
	return protoTenant
}

// FromProto populates a Tenant entity from a Tenant proto message
func (t *Tenant) FromProto(proto *base.Tenant) {
	if proto == nil {
		return
	}

	// Convert proto fields directly to Go struct fields
	t.ID = int(proto.TenantId)
	t.UserID = int(proto.UserId)
	t.TypeID = int(proto.TypeId)

	// Simplified tenant type mapping
	if proto.TenantType != nil && proto.TenantType.Name != "" {
		t.TenantType = proto.TenantType.Name
	} else {
		// Just map directly from type ID
		switch proto.TypeId {
		case 1:
			t.TenantType = "mahasiswa"
		case 2:
			t.TenantType = "non_mahasiswa"
		default:
			t.TenantType = "unknown" // Default value for invalid types
		}
	}

	// Get Name and Email from the User object if available
	if proto.User != nil {
		t.Email = proto.User.Email
		t.Name = proto.User.FullName
		t.RoleID = int(proto.User.RoleId)

		if proto.User.Role != nil {
			t.RoleName = proto.User.Role.Name
		}

		if proto.User.CreatedAt != nil {
			t.UserCreatedAt = proto.User.CreatedAt.AsTime()
		}

		if proto.User.UpdatedAt != nil {
			t.UserUpdatedAt = proto.User.UpdatedAt.AsTime()
		}
	}

	t.Gender = proto.Gender
	t.Phone = proto.Phone
	t.Address = proto.Address
	t.HomeLatitude = proto.HomeLatitude
	t.HomeLongitude = proto.HomeLongitude
	t.DistanceToCampus = proto.DistanceToCampus
	t.SetNIMValue(proto.Nim)
	t.IsAfirmasi = proto.IsAfirmasi
	t.Jurusan = proto.Jurusan

	if proto.CreatedAt != nil {
		t.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		t.UpdatedAt = proto.UpdatedAt.AsTime()
	}
}

// ToDetailProto converts a Tenant entity to a TenantDetailResponse proto message
// This method uses the RelatedData field populated by the usecase layer
func (t *Tenant) ToDetailProto() *base.TenantDetailResponse {
	if t == nil {
		fmt.Println("ToDetailProto called with nil tenant")
		return nil
	}

	// First get the basic tenant proto
	basicProto := t.ToProto()
	if basicProto == nil {
		return nil
	}
	// Create the detailed response with basic tenant information
	detailResponse := &base.TenantDetailResponse{
		TenantId: basicProto.TenantId,
		UserId:   basicProto.UserId, TypeId: basicProto.TypeId,
		Gender:           basicProto.Gender,
		Phone:            basicProto.Phone,
		Address:          basicProto.Address,
		Nim:              basicProto.Nim,
		IsAfirmasi:       basicProto.IsAfirmasi,
		Jurusan:          basicProto.Jurusan,
		HomeLatitude:     basicProto.HomeLatitude,
		HomeLongitude:    basicProto.HomeLongitude,
		DistanceToCampus: basicProto.DistanceToCampus,
		CreatedAt:        basicProto.CreatedAt,
		UpdatedAt:        basicProto.UpdatedAt,
		User:             basicProto.User,
		TenantType:       basicProto.TenantType,
		IsVerified:       t.IsVerified,

		// Current room assignment (if any)
		CurrentRoomAssignment: nil, // Will be populated if available

		// Initialize empty slices for related data
		Documents: []*base.TenantDocumentSummary{},
		Bookings:  []*base.TenantBookingSummary{},
		Payments:  []*base.TenantPaymentSummary{},
		Invoices:  []*base.TenantInvoiceSummary{},

		// Initialize default statistics
		Statistics: &base.TenantStatistics{
			TotalBookings:         0,
			ActiveBookings:        0,
			CompletedBookings:     0,
			TotalAmountPaid:       0,
			OutstandingAmount:     0,
			ApprovedDocuments:     0,
			PendingDocuments:      0,
			RejectedDocuments:     0,
			RegistrationDate:      basicProto.CreatedAt,
			DaysAsTenant:          0,
			HasOverduePayments:    false,
			AverageMonthlyPayment: 0,
		},
	}

	// Add current room assignment if available
	if t.CurrentRoomAssignment != nil {
		detailResponse.CurrentRoomAssignment = t.CurrentRoomAssignment.ToProto()
	}

	// Populate related data if available
	if t.RelatedData != nil {
		detailResponse.Documents = t.convertDocumentsToProto(t.RelatedData.Documents)
		detailResponse.Bookings = t.convertBookingsToProto(t.RelatedData.Bookings)
		detailResponse.Payments = t.convertPaymentsToProto(t.RelatedData.Payments)
		detailResponse.Invoices = t.convertInvoicesToProto(t.RelatedData.Invoices)

		// Calculate and populate statistics
		detailResponse.Statistics = t.calculateStatistics(t.RelatedData)
	}

	return detailResponse
}

// TenantList represents a list of tenants
type TenantList []*Tenant

// ToProto converts a TenantList to a slice of proto Tenant messages
func (tl TenantList) ToProto() []*base.Tenant {
	if tl == nil {
		return nil
	}

	fmt.Printf("Converting tenant list with %d tenants to proto\n", len(tl))

	tenants := make([]*base.Tenant, 0, len(tl))
	for i, tenant := range tl {
		fmt.Printf("Converting tenant %d: %d - %s\n", i, tenant.ID, tenant.Name)
		protoTenant := tenant.ToProto()
		if protoTenant != nil {
			tenants = append(tenants, protoTenant)
		} else {
			fmt.Printf("WARNING: tenant.ToProto() returned nil for tenant %d: %d\n", i, tenant.ID)
		}
	}

	fmt.Printf("Returning %d proto tenants\n", len(tenants))
	return tenants
}

// ToDetailProto converts a TenantList to a slice of proto TenantDetailResponse messages
func (tl TenantList) ToDetailProto() []*base.TenantDetailResponse {
	if tl == nil {
		return nil
	}

	fmt.Printf("Converting tenant list with %d tenants to detailed proto\n", len(tl))

	tenants := make([]*base.TenantDetailResponse, 0, len(tl))
	for i, tenant := range tl {
		fmt.Printf("Converting tenant %d: %d - %s to detail proto\n", i, tenant.ID, tenant.Name)
		protoTenant := tenant.ToDetailProto()
		if protoTenant != nil {
			tenants = append(tenants, protoTenant)
		} else {
			fmt.Printf("WARNING: tenant.ToDetailProto() returned nil for tenant %d: %d\n", i, tenant.ID)
		}
	}

	fmt.Printf("Returning %d detailed proto tenants\n", len(tenants))
	return tenants
}

// TenantLoginCredentials represents login credentials for a tenant
type TenantLoginCredentials struct {
	Email    string
	Password string
}

// TenantRegistrationData represents registration data for a new tenant
type TenantRegistrationData struct {
	Email         string
	Password      string
	Name          string
	TenantType    string // mahasiswa, non_mahasiswa
	Gender        string // 'L' or 'P'
	Phone         string
	Address       string
	HomeLatitude  float64 // Added for location tracking
	HomeLongitude float64 // Added for location tracking
	NIM           string  // Added for student ID
	IsAfirmasi    bool    // Afirmasi status for mahasiswa only
	Jurusan       string  // Major/Department for mahasiswa only
}

// TenantResetPasswordData represents password reset data for a tenant
type TenantResetPasswordData struct {
	Token       string
	NewPassword string
}

// TenantPasswordReset represents a password reset request for a tenant
type TenantPasswordReset struct {
	TenantID  int
	Token     string
	ExpiresAt time.Time
	Used      bool
}

// RoomAssignment represents a tenant's current room assignment
type RoomAssignment struct {
	AssignmentID   int            `db:"assignment_id" json:"assignment_id"`
	RoomID         int            `db:"room_id" json:"room_id"`
	BookingID      int            `db:"booking_id" json:"booking_id"`
	RoomName       string         `db:"room_name" json:"room_name"`
	Classification string         `db:"classification" json:"classification"`
	RentalType     string         `db:"rental_type" json:"rental_type"`
	CheckInDate    time.Time      `db:"check_in_date" json:"check_in_date"`
	CheckOutDate   time.Time      `db:"check_out_date" json:"check_out_date"`
	Status         string         `db:"status" json:"status"` // "active", "check_in_pending", "check_out_pending"
	MonthlyRate    float64        `db:"monthly_rate" json:"monthly_rate"`
	Amenities      []*RoomAmenity `json:"amenities,omitempty"`
}

// ToProto converts a RoomAssignment entity to a RoomAssignment proto message
func (ra *RoomAssignment) ToProto() *base.RoomAssignment {
	if ra == nil {
		return nil
	}
	protoAmenities := make([]*base.RoomAmenity, 0, len(ra.Amenities))
	for _, amenity := range ra.Amenities {
		if amenity != nil {
			protoAmenities = append(protoAmenities, amenity.ToProto())
		}
	}

	return &base.RoomAssignment{
		AssignmentId: int32(ra.AssignmentID),
		RoomId:       int32(ra.RoomID),
		BookingId:    int32(ra.BookingID),
		RoomName:     ra.RoomName,
		Classification: &base.RoomClassification{
			Name: ra.Classification,
		},
		RentalType: &base.RentalType{
			Name: ra.RentalType,
		},
		CheckInDate:  timestamppb.New(ra.CheckInDate),
		CheckOutDate: timestamppb.New(ra.CheckOutDate),
		Status:       ra.Status,
		MonthlyRate:  ra.MonthlyRate,
		Amenities:    protoAmenities,
	}
}

// convertDocumentsToProto converts document entities to proto summaries
func (t *Tenant) convertDocumentsToProto(documents []*Document) []*base.TenantDocumentSummary {
	if documents == nil {
		return []*base.TenantDocumentSummary{}
	}

	summaries := make([]*base.TenantDocumentSummary, 0, len(documents))
	for _, doc := range documents {
		if doc == nil {
			continue
		}

		summary := &base.TenantDocumentSummary{
			DocId:            int32(doc.DocID),
			DocTypeId:        int32(doc.DocTypeID),
			DocumentTypeName: "",
			Status:           string(doc.Status),
			UploadedAt:       timestamppb.New(doc.UploadedAt),
			IsRequired:       true, // You might need to determine this from business logic
			Notes:            "",
		}

		// Set document type name if available
		if doc.DocType != nil {
			summary.DocumentTypeName = doc.DocType.Name
		}

		// Set approved at if available
		if doc.ApprovedAt.Valid {
			summary.ApprovedAt = timestamppb.New(doc.ApprovedAt.Time)
		}

		// Set approver name if available
		if doc.Approver != nil {
			summary.ApproverName = doc.Approver.Name
		}

		// Set notes if available
		if doc.Notes.Valid {
			summary.Notes = doc.Notes.String
		}

		summaries = append(summaries, summary)
	}

	return summaries
}

// convertBookingsToProto converts booking entities to proto summaries
func (t *Tenant) convertBookingsToProto(bookings []*Booking) []*base.TenantBookingSummary {
	if bookings == nil {
		return []*base.TenantBookingSummary{}
	}

	summaries := make([]*base.TenantBookingSummary, 0, len(bookings))
	for _, booking := range bookings {
		if booking == nil {
			continue
		}

		summary := &base.TenantBookingSummary{
			BookingId:        int32(booking.BookingID),
			RoomId:           int32(booking.RoomID),
			RoomName:         "", // You might need to fetch this from room data
			CheckInDate:      timestamppb.New(booking.CheckIn),
			CheckOutDate:     timestamppb.New(booking.CheckOut),
			TotalAmount:      booking.TotalAmount,
			BookingStatus:    string(booking.Status),
			PaymentStatus:    "", // You might need to determine this from payment data
			CreatedAt:        timestamppb.New(booking.CreatedAt),
			HasActiveInvoice: false, // You might need to determine this from invoice data
			ApprovalStatus:   "",    // You might need to determine this from business logic
		}

		summaries = append(summaries, summary)
	}

	return summaries
}

// convertPaymentsToProto converts payment entities to proto summaries
func (t *Tenant) convertPaymentsToProto(payments []Payment) []*base.TenantPaymentSummary {
	if payments == nil {
		return []*base.TenantPaymentSummary{}
	}

	summaries := make([]*base.TenantPaymentSummary, 0, len(payments))
	for _, payment := range payments {
		summary := &base.TenantPaymentSummary{
			PaymentId:     int32(payment.ID),
			InvoiceId:     int32(payment.InvoiceID),
			BookingId:     int32(payment.BookingID),
			Amount:        payment.Amount,
			PaymentMethod: string(payment.PaymentMethod),
			PaymentStatus: string(payment.Status),
			CreatedAt:     timestamppb.New(payment.CreatedAt),
			TransactionId: payment.TransactionID,
			HasProof:      false, // You might need to determine this based on payment proof existence
		}

		if payment.PaymentDate != nil {
			summary.PaymentDate = timestamppb.New(*payment.PaymentDate)
		}

		summaries = append(summaries, summary)
	}

	return summaries
}

// convertInvoicesToProto converts invoice entities to proto summaries
func (t *Tenant) convertInvoicesToProto(invoices []Invoice) []*base.TenantInvoiceSummary {
	if invoices == nil {
		return []*base.TenantInvoiceSummary{}
	}

	summaries := make([]*base.TenantInvoiceSummary, 0, len(invoices))
	for _, invoice := range invoices {
		summary := &base.TenantInvoiceSummary{
			InvoiceId:         int32(invoice.ID),
			BookingId:         int32(invoice.BookingID),
			InvoiceNumber:     invoice.InvoiceNumber,
			TotalAmount:       invoice.TotalAmount,
			PaidAmount:        0,                   // You might need to calculate this from payments
			OutstandingAmount: invoice.TotalAmount, // This should be calculated as TotalAmount - PaidAmount
			Status:            string(invoice.Status),
			IssueDate:         timestamppb.New(invoice.IssueDate),
			DueDate:           timestamppb.New(invoice.DueDate),
			IsOverdue:         invoice.DueDate.Before(time.Now()) && string(invoice.Status) != "paid",
			DaysOverdue:       0, // Calculate this based on due date
		}

		if invoice.PaidDate != nil {
			summary.PaidDate = timestamppb.New(*invoice.PaidDate)
		}

		// Calculate days overdue
		if summary.IsOverdue {
			summary.DaysOverdue = int32(time.Since(invoice.DueDate).Hours() / 24)
		}

		summaries = append(summaries, summary)
	}

	return summaries
}

// calculateStatistics computes tenant statistics from related data
func (t *Tenant) calculateStatistics(relatedData *TenantRelatedData) *base.TenantStatistics {
	stats := &base.TenantStatistics{
		RegistrationDate: timestamppb.New(t.CreatedAt),
		DaysAsTenant:     int32(time.Since(t.CreatedAt).Hours() / 24),
	}

	// Calculate booking statistics
	if relatedData.Bookings != nil {
		stats.TotalBookings = int32(len(relatedData.Bookings))
		for _, booking := range relatedData.Bookings {
			if booking == nil {
				continue
			}
			switch booking.Status {
			case BookingStatusApproved:
				stats.ActiveBookings++
			case BookingStatusCompleted:
				stats.CompletedBookings++
			}
		}
	}

	// Calculate payment statistics
	var totalPaid float64
	var paymentCount int
	if relatedData.Payments != nil {
		for _, payment := range relatedData.Payments {
			// Check for verified status using string comparison since we don't have constants imported
			if string(payment.Status) == "verified" || string(payment.Status) == "success" {
				totalPaid += payment.Amount
				paymentCount++
			}
		}
		stats.TotalAmountPaid = totalPaid
		if paymentCount > 0 {
			stats.AverageMonthlyPayment = totalPaid / float64(paymentCount)
		}
	}

	// Calculate outstanding amount from invoices
	var outstanding float64
	var hasOverdue bool
	if relatedData.Invoices != nil {
		for _, invoice := range relatedData.Invoices {
			// Check if invoice is not paid using string comparison
			if string(invoice.Status) != "paid" {
				outstanding += invoice.TotalAmount
				if invoice.DueDate.Before(time.Now()) {
					hasOverdue = true
				}
			}
		}
	}
	stats.OutstandingAmount = outstanding
	stats.HasOverduePayments = hasOverdue

	// Calculate document statistics
	if relatedData.Documents != nil {
		for _, doc := range relatedData.Documents {
			if doc == nil {
				continue
			}
			switch doc.Status {
			case DocumentStatusApproved:
				stats.ApprovedDocuments++
			case DocumentStatusPending:
				stats.PendingDocuments++
			case DocumentStatusRejected:
				stats.RejectedDocuments++
			}
		}
	}

	return stats
}
