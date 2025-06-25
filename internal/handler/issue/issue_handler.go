package issue

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"time"

	proto "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	issueUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/issue"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BytesFileHeader implements FileHeaderInterface for byte arrays
type BytesFileHeader struct {
	filename    string
	contentType string
	content     []byte
}

func (b *BytesFileHeader) Open() (multipart.File, error) {
	return &bytesFile{content: b.content}, nil
}

func (b *BytesFileHeader) Filename() string {
	return b.filename
}

func (b *BytesFileHeader) Size() int64 {
	return int64(len(b.content))
}

func (b *BytesFileHeader) ContentType() string {
	return b.contentType
}

// bytesFile implements multipart.File interface
type bytesFile struct {
	content []byte
	pos     int64
}

func (f *bytesFile) Read(p []byte) (n int, err error) {
	if f.pos >= int64(len(f.content)) {
		return 0, io.EOF
	}
	n = copy(p, f.content[f.pos:])
	f.pos += int64(n)
	return n, nil
}

func (f *bytesFile) ReadAt(p []byte, off int64) (n int, err error) {
	if off >= int64(len(f.content)) {
		return 0, io.EOF
	}
	n = copy(p, f.content[off:])
	if n < len(p) {
		err = io.EOF
	}
	return n, err
}

func (f *bytesFile) Seek(offset int64, whence int) (int64, error) {
	var newPos int64
	switch whence {
	case 0:
		newPos = offset
	case 1:
		newPos = f.pos + offset
	case 2:
		newPos = int64(len(f.content)) + offset
	}
	if newPos < 0 {
		newPos = 0
	}
	if newPos > int64(len(f.content)) {
		newPos = int64(len(f.content))
	}
	f.pos = newPos
	return f.pos, nil
}

func (f *bytesFile) Close() error {
	return nil
}

// IssueHandler handles issue-related gRPC requests
type IssueHandler struct {
	proto.UnimplementedIssueServiceServer
	issueUsecase *issueUsecase.IssueUsecase
}

// NewIssueHandler creates a new issue handler
func NewIssueHandler(issueUsecase *issueUsecase.IssueUsecase) *IssueHandler {
	return &IssueHandler{
		issueUsecase: issueUsecase,
	}
}

// ReportIssue handles issue reporting with optional initial attachments
func (h *IssueHandler) ReportIssue(ctx context.Context, req *proto.ReportIssueRequest) (*proto.ReportIssueResponse, error) { // Validate required fields
	if req.ReportedByUserId <= 0 {
		return &proto.ReportIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Reporter user ID is required",
			},
		}, nil
	}

	if req.Description == "" {
		return &proto.ReportIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Description is required",
			},
		}, nil
	}
	// Create the issue first
	var issue *entity.Issue
	var err error

	// Extract priority, category, and estimated hours from request
	priority := "medium" // default
	if req.Priority != "" {
		priority = req.Priority
	}

	category := ""
	if req.Category != "" {
		category = req.Category
	}

	estimatedHours := 0
	if req.EstimatedResolutionHours > 0 {
		estimatedHours = int(req.EstimatedResolutionHours)
	} // Extract booking ID if provided
	var bookingID *int
	if req.BookingId > 0 {
		bookingIDVal := int(req.BookingId)
		bookingID = &bookingIDVal
	}

	// Check if we have initial attachments
	if len(req.InitialAttachments) > 0 {
		// Create issue with first attachment and all details
		firstAttachment := req.InitialAttachments[0]
		issue, err = h.issueUsecase.ReportIssueWithImageContent(
			ctx,
			int(req.TenantId),
			int(req.ReportedByUserId),
			req.Description,
			firstAttachment.Content,
			firstAttachment.FileName,
			firstAttachment.FileType,
			priority,
			category,
			estimatedHours,
			bookingID, // Pass booking ID
		)
	} else {
		// Create issue without attachment
		issue, err = h.issueUsecase.ReportIssue(
			ctx,
			int(req.TenantId),
			int(req.ReportedByUserId),
			req.Description,
			priority,
			category,
			estimatedHours,
			bookingID, // Pass booking ID
		)
	}

	if err != nil {
		return &proto.ReportIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to create issue: %v", err),
			},
		}, nil
	}

	// Upload additional attachments if any
	if len(req.InitialAttachments) > 1 {
		for i := 1; i < len(req.InitialAttachments); i++ {
			attachment := req.InitialAttachments[i]
			_, err := h.issueUsecase.UploadIssueAttachment(
				ctx,
				issue.IssueID,
				&BytesFileHeader{
					filename:    attachment.FileName,
					contentType: attachment.FileType,
					content:     attachment.Content,
				},
				attachment.AttachmentType,
				int(req.ReportedByUserId),
			)
			if err != nil {
				// Log error but don't fail the whole operation
				// TODO: Add proper logging
			}
		}
	}

	// Convert to proto response
	enhancedIssue := h.convertToEnhancedIssue(issue)

	return &proto.ReportIssueResponse{
		Issue: enhancedIssue,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue reported successfully",
		},
	}, nil
}

