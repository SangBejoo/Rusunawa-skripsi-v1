package issue

import (
	"context"
	"testing"

	proto "github.com/SangBejoo/Rusunawa/gen/proto"
)

// ReportIssue validates before touching the usecase, so validation paths are
// hermetic with a nil usecase: a nil-usecase handler must reject the request
// rather than panic. A passing call here proves validation ordering.
func TestReportIssueValidation(t *testing.T) {
	h := &IssueHandler{}

	// Missing reporter ID (checked before description).
	resp, err := h.ReportIssue(context.Background(), &proto.ReportIssueRequest{
		Description: "Leaky pipe",
	})
	if err != nil {
		t.Fatalf("missing reportedBy: unexpected error: %v", err)
	}
	if resp.GetStatus().GetStatus() != "error" || resp.GetStatus().GetMessage() != "Reporter user ID is required" {
		t.Fatalf("missing reportedBy: got %+v", resp.GetStatus())
	}

	// Missing description.
	resp, err = h.ReportIssue(context.Background(), &proto.ReportIssueRequest{
		ReportedByUserId: 42,
	})
	if err != nil {
		t.Fatalf("missing description: unexpected error: %v", err)
	}
	if resp.GetStatus().GetStatus() != "error" || resp.GetStatus().GetMessage() != "Description is required" {
		t.Fatalf("missing description: got %+v", resp.GetStatus())
	}
}
