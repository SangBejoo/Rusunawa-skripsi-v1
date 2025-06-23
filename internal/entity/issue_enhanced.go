package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Enhanced entities for multi-image flow issue management

// IssueAttachment represents file attachments for issues
type IssueAttachment struct {
	AttachmentID   int        `db:"attachment_id"`
	IssueID        int        `db:"issue_id"`
	Filename       string     `db:"filename"`
	FileType       string     `db:"file_type"`
	MimeType       string     `db:"mime_type"`
	FileSize       int64      `db:"file_size"`
	AttachmentType string     `db:"attachment_type"` // report, progress, completion, feedback
	Description    string     `db:"description"`
	UploadedBy     int        `db:"uploaded_by"`
	UploadedAt     time.Time  `db:"uploaded_at"`
	StoragePath    string     `db:"storage_path"`
	ThumbnailPath  string     `db:"thumbnail_path"`
	IsPrimary      bool       `db:"is_primary"` // Only one primary attachment per (issue_id, attachment_type)
	IsDeleted      bool       `db:"is_deleted"`
	DeletedAt      *time.Time `db:"deleted_at"`
	Metadata       string     `db:"metadata"` // JSON metadata for additional info

	// Content for API responses (not stored in main table)
	Content   []byte `db:"-"`
	Thumbnail []byte `db:"-"`

	// Relations
	Issue    *Issue `db:"-"`
	Uploader *User  `db:"-"`
}

// IssueStatusHistory tracks status changes
type IssueStatusHistory struct {
	HistoryID int       `db:"history_id"`
	IssueID   int       `db:"issue_id"`
	OldStatus string    `db:"old_status"`
	NewStatus string    `db:"new_status"`
	ChangedBy int       `db:"changed_by"`
	ChangedAt time.Time `db:"changed_at"`
	Reason    string    `db:"change_reason"`
	Notes     string    `db:"notes"`

	// Relations
	Issue         *Issue `db:"-"`
	ChangedByUser *User  `db:"-"`
}

// IssueComment represents comments on issues
type IssueComment struct {
	CommentID  int        `db:"comment_id"`
	IssueID    int        `db:"issue_id"`
	UserID     int        `db:"user_id"`
	Comment    string     `db:"comment"`
	IsInternal bool       `db:"is_internal"` // Internal comments not visible to tenants
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at"`
	IsDeleted  bool       `db:"is_deleted"`
	DeletedAt  *time.Time `db:"deleted_at"`

	// Relations
	Issue *Issue `db:"-"`
	User  *User  `db:"-"`
}

// IssueAnalytics represents issue analytics data
type IssueAnalytics struct {
	TotalIssues       int            `json:"total_issues"`
	OpenIssues        int            `json:"open_issues"`
	InProgressIssues  int            `json:"in_progress_issues"`
	ResolvedIssues    int            `json:"resolved_issues"`
	ClosedIssues      int            `json:"closed_issues"`
	AvgResolutionTime float64        `json:"avg_resolution_time_hours"`
	ByCategory        map[string]int `json:"by_category"`
	ByPriority        map[string]int `json:"by_priority"`
	RecentTrends      []IssueTrend   `json:"recent_trends"`
}

// IssueTrend represents issue trend data
type IssueTrend struct {
	Date   string `json:"date"`
	Count  int    `json:"count"`
	Status string `json:"status"`
}

// ToProto conversion methods

func (a *IssueAttachment) ToProto() *base.IssueAttachment {
	if a == nil {
		return nil
	}
	attachment := &base.IssueAttachment{
		AttachmentId:       int32(a.AttachmentID),
		IssueId:            int32(a.IssueID),
		FileName:           a.Filename,
		FileType:           a.FileType,
		MimeType:           a.MimeType,
		FileSizeBytes:      int32(a.FileSize),
		AttachmentType:     a.AttachmentType,
		ContextDescription: a.Description,
		UploadedBy:         int32(a.UploadedBy),
		UploadedAt:         timestamppb.New(a.UploadedAt),
		FilePath:           a.StoragePath,
		ThumbnailPath:      a.ThumbnailPath,
	}

	if a.Uploader != nil {
		attachment.Uploader = a.Uploader.ToProto()
	}

	return attachment
}