// GetIssue retrieves a single issue with optional related data
func (h *IssueHandler) GetIssue(ctx context.Context, req *proto.GetIssueRequest) (*proto.GetIssueResponse, error) {
	if req.IssueId <= 0 {
		return &proto.GetIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	// Get the issue
	issue, err := h.issueUsecase.GetIssue(ctx, int(req.IssueId))
	if err != nil {
		return &proto.GetIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get issue: %v", err),
			},
		}, nil
	}
	response := &proto.GetIssueResponse{
		Issue: h.convertToEnhancedIssue(issue),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue retrieved successfully",
		},
	}

	// Always get attachments (they're essential for the workflow)
	attachments, err := h.issueUsecase.GetIssueAttachments(ctx, int(req.IssueId), "")
	if err == nil {
		for _, attachment := range attachments {
			response.Attachments = append(response.Attachments, h.convertToProtoAttachment(attachment))
		}
	}

	// Get attachments if specifically requested (for backward compatibility)
	if req.IncludeAttachments && len(response.Attachments) == 0 {
		attachments, err := h.issueUsecase.GetIssueAttachments(ctx, int(req.IssueId), "")
		if err == nil {
			for _, attachment := range attachments {
				response.Attachments = append(response.Attachments, h.convertToProtoAttachment(attachment))
			}
		}
	} // Always get comments for enhanced UX - they're essential for issue tracking
	comments, err := h.issueUsecase.GetIssueComments(ctx, int(req.IssueId), "")
	if err == nil {
		for _, comment := range comments {
			response.Comments = append(response.Comments, h.convertToProtoComment(comment))
		}
	}

	// Always get status history for enhanced UX - essential for audit trail
	history, err := h.issueUsecase.GetIssueStatusHistory(ctx, int(req.IssueId))
	if err == nil {
		for _, historyItem := range history {
			response.History = append(response.History, h.convertToProtoStatusHistory(historyItem))
		}
	}

	return response, nil
}

// GetIssues retrieves a list of issues with filtering
func (h *IssueHandler) GetIssues(ctx context.Context, req *proto.GetIssuesRequest) (*proto.GetIssuesResponse, error) {
	// Set default pagination
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	// Get issues with basic filtering
	issues, totalCount, err := h.issueUsecase.GetIssues(ctx, req.Status, page, limit)
	if err != nil {
		return &proto.GetIssuesResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get issues: %v", err),
			},
		}, nil
	}
	// Convert to proto and include attachments
	var protoIssues []*proto.EnhancedIssue
	for _, issue := range issues {
		enhancedIssue := h.convertToEnhancedIssue(issue)

		// Add attachment count for quick preview
		attachments, err := h.issueUsecase.GetIssueAttachments(ctx, issue.IssueID, "")
		if err == nil && len(attachments) > 0 {
			enhancedIssue.HasImageAttachment = true
			// Set the first attachment as the preview image URL
			if len(attachments) > 0 {
				enhancedIssue.ImageFileUrl = attachments[0].StoragePath
				enhancedIssue.ImageFileType = attachments[0].FileType
			}
		}

		protoIssues = append(protoIssues, enhancedIssue)
	}

	return &proto.GetIssuesResponse{
		Issues:     protoIssues,
		TotalCount: int32(totalCount),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issues retrieved successfully",
		},
	}, nil
}

