package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// IssueStatus represents the status of an issue
type IssueStatus string

// Define issue statuses
const (
	IssueStatusOpen       IssueStatus = "open"
	IssueStatusInProgress IssueStatus = "in_progress"
	IssueStatusResolved   IssueStatus = "resolved"
	IssueStatusClosed     IssueStatus = "closed"
)

// Issue represents a support issue or problem report
// All image content is now stored directly in the database (ImageContent)
type Issue struct {
	IssueID     int        `db:"issue_id" json:"issue_id"`
	BookingID   *int       `db:"booking_id" json:"booking_id"` // Allow NULL for general issues
	TenantID    *int       `db:"tenant_id" json:"tenant_id"`   // Allow NULL for admin-reported issues
	ReportedBy  int        `db:"reported_by" json:"reported_by"`
	Description string     `db:"description" json:"description"`
	Status      string     `db:"status" json:"status"`
	ReportedAt  time.Time  `db:"reported_at" json:"reported_at"`
	ResolvedAt  *time.Time `db:"resolved_at" json:"resolved_at"`
	// Deprecated: ImageFileURL and ImageThumbnailURL are unused, always empty for issues
	ImageFileURL       string `db:"image_file_url" json:"image_file_url"` // Deprecated: unused, always empty
	ImageFileType      string `db:"image_file_type" json:"image_file_type"`
	ImageThumbnailURL  string `db:"image_thumbnail_url" json:"image_thumbnail_url"` // Deprecated: unused, always empty
	HasImageAttachment bool   `db:"has_image_attachment" json:"has_image_attachment"`

	// Image content for API responses (not stored in main issues table)
	ImageContent []byte `db:"-" json:"-"`
	// Relations
	Reporter *User    `db:"-" json:"reporter,omitempty"`
	Booking  *Booking `db:"-" json:"booking,omitempty"`
	Tenant   *Tenant  `db:"-" json:"tenant,omitempty"`

	// --- Added for handler compatibility ---
	Priority                 string     `db:"priority" json:"priority"`
	Category                 string     `db:"category" json:"category"`
	EstimatedResolutionHours int        `db:"estimated_resolution_hours" json:"estimated_resolution_hours"`
	UpdatedAt                *time.Time `db:"updated_at" json:"updated_at"`

	// --- Assignment fields ---
	AssignedTo *int       `db:"assigned_to" json:"assigned_to"`
	AssignedAt *time.Time `db:"assigned_at" json:"assigned_at"`

	// --- Quality control fields ---
	LastUpdatedBy            *int       `db:"last_updated_by" json:"last_updated_by"`
	LastUpdateNotes          string     `db:"last_update_notes" json:"last_update_notes"`
	CompletionVerifiedBy     *int       `db:"completion_verified_by" json:"completion_verified_by"`
	CompletionVerifiedAt     *time.Time `db:"completion_verified_at" json:"completion_verified_at"`
	TenantSatisfactionRating *int       `db:"tenant_satisfaction_rating" json:"tenant_satisfaction_rating"`
	TenantFeedback           string     `db:"tenant_feedback" json:"tenant_feedback"`
	ActualResolutionHours    *int       `db:"actual_resolution_hours" json:"actual_resolution_hours"`

	// Relations for assignment
	AssignedUser *User `db:"-" json:"assigned_user,omitempty"`
	Verifier     *User `db:"-" json:"verifier,omitempty"`
}

// ToProto converts an Issue entity to an Issue proto message
func (i *Issue) ToProto() *base.Issue {
	if i == nil {
		return nil
	}
	issue := &base.Issue{
		IssueId:     int32(i.IssueID),
		TenantId:    0, // Will be set below if not nil
		ReportedBy:  int32(i.ReportedBy),
		Description: i.Description,
		Status:      i.Status,
		ReportedAt:  timestamppb.New(i.ReportedAt),
		// Deprecated fields always empty
		ImageFileUrl:       "",
		ImageFileType:      i.ImageFileType,
		ImageThumbnailUrl:  "",
		HasImageAttachment: i.HasImageAttachment,
	}

	// Set TenantId only if not nil
	if i.TenantID != nil {
		issue.TenantId = int32(*i.TenantID)
	}

	if i.ResolvedAt != nil {
		issue.ResolvedAt = timestamppb.New(*i.ResolvedAt)
	}

	if i.Reporter != nil {
		issue.Reporter = i.Reporter.ToProto()
	}

	return issue
}

// FromProto populates an Issue entity from an Issue proto message
func (i *Issue) FromProto(proto *base.Issue) {
	if proto == nil {
		return
	}
	i.IssueID = int(proto.IssueId)

	// Set TenantID only if non-zero
	if proto.TenantId != 0 {
		tenantID := int(proto.TenantId)
		i.TenantID = &tenantID
	}

	i.ReportedBy = int(proto.ReportedBy)
	i.Description = proto.Description
	i.Status = proto.Status

	if proto.ReportedAt != nil {
		i.ReportedAt = proto.ReportedAt.AsTime()
	}

	if proto.ResolvedAt != nil {
		resolvedAt := proto.ResolvedAt.AsTime()
		i.ResolvedAt = &resolvedAt
	}

	// Map image fields
	i.ImageFileURL = proto.ImageFileUrl
	i.ImageFileType = proto.ImageFileType
	i.ImageThumbnailURL = proto.ImageThumbnailUrl
	i.HasImageAttachment = proto.HasImageAttachment

	// Nested objects are typically loaded from database
}