func (h *IssueStatusHistory) ToProto() *base.IssueStatusHistory {
	if h == nil {
		return nil
	}

	history := &base.IssueStatusHistory{
		HistoryId:    int32(h.HistoryID),
		IssueId:      int32(h.IssueID),
		OldStatus:    h.OldStatus,
		NewStatus:    h.NewStatus,
		ChangedBy:    int32(h.ChangedBy),
		ChangedAt:    timestamppb.New(h.ChangedAt),
		ChangeReason: h.Reason,
		ChangeNotes:  h.Notes,
	}

	if h.ChangedByUser != nil {
		history.ChangedByUser = h.ChangedByUser.ToProto()
	}

	return history
}

func (c *IssueComment) ToProto() *base.IssueComment {
	if c == nil {
		return nil
	}

	comment := &base.IssueComment{
		CommentId: int32(c.CommentID),
		IssueId:   int32(c.IssueID),
		AuthorId:  int32(c.UserID),
		Content:   c.Comment,
		IsPublic:  !c.IsInternal, // Invert logic - IsInternal becomes !IsPublic
		CreatedAt: timestamppb.New(c.CreatedAt),
	}

	if c.UpdatedAt != nil {
		comment.UpdatedAt = timestamppb.New(*c.UpdatedAt)
	}

	if c.User != nil {
		comment.Author = c.User.ToProto()
	}

	return comment
}

// FromProto conversion methods

func (a *IssueAttachment) FromProto(proto *base.IssueAttachment) {
	if proto == nil {
		return
	}
	a.AttachmentID = int(proto.AttachmentId)
	a.IssueID = int(proto.IssueId)
	a.Filename = proto.FileName
	a.FileType = proto.FileType
	a.MimeType = proto.MimeType
	a.FileSize = int64(proto.FileSizeBytes)
	a.AttachmentType = proto.AttachmentType
	a.Description = proto.ContextDescription
	a.UploadedBy = int(proto.UploadedBy)
	a.StoragePath = proto.FilePath
	a.ThumbnailPath = proto.ThumbnailPath

	if proto.UploadedAt != nil {
		a.UploadedAt = proto.UploadedAt.AsTime()
	}
}

func (h *IssueStatusHistory) FromProto(proto *base.IssueStatusHistory) {
	if proto == nil {
		return
	}

	h.HistoryID = int(proto.HistoryId)
	h.IssueID = int(proto.IssueId)
	h.OldStatus = proto.OldStatus
	h.NewStatus = proto.NewStatus
	h.ChangedBy = int(proto.ChangedBy)
	h.Reason = proto.ChangeReason
	h.Notes = proto.ChangeNotes

	if proto.ChangedAt != nil {
		h.ChangedAt = proto.ChangedAt.AsTime()
	}
}

func (c *IssueComment) FromProto(proto *base.IssueComment) {
	if proto == nil {
		return
	}

	c.CommentID = int(proto.CommentId)
	c.IssueID = int(proto.IssueId)
	c.UserID = int(proto.AuthorId)
	c.Comment = proto.Content
	c.IsInternal = !proto.IsPublic // Invert logic

	if proto.CreatedAt != nil {
		c.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		updatedAt := proto.UpdatedAt.AsTime()
		c.UpdatedAt = &updatedAt
	}
}

// AttachmentType constants for better type safety
const (
	AttachmentTypeReport     = "report"     // Initial damage photos
	AttachmentTypeProgress   = "progress"   // Work-in-progress documentation
	AttachmentTypeCompletion = "completion" // After repair photos
	AttachmentTypeFeedback   = "feedback"   // Tenant feedback images
)

// Priority constants
const (
	PriorityLow      = "low"
	PriorityMedium   = "medium"
	PriorityHigh     = "high"
	PriorityCritical = "critical"
)

// Category constants
const (
	CategoryMaintenance = "maintenance"
	CategoryElectrical  = "electrical"
	CategoryPlumbing    = "plumbing"
	CategoryCleaning    = "cleaning"
	CategorySafety      = "safety"
	CategoryOther       = "other"
)