// GetIssuesByTenantId retrieves issues for a specific tenant with filtering and summary statistics
func (h *IssueHandler) GetIssuesByTenantId(ctx context.Context, req *proto.GetIssuesByTenantIdRequest) (*proto.GetIssuesByTenantIdResponse, error) {
	// Validate required fields
	if req.TenantId <= 0 {
		return &proto.GetIssuesByTenantIdResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Tenant ID is required",
			},
		}, nil
	}

	// Set default pagination
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	// Get issues with filtering and summary
	issues, totalCount, statusSummary, err := h.issueUsecase.GetIssuesByTenantID(
		ctx,
		int(req.TenantId),
		req.Status, req.Category,
		"", // assignedTo not available in request
		page,
		limit,
	)
	if err != nil {
		return &proto.GetIssuesByTenantIdResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get issues for tenant: %v", err),
			},
		}, nil
	}

	// Convert issues to proto
	var protoIssues []*proto.EnhancedIssue
	for _, issue := range issues {
		protoIssues = append(protoIssues, h.convertToEnhancedIssue(issue))
	}
	// Create summary statistics
	summary := &proto.TenantIssuesSummary{
		TotalIssues:    int32(totalCount),
		CategoryCounts: make([]*proto.CategoryCount, 0),
	}

	// Convert status summary to proto
	for status, count := range statusSummary {
		summary.CategoryCounts = append(summary.CategoryCounts, &proto.CategoryCount{
			Category: status,
			Count:    int32(count),
		})
	}

	return &proto.GetIssuesByTenantIdResponse{
		Issues:     protoIssues,
		TotalCount: int32(totalCount),
		Summary:    summary,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant issues retrieved successfully",
		},
	}, nil
}

// UpdateIssueStatus updates issue status with optional progress tracking
func (h *IssueHandler) UpdateIssueStatus(ctx context.Context, req *proto.UpdateIssueStatusRequest) (*proto.UpdateIssueStatusResponse, error) {
	if req.IssueId <= 0 {
		return &proto.UpdateIssueStatusResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	if req.Status == "" {
		return &proto.UpdateIssueStatusResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Status is required",
			},
		}, nil
	}

	if req.UpdatedBy <= 0 {
		return &proto.UpdateIssueStatusResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Updated by user ID is required",
			},
		}, nil
	}
	// Update issue status with tracking
	err := h.issueUsecase.UpdateIssueStatusWithTracking(
		ctx,
		int(req.IssueId),
		req.Status,
		int(req.UpdatedBy),
		req.Notes,
	)
	if err != nil {
		return &proto.UpdateIssueStatusResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to update issue status: %v", err),
			},
		}, nil
	}

	// Upload progress attachments if any based on status
	if len(req.ProgressAttachments) > 0 {
		for _, attachment := range req.ProgressAttachments {
			if len(attachment.Content) > 0 {
				// Create file header
				fileHeader := &BytesFileHeader{
					filename:    attachment.FileName,
					contentType: attachment.FileType,
					content:     attachment.Content,
				}

				// Determine attachment type based on status
				attachmentType := "progress"
				switch req.Status {
				case "in_progress":
					attachmentType = "progress" // Before repair photos, progress updates
				case "resolved":
					attachmentType = "completion" // After repair photos, quality checks
				case "closed":
					attachmentType = "feedback" // Final verification
				}

				// Upload attachment
				_, err = h.issueUsecase.UploadIssueAttachment(
					ctx,
					int(req.IssueId),
					fileHeader,
					attachmentType,
					int(req.UpdatedBy),
				)
				if err != nil {
					// Log error but continue with other attachments
					continue
				}
			}
		}
	}

	// Get updated issue
	issue, err := h.issueUsecase.GetIssue(ctx, int(req.IssueId))
	if err != nil {
		return &proto.UpdateIssueStatusResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get updated issue: %v", err),
			},
		}, nil
	}

	return &proto.UpdateIssueStatusResponse{
		Issue: h.convertToEnhancedIssue(issue),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue status updated successfully",
		},
	}, nil
}

