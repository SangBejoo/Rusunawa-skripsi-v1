package issue

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReportIssue handles the creation of a new issue
func (h *IssueHandler) ReportIssue(ctx context.Context, req *base.ReportIssueRequest) (*base.ReportIssueResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ReportIssue", "handler")
	defer span.End()

	// Validate request
	if req.BookingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "booking ID is required")
	}
	if req.ReportedBy == "" {
		return nil, status.Error(codes.InvalidArgument, "reporter ID is required")
	}
	if req.Description == "" {
		return nil, status.Error(codes.InvalidArgument, "description is required")
	}

	// Create the issue
	issue, err := h.issueUsecase.ReportIssue(
		ctx,
		int(req.BookingId),
		req.ReportedBy,
		req.Description,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to report issue: %v", err)
	}

	return &base.ReportIssueResponse{
		Issue: issue.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Issue reported successfully",
		},
	}, nil
}

// GetIssue retrieves an issue by ID
func (h *IssueHandler) GetIssue(ctx context.Context, req *base.GetIssueRequest) (*base.GetIssueResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetIssue", "handler")
	defer span.End()

	// Validate request
	if req.IssueId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "issue ID is required")
	}

	// Get the issue
	issue, err := h.issueUsecase.GetIssue(ctx, int(req.IssueId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get issue: %v", err)
	}

	return &base.GetIssueResponse{
		Issue: issue.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Issue retrieved successfully",
		},
	}, nil
}

// GetIssues retrieves issues with pagination and filters
func (h *IssueHandler) GetIssues(ctx context.Context, req *base.GetIssuesRequest) (*base.GetIssuesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetIssues", "handler")
	defer span.End()

	// Get issues
	issues, total, err := h.issueUsecase.GetIssues(
		ctx,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get issues: %v", err)
	}

	// Convert to proto
	issueList := make([]*base.Issue, len(issues))
	for i, issue := range issues {
		issueList[i] = issue.ToProto()
	}

	return &base.GetIssuesResponse{
		Issues:     issueList,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Issues retrieved successfully",
		},
	}, nil
}

// UpdateIssueStatus updates the status of an issue
func (h *IssueHandler) UpdateIssueStatus(ctx context.Context, req *base.UpdateIssueStatusRequest) (*base.UpdateIssueStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateIssueStatus", "handler")
	defer span.End()

	// Validate request
	if req.IssueId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "issue ID is required")
	}
	if req.Status == "" {
		return nil, status.Error(codes.InvalidArgument, "status is required")
	}

	// Parse resolved_at if provided
	var resolvedAt *time.Time
	if req.ResolvedAt != nil {
		t := req.ResolvedAt.AsTime()
		resolvedAt = &t
	}

	// Update the issue status
	issue, err := h.issueUsecase.UpdateIssueStatus(
		ctx,
		int(req.IssueId),
		req.Status,
		resolvedAt,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to update issue status: %v", err)
	}

	return &base.UpdateIssueStatusResponse{
		Issue: issue.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Issue status updated successfully",
		},
	}, nil
}
