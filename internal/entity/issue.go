package entity

import (
	"strconv"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	IssueStatusOpen       = "open"
	IssueStatusInProgress = "in_progress"
	IssueStatusResolved   = "resolved"
	IssueStatusClosed     = "closed"
)

// Issue represents a reported issue or complaint
type Issue struct {
	ID          int       `db:"issue_id"`
	BookingID   int       `db:"booking_id"`
	TenantID    string    `db:"tenant_id"`
	ReportedBy  string    `db:"reported_by"` // User ID of reporter
	Description string    `db:"description"`
	Status      string    `db:"status"`
	ReportedAt  time.Time `db:"reported_at"`
	ResolvedAt  time.Time `db:"resolved_at"`
	Reporter    *User     // Populated from joins
	Tenant      *Tenant   // Populated from joins
	Booking     *Booking  // Populated from joins
}

// ToProto converts an Issue entity to an Issue proto message
func (i *Issue) ToProto() *base.Issue {
	if i == nil {
		return nil
	}

	// Convert ReportedBy from string to int32
	var reportedBy int32
	if id, err := strconv.ParseInt(i.ReportedBy, 10, 32); err == nil {
		reportedBy = int32(id)
	}

	issue := &base.Issue{
		IssueId:     int32(i.ID),
		BookingId:   int32(i.BookingID),
		ReportedBy:  reportedBy, // Now using the converted int32 value
		Description: i.Description,
		Status:      i.Status,
		ReportedAt:  timestamppb.New(i.ReportedAt),
	}

	if !i.ResolvedAt.IsZero() {
		issue.ResolvedAt = timestamppb.New(i.ResolvedAt)
	}

	if i.Reporter != nil {
		issue.Reporter = i.Reporter.ToProto()
	}

	return issue
}

// IssueList represents a list of issues
type IssueList []*Issue

// ToProto converts an IssueList to a slice of proto Issue messages
func (il IssueList) ToProto() []*base.Issue {
	if il == nil {
		return nil
	}

	issues := make([]*base.Issue, len(il))
	for i, issue := range il {
		issues[i] = issue.ToProto()
	}

	return issues
}