// UploadIssueAttachment handles enhanced attachment uploads for any status
func (h *IssueHandler) UploadIssueAttachment(ctx context.Context, req *proto.UploadIssueAttachmentRequest) (*proto.UploadIssueAttachmentResponse, error) {
	if req.IssueId <= 0 {
		return &proto.UploadIssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	if req.UploadedBy <= 0 {
		return &proto.UploadIssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Uploaded by user ID is required",
			},
		}, nil
	}

	if req.FileName == "" {
		return &proto.UploadIssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "File name is required",
			},
		}, nil
	}

	if len(req.Content) == 0 {
		return &proto.UploadIssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "File content is required",
			},
		}, nil
	}

	// Create file header
	fileHeader := &BytesFileHeader{
		filename:    req.FileName,
		contentType: req.FileType,
		content:     req.Content,
	}

	// Upload attachment
	attachment, err := h.issueUsecase.UploadIssueAttachment(
		ctx,
		int(req.IssueId),
		fileHeader,
		req.AttachmentType,
		int(req.UploadedBy),
	)
	if err != nil {
		return &proto.UploadIssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to upload attachment: %v", err),
			},
		}, nil
	}

	return &proto.UploadIssueAttachmentResponse{
		Attachment: h.convertToProtoAttachment(attachment),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Attachment uploaded successfully",
		},
	}, nil
}

// GetIssueAttachments retrieves attachments for an issue, organized by type
func (h *IssueHandler) GetIssueAttachments(ctx context.Context, req *proto.GetIssueAttachmentsRequest) (*proto.GetIssueAttachmentsResponse, error) {
	if req.IssueId <= 0 {
		return &proto.GetIssueAttachmentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	attachments, err := h.issueUsecase.GetIssueAttachments(ctx, int(req.IssueId), req.AttachmentType)
	if err != nil {
		return &proto.GetIssueAttachmentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get attachments: %v", err),
			},
		}, nil
	}

	var protoAttachments []*proto.IssueAttachment
	for _, attachment := range attachments {
		protoAttachments = append(protoAttachments, h.convertToProtoAttachment(attachment))
	}

	return &proto.GetIssueAttachmentsResponse{
		Attachments: protoAttachments,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Attachments retrieved successfully",
		},
	}, nil
}

// GetIssueAttachment retrieves a specific attachment with optional content
func (h *IssueHandler) GetIssueAttachment(ctx context.Context, req *proto.GetIssueAttachmentRequest) (*proto.IssueAttachmentResponse, error) {
	if req.AttachmentId <= 0 {
		return &proto.IssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Attachment ID is required",
			},
		}, nil
	}

	// Get attachment with proper parameters
	content, _, mimeType, err := h.issueUsecase.GetIssueAttachment(
		ctx,
		int(req.AttachmentId),
		"",    // format
		"",    // encoding
		0,     // maxWidth
		0,     // maxHeight
		false, // thumbnail
		0,     // size
	)
	if err != nil {
		return &proto.IssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get attachment: %v", err),
			},
		}, nil
	}
	response := &proto.IssueAttachmentResponse{
		Content:         content,
		FileType:        mimeType,
		ContentEncoding: "binary",
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Attachment retrieved successfully",
		},
	}

	// Include content if requested
	if len(content) > 0 {
		response.Content = content
	}

	return response, nil
}

// DeleteIssueAttachment removes an attachment
func (h *IssueHandler) DeleteIssueAttachment(ctx context.Context, req *proto.DeleteIssueAttachmentRequest) (*proto.MessageStatusResponse, error) {
	if req.AttachmentId <= 0 {
		return &proto.MessageStatusResponse{
			Status:  "error",
			Message: "Attachment ID is required",
		}, nil
	}

	err := h.issueUsecase.DeleteIssueAttachment(ctx, int(req.AttachmentId))
	if err != nil {
		return &proto.MessageStatusResponse{
			Status:  "error",
			Message: fmt.Sprintf("Failed to delete attachment: %v", err),
		}, nil
	}

	return &proto.MessageStatusResponse{
		Status:  "success",
		Message: "Attachment deleted successfully",
	}, nil
}

// AddIssueComment adds a comment to an issue
func (h *IssueHandler) AddIssueComment(ctx context.Context, req *proto.AddIssueCommentRequest) (*proto.AddIssueCommentResponse, error) {
	if req.IssueId <= 0 {
		return &proto.AddIssueCommentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	if req.AuthorId <= 0 {
		return &proto.AddIssueCommentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Author ID is required",
			},
		}, nil
	}

	if req.Content == "" {
		return &proto.AddIssueCommentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Comment content is required",
			},
		}, nil
	}

	comment, err := h.issueUsecase.AddIssueComment(
		ctx,
		int(req.IssueId),
		int(req.AuthorId),
		req.Content,
		req.CommentType,
		!req.IsPublic, // Convert IsPublic to IsInternal
	)
	if err != nil {
		return &proto.AddIssueCommentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to add comment: %v", err),
			},
		}, nil
	}

	return &proto.AddIssueCommentResponse{
		Comment: h.convertToProtoComment(comment),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Comment added successfully",
		},
	}, nil
}

// GetIssueComments retrieves comments for an issue
func (h *IssueHandler) GetIssueComments(ctx context.Context, req *proto.GetIssueCommentsRequest) (*proto.GetIssueCommentsResponse, error) {
	if req.IssueId <= 0 {
		return &proto.GetIssueCommentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	comments, err := h.issueUsecase.GetIssueComments(ctx, int(req.IssueId), req.CommentType)
	if err != nil {
		return &proto.GetIssueCommentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get comments: %v", err),
			},
		}, nil
	}

	var protoComments []*proto.IssueComment
	for _, comment := range comments {
		protoComments = append(protoComments, h.convertToProtoComment(comment))
	}

	return &proto.GetIssueCommentsResponse{
		Comments: protoComments,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Comments retrieved successfully",
		},
	}, nil
}

// GetIssueStatusHistory retrieves status change history
func (h *IssueHandler) GetIssueStatusHistory(ctx context.Context, req *proto.GetIssueStatusHistoryRequest) (*proto.GetIssueStatusHistoryResponse, error) {
	if req.IssueId <= 0 {
		return &proto.GetIssueStatusHistoryResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	history, err := h.issueUsecase.GetIssueStatusHistory(ctx, int(req.IssueId))
	if err != nil {
		return &proto.GetIssueStatusHistoryResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get status history: %v", err),
			},
		}, nil
	}

	var protoHistory []*proto.IssueStatusHistory
	for _, historyItem := range history {
		protoHistory = append(protoHistory, h.convertToProtoStatusHistory(historyItem))
	}

	return &proto.GetIssueStatusHistoryResponse{
		History: protoHistory,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Status history retrieved successfully",
		},
	}, nil
}

// GetIssueAnalytics retrieves comprehensive issue analytics
func (h *IssueHandler) GetIssueAnalytics(ctx context.Context, req *proto.GetIssueAnalyticsRequest) (*proto.GetIssueAnalyticsResponse, error) {
	// Set default date range if not provided
	startDate := time.Now().AddDate(0, -1, 0) // Last month
	endDate := time.Now()

	if req.DateFrom != "" {
		if parsed, err := time.Parse("2006-01-02", req.DateFrom); err == nil {
			startDate = parsed
		}
	}
	if req.DateTo != "" {
		if parsed, err := time.Parse("2006-01-02", req.DateTo); err == nil {
			endDate = parsed
		}
	}

	analytics, err := h.issueUsecase.GetIssueAnalytics(ctx, startDate, endDate)
	if err != nil {
		return &proto.GetIssueAnalyticsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get analytics: %v", err),
			},
		}, nil
	}

	return &proto.GetIssueAnalyticsResponse{
		Analytics: h.convertToProtoAnalytics(analytics),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Analytics retrieved successfully",
		},
	}, nil
}

// AssignIssue assigns an issue to a user with proper tracking
func (h *IssueHandler) AssignIssue(ctx context.Context, req *proto.AssignIssueRequest) (*proto.AssignIssueResponse, error) {
	// Validate required fields
	if req.IssueId <= 0 {
		return &proto.AssignIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	if req.AssignedTo <= 0 {
		return &proto.AssignIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Assigned to user ID is required",
			},
		}, nil
	}

	if req.AssignedBy <= 0 {
		return &proto.AssignIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Assigned by user ID is required",
			},
		}, nil
	} // Assign the issue using the usecase
	issue, err := h.issueUsecase.AssignIssue(
		ctx,
		int(req.IssueId),
		int(req.AssignedTo),
		int(req.AssignedBy),
		req.AssignmentNotes,
	)
	if err != nil {
		return &proto.AssignIssueResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to assign issue: %v", err),
			},
		}, nil
	}

	return &proto.AssignIssueResponse{
		Issue: h.convertToEnhancedIssue(issue),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue assigned successfully",
		},
	}, nil
}

// UpdateIssuePriority updates issue priority with proper validation and tracking
func (h *IssueHandler) UpdateIssuePriority(ctx context.Context, req *proto.UpdateIssuePriorityRequest) (*proto.UpdateIssuePriorityResponse, error) {
	// Validate required fields
	if req.IssueId <= 0 {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Issue ID is required",
			},
		}, nil
	}

	if req.Priority == "" {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Priority is required",
			},
		}, nil
	}

	if req.UpdatedBy <= 0 {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Updated by user ID is required",
			},
		}, nil
	}

	// Validate priority value
	validPriorities := map[string]bool{
		"low": true, "medium": true, "high": true, "critical": true,
	}
	if !validPriorities[req.Priority] {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid priority. Valid values: low, medium, high, critical",
			},
		}, nil
	}

	// Get current issue to check existing priority
	issue, err := h.issueUsecase.GetIssue(ctx, int(req.IssueId))
	if err != nil {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Issue not found: %v", err),
			},
		}, nil
	}

	oldPriority := issue.Priority
	if oldPriority == req.Priority {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Priority is already set to the requested value",
			},
		}, nil
	}

	// TODO: Implement priority update in usecase
	// For now, add a comment about the priority change
	_, err = h.issueUsecase.AddIssueComment(
		ctx,
		int(req.IssueId),
		int(req.UpdatedBy),
		fmt.Sprintf("Priority changed from %s to %s. Reason: %s", oldPriority, req.Priority, req.Reason),
		"priority_change",
		false, // Public comment
	)
	if err != nil {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to record priority change: %v", err),
			},
		}, nil
	}

	// Get updated issue (in real implementation, priority would be updated in DB)
	updatedIssue, err := h.issueUsecase.GetIssue(ctx, int(req.IssueId))
	if err != nil {
		return &proto.UpdateIssuePriorityResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get updated issue: %v", err),
			},
		}, nil
	}

	return &proto.UpdateIssuePriorityResponse{
		Issue: h.convertToEnhancedIssue(updatedIssue),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Priority update recorded successfully (implementation pending)",
		},
	}, nil
}

// VerifyIssueCompletion verifies issue completion with tenant feedback
// 🎯 CLOSED: Tenant feedback images (optional), Satisfaction proof, Final verification
func (h *IssueHandler) VerifyIssueCompletion(ctx context.Context, req *proto.VerifyIssueCompletionRequest) (*proto.VerifyIssueCompletionResponse, error) {
	return &proto.VerifyIssueCompletionResponse{
		Status: &proto.MessageStatusResponse{
			Status:  "error",
			Message: "Issue completion verification functionality not yet implemented",
		},
	}, nil
}

// GetIssueImage retrieves the image attached to an issue (LEGACY - use GetIssueAttachment instead)
func (h *IssueHandler) GetIssueImage(ctx context.Context, req *proto.GetIssueImageRequest) (*proto.IssueAttachmentResponse, error) {
	// Validate request
	if req.IssueId <= 0 {
		return &proto.IssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid issue ID",
			},
		}, fmt.Errorf("invalid issue ID: %d", req.IssueId)
	}

	// Get image content from usecase
	imageContent, fileType, err := h.issueUsecase.GetIssueImage(ctx, int(req.IssueId))
	if err != nil {
		return &proto.IssueAttachmentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to retrieve issue image: %s", err.Error()),
			},
		}, err
	}

	// Determine content encoding based on request
	contentEncoding := "binary"
	responseContent := imageContent

	if req.Encoding == "base64" {
		contentEncoding = "base64"
		responseContent = []byte(base64.StdEncoding.EncodeToString(imageContent))
	}

	// Create image metadata
	metadata := &proto.ImageMetadata{
		Format:       fileType,
		SizeBytes:    int32(len(imageContent)),
		HasThumbnail: false, // Legacy support - no thumbnails for now
	}

	// Handle format conversion if requested
	if req.Format != "" && req.Format != fileType {
		// For now, we don't convert formats - just return the original
		// In a production system, you might want to implement format conversion
	}

	return &proto.IssueAttachmentResponse{
		Content:         responseContent,
		FileType:        fileType,
		ContentEncoding: contentEncoding,
		Metadata:        metadata,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue image retrieved successfully",
		},
	}, nil
}

// GetIssuePerformanceDashboard retrieves performance dashboard data for issues
func (h *IssueHandler) GetIssuePerformanceDashboard(ctx context.Context, req *emptypb.Empty) (*proto.IssuePerformanceDashboardResponse, error) {
	// Get analytics data from the last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	analytics, err := h.issueUsecase.GetIssueAnalytics(ctx, startDate, endDate)
	if err != nil {
		return &proto.IssuePerformanceDashboardResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to retrieve issue analytics: %s", err.Error()),
			},
		}, err
	}

	// Create performance dashboard with correct field names
	performanceDashboard := &proto.IssuePerformanceDashboard{
		TotalIssues:             int32(analytics.TotalIssues),
		OpenIssues:              int32(analytics.OpenIssues),
		InProgressIssues:        int32(analytics.InProgressIssues),
		ResolvedIssues:          int32(analytics.ResolvedIssues),
		ClosedIssues:            int32(analytics.ClosedIssues),
		AvgResolutionHours:      analytics.AvgResolutionTime,
		MedianResolutionHours:   analytics.AvgResolutionTime,         // Using same value for now
		AvgSatisfaction:         4.0,                                 // Default placeholder
		SatisfactionPercentage:  80.0,                                // Default placeholder
		AvgEstimationErrorHours: 2.0,                                 // Default placeholder
		IssuesThisWeek:          int32(analytics.OpenIssues / 4),     // Rough estimate
		ResolvedThisWeek:        int32(analytics.ResolvedIssues / 4), // Rough estimate
		LastUpdated:             timestamppb.New(endDate),
	}
	return &proto.IssuePerformanceDashboardResponse{
		Dashboard: performanceDashboard,
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Issue performance dashboard retrieved successfully",
		},
	}, nil
}

// ===== ENHANCED MULTI-IMAGE STATUS TRANSITION METHODS =====
// NOTE: These methods use existing proto response types until new proto definitions are added

// UpdateToInProgressWithImagesBasic updates an issue to in_progress status with progress images
// 🔧 This is called by maintenance staff when they start working on the issue
// TODO: Update to use proper proto definitions once they are added
func (h *IssueHandler) UpdateToInProgressWithImagesBasic(ctx context.Context, issueID, staffID int, progressImages []issueUsecase.FileHeaderInterface, progressNotes string) error {
	// Call usecase method directly for now
	_, err := h.issueUsecase.UpdateToInProgressWithImages(
		ctx,
		issueID,
		staffID,
		progressImages,
		progressNotes,
	)
	return err
}

// UpdateToResolvedWithImagesBasic updates an issue to resolved status with completion images
// ✅ This is called by maintenance staff when they complete the repair work
// TODO: Update to use proper proto definitions once they are added
func (h *IssueHandler) UpdateToResolvedWithImagesBasic(ctx context.Context, issueID, staffID int, completionImages []issueUsecase.FileHeaderInterface, completionNotes string) error {
	// Call usecase method directly for now
	_, err := h.issueUsecase.UpdateToResolvedWithImages(
		ctx,
		issueID,
		staffID,
		completionImages,
		completionNotes,
	)
	return err
}

// UpdateToClosedWithImagesBasic updates an issue to closed status with feedback images
// 🎯 This is called by tenants when they verify and approve the completed work
// TODO: Update to use proper proto definitions once they are added
func (h *IssueHandler) UpdateToClosedWithImagesBasic(ctx context.Context, issueID, tenantID int, feedbackImages []issueUsecase.FileHeaderInterface, feedbackNotes string, rating int) error {
	// Call usecase method directly for now
	_, err := h.issueUsecase.UpdateToClosedWithImages(
		ctx,
		issueID,
		tenantID,
		feedbackImages,
		feedbackNotes,
		rating,
	)
	return err
}

// ReportIssueWithMultipleImagesBasic creates a new issue with multiple initial report images
// 📊 This is called by tenants when they first report an issue
// TODO: Update to use proper proto definitions once they are added
func (h *IssueHandler) ReportIssueWithMultipleImagesBasic(ctx context.Context, tenantID, reportedByID int, description string, reportImages []issueUsecase.FileHeaderInterface) (*entity.Issue, error) {
	// Call usecase method directly for now
	return h.issueUsecase.ReportIssueWithMultipleImages(
		ctx,
		tenantID,
		reportedByID,
		description,
		reportImages,
	)
}

// GetIssueWithFullWorkflowBasic retrieves an issue with all its attachments organized by workflow step
// 📋 This provides a complete view of the issue's lifecycle with all images
// TODO: Update to use proper proto definitions once they are added
func (h *IssueHandler) GetIssueWithFullWorkflowBasic(ctx context.Context, issueID int) (*entity.Issue, map[string][]*entity.IssueAttachment, []*entity.IssueStatusHistory, error) {
	// Call usecase method directly for now
	return h.issueUsecase.GetIssueWithFullWorkflow(ctx, issueID)
}

// Helper methods for entity conversion
func (h *IssueHandler) convertToEnhancedIssue(issue *entity.Issue) *proto.EnhancedIssue {
	enhancedIssue := &proto.EnhancedIssue{IssueId: int32(issue.IssueID),
		Description: issue.Description,
		Status:      issue.Status,
		ReportedAt:  timestamppb.New(issue.ReportedAt),
		ReportedBy:  int32(issue.ReportedBy),
	}

	// Handle optional UpdatedAt
	if issue.UpdatedAt != nil {
		enhancedIssue.UpdatedAt = timestamppb.New(*issue.UpdatedAt)
	}

	// Handle optional tenant ID
	if issue.TenantID != nil {
		enhancedIssue.TenantId = int32(*issue.TenantID)
	}

	// Handle optional booking ID
	if issue.BookingID != nil {
		enhancedIssue.BookingId = int32(*issue.BookingID)
	}

	// Handle resolved timestamp
	if issue.ResolvedAt != nil {
		enhancedIssue.ResolvedAt = timestamppb.New(*issue.ResolvedAt)
	}

	// Set priority (default to medium if not set)
	if issue.Priority != "" {
		enhancedIssue.Priority = issue.Priority
	} else {
		enhancedIssue.Priority = "medium"
	}
	// Set category if available
	if issue.Category != "" {
		enhancedIssue.Category = issue.Category
	}

	// Handle assignment fields
	if issue.AssignedTo != nil {
		enhancedIssue.AssignedTo = int32(*issue.AssignedTo)
	}
	if issue.AssignedAt != nil {
		enhancedIssue.AssignedAt = timestamppb.New(*issue.AssignedAt)
	}

	// Legacy compatibility fields
	enhancedIssue.ImageFileUrl = issue.ImageFileURL
	enhancedIssue.ImageFileType = issue.ImageFileType
	enhancedIssue.HasImageAttachment = issue.ImageFileURL != ""

	return enhancedIssue
}

func (h *IssueHandler) convertToProtoAttachment(attachment *entity.IssueAttachment) *proto.IssueAttachment {
	return &proto.IssueAttachment{
		AttachmentId:       int32(attachment.AttachmentID),
		IssueId:            int32(attachment.IssueID),
		UploadedBy:         int32(attachment.UploadedBy),
		FileName:           attachment.Filename,
		FilePath:           attachment.StoragePath,
		FileType:           attachment.FileType,
		FileSizeBytes:      int32(attachment.FileSize),
		MimeType:           attachment.FileType, // Use FileType as MimeType for now
		AttachmentType:     attachment.AttachmentType,
		IsPrimary:          attachment.IsPrimary, // Fix: Include the IsPrimary field
		ContextDescription: attachment.Description,
		UploadedAt:         timestamppb.New(attachment.UploadedAt),
		ThumbnailPath:      attachment.ThumbnailPath,
	}
}

func (h *IssueHandler) convertToProtoComment(comment *entity.IssueComment) *proto.IssueComment {
	return comment.ToProto()
}

func (h *IssueHandler) convertToProtoStatusHistory(history *entity.IssueStatusHistory) *proto.IssueStatusHistory {
	return history.ToProto()
}

func (h *IssueHandler) convertToProtoAnalytics(analytics *entity.IssueAnalytics) *proto.IssueAnalytics {
	return &proto.IssueAnalytics{
		TotalIssues:        int32(analytics.TotalIssues),
		OpenIssues:         int32(analytics.OpenIssues),
		InProgressIssues:   int32(analytics.InProgressIssues),
		ResolvedIssues:     int32(analytics.ResolvedIssues),
		ClosedIssues:       int32(analytics.ClosedIssues),
		AvgResolutionHours: analytics.AvgResolutionTime,
		// Map entity fields to proto fields
		CriticalIssues:       int32(0), // Default for now
		HighPriorityIssues:   int32(0), // Default for now
		MediumPriorityIssues: int32(0), // Default for now
		LowPriorityIssues:    int32(0), // Default for now
	}
}
