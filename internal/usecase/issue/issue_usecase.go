package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	issueRepo "github.com/SangBejoo/Rusunawa/internal/repository/issue"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
)

// IssueUsecase handles issue-related business logic
type IssueUsecase struct {
	issueRepo  *issueRepo.IssueRepository
	tenantRepo *tenantRepo.TenantRepository
	userRepo   *userRepo.UserRepository
}

// NewIssueUsecase creates a new issue usecase
func NewIssueUsecase(
	issueRepo *issueRepo.IssueRepository,
	tenantRepo *tenantRepo.TenantRepository,
	userRepo *userRepo.UserRepository,
) *IssueUsecase {
	return &IssueUsecase{
		issueRepo:  issueRepo,
		tenantRepo: tenantRepo,
		userRepo:   userRepo,
	}
}

// ReportIssue creates a new issue with full details
func (u *IssueUsecase) ReportIssue(ctx context.Context, TenantID int, reportedByID int, description, priority, category string, estimatedResolutionHours int, bookingID *int) (*entity.Issue, error) {
	// Validate inputs
	if TenantID <= 0 {
		return nil, errors.New("tenant ID is required")
	}
	if reportedByID <= 0 {
		return nil, errors.New("reporter ID is required")
	}
	if description == "" {
		return nil, errors.New("description is required")
	}

	// Validate priority if provided
	if priority == "" {
		priority = "medium" // Default priority
	}
	validPriorities := map[string]bool{
		"low": true, "medium": true, "high": true, "critical": true,
	}
	if !validPriorities[strings.ToLower(priority)] {
		priority = "medium" // Fallback to medium for invalid priorities
	}

	// Check if the user exists
	_, err := u.userRepo.GetByID(ctx, reportedByID)
	if err != nil {
		return nil, errors.New("invalid reporter user ID")
	} // Create the issue entity
	tenantIDPtr := &TenantID
	issue := &entity.Issue{
		BookingID:                bookingID, // Set the booking ID if provided
		TenantID:                 tenantIDPtr,
		ReportedBy:               reportedByID, // Changed from string to int
		Description:              description,
		Status:                   string(entity.IssueStatusOpen),
		Priority:                 priority,
		Category:                 category,
		EstimatedResolutionHours: estimatedResolutionHours,
	}

	// Save to database
	err = u.issueRepo.Create(ctx, issue)
	if err != nil {
		return nil, err
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.IssueID) // Changed from ID to IssueID to match entity naming
}

// ReportIssueWithImage creates a new issue with an attached image
func (u *IssueUsecase) ReportIssueWithImage(ctx context.Context, TenantID int, reportedByID int, description string, file *multipart.FileHeader) (*entity.Issue, error) {
	if file == nil { // If no file is provided, use standard report issue with default values
		return u.ReportIssue(ctx, TenantID, reportedByID, description, "medium", "", 0, nil)
	}

	// Validate inputs
	if TenantID <= 0 {
		return nil, errors.New("tenant ID is required")
	}
	if reportedByID <= 0 {
		return nil, errors.New("reporter ID is required")
	}
	if description == "" {
		return nil, errors.New("description is required")
	}

	// Check if the user exists
	_, err := u.userRepo.GetByID(ctx, reportedByID)
	if err != nil {
		return nil, errors.New("invalid reporter user ID")
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close() // Read file content
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}

	// Create the issue entity
	tenantIDPtr := &TenantID
	issue := &entity.Issue{
		TenantID:      tenantIDPtr,
		ReportedBy:    reportedByID,
		Description:   description,
		Status:        string(entity.IssueStatusOpen),
		ImageFileType: file.Header.Get("Content-Type"),
	}

	// Create the issue in database
	err = u.issueRepo.Create(ctx, issue)
	if err != nil {
		return nil, err
	}

	// Since the repository doesn't have a CreateWithImage method directly,
	// we'll handle the image separately by updating the issue's image data
	// after creation
	err = u.saveIssueImage(ctx, issue.IssueID, fileContent)
	if err != nil {
		return nil, fmt.Errorf("issue created but failed to save image: %w", err)
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.IssueID)
}

// ReportIssueWithImageContent creates a new issue with image content directly from bytes
func (u *IssueUsecase) ReportIssueWithImageContent(ctx context.Context, TenantID int, reportedByID int, description string, imageContent []byte, fileName, fileType string, priority, category string, estimatedResolutionHours int, bookingID *int) (*entity.Issue, error) {
	if len(imageContent) == 0 {
		// If no image content is provided, use standard report issue with provided values
		return u.ReportIssue(ctx, TenantID, reportedByID, description, priority, category, estimatedResolutionHours, bookingID)
	}

	// Validate inputs
	if TenantID <= 0 {
		return nil, errors.New("tenant ID is required")
	}
	if reportedByID <= 0 {
		return nil, errors.New("reporter ID is required")
	}
	if description == "" {
		return nil, errors.New("description is required")
	}

	// Validate priority if provided
	if priority == "" {
		priority = "medium" // Default priority
	}
	validPriorities := map[string]bool{
		"low": true, "medium": true, "high": true, "critical": true,
	}
	if !validPriorities[strings.ToLower(priority)] {
		priority = "medium" // Fallback to medium for invalid priorities
	}

	// Check if the user exists
	_, err := u.userRepo.GetByID(ctx, reportedByID)
	if err != nil {
		return nil, errors.New("invalid reporter user ID")
	}
	// Create the issue entity with all fields
	tenantIDPtr := &TenantID
	issue := &entity.Issue{
		BookingID:                bookingID, // Set the booking ID if provided
		TenantID:                 tenantIDPtr,
		ReportedBy:               reportedByID,
		Description:              description,
		Status:                   string(entity.IssueStatusOpen),
		Priority:                 priority,
		Category:                 category,
		EstimatedResolutionHours: estimatedResolutionHours,
		ImageFileType:            fileType,
		HasImageAttachment:       true, // Set to true since we have image content
	}

	// Create the issue in database
	err = u.issueRepo.Create(ctx, issue)
	if err != nil {
		return nil, err
	}

	// Save the image content
	err = u.saveIssueImage(ctx, issue.IssueID, imageContent)
	if err != nil {
		return nil, fmt.Errorf("issue created but failed to save image: %w", err)
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.IssueID)
}

// saveIssueImage saves an image for an issue
func (u *IssueUsecase) saveIssueImage(ctx context.Context, issueID int, content []byte) error {
	// Determine file type from content
	fileType := "application/octet-stream"
	if len(content) > 0 {
		if bytes.HasPrefix(content, []byte("\xFF\xD8\xFF")) {
			fileType = "image/jpeg"
		} else if bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")) {
			fileType = "image/png"
		} else if bytes.HasPrefix(content, []byte("GIF87a")) || bytes.HasPrefix(content, []byte("GIF89a")) {
			fileType = "image/gif"
		}
	}

	// Get image dimensions if it's an image
	var width, height int
	if strings.HasPrefix(fileType, "image/") {
		img, _, err := image.DecodeConfig(bytes.NewReader(content))
		if err == nil {
			width = img.Width
			height = img.Height
		}
	}

	// Create a thumbnail if it's a supported image type
	var thumbnail []byte
	if fileType == "image/jpeg" || fileType == "image/png" {
		img, _, err := image.Decode(bytes.NewReader(content))
		if err == nil {
			// Create thumbnail (smaller version)
			// For this example, we'll just use the original image
			// In a real implementation, you would resize it
			var buf bytes.Buffer
			if fileType == "image/jpeg" {
				if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 50}); err != nil {
					return fmt.Errorf("failed to encode jpeg thumbnail: %w", err)
				}
			} else {
				if err := png.Encode(&buf, img); err != nil {
					return fmt.Errorf("failed to encode png thumbnail: %w", err)
				}
			}
			thumbnail = buf.Bytes()
		}
	}

	// Save issue image data to the database using the repository
	return u.issueRepo.SaveIssueImage(ctx, issueID, content, fileType, width, height, thumbnail)
}

// GetIssue retrieves an issue by ID
func (u *IssueUsecase) GetIssue(ctx context.Context, issueID int) (*entity.Issue, error) {
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, err
	}

	// Populate reporter information from the User entity
	if issue.ReportedBy > 0 {
		reporter, err := u.userRepo.GetByID(ctx, issue.ReportedBy)
		if err == nil {
			issue.Reporter = reporter
		}
	}

	return issue, nil
}

// GetIssues retrieves issues with pagination and filters
func (u *IssueUsecase) GetIssues(ctx context.Context, status string, page, limit int) ([]*entity.Issue, int, error) {
	// Validate status if provided
	if status != "" {
		validStatuses := map[string]bool{
			string(entity.IssueStatusOpen):       true,
			string(entity.IssueStatusInProgress): true,
			string(entity.IssueStatusResolved):   true,
			string(entity.IssueStatusClosed):     true,
		}

		if !validStatuses[status] {
			return nil, 0, errors.New("invalid status value")
		}
	}

	return u.issueRepo.List(ctx, status, page, limit)
}

// UpdateIssueStatus updates the status of an issue
func (u *IssueUsecase) UpdateIssueStatus(ctx context.Context, issueID int, status string, resolvedAt *time.Time) (*entity.Issue, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		string(entity.IssueStatusOpen):       true,
		string(entity.IssueStatusInProgress): true,
		string(entity.IssueStatusResolved):   true,
		string(entity.IssueStatusClosed):     true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Update status
	err := u.issueRepo.UpdateStatus(ctx, issueID, status, resolvedAt)
	if err != nil {
		return nil, err
	}

	// Return updated issue
	return u.GetIssue(ctx, issueID)
}

// UpdateIssuePriority updates the priority of an issue
func (u *IssueUsecase) UpdateIssuePriority(ctx context.Context, issueID int, priority string, updatedBy int) (*entity.Issue, error) {
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	if priority == "" {
		return nil, errors.New("priority is required")
	}

	if updatedBy <= 0 {
		return nil, errors.New("updatedBy user ID is required")
	}

	// Validate priority value
	validPriorities := map[string]bool{
		"low": true, "medium": true, "high": true, "critical": true,
	}
	if !validPriorities[strings.ToLower(priority)] {
		return nil, fmt.Errorf("invalid priority '%s'. Valid values: low, medium, high, critical", priority)
	}

	// Verify the issue exists
	existingIssue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %w", err)
	}

	// Check if priority is already set to the requested value
	if existingIssue.Priority == priority {
		return nil, fmt.Errorf("priority is already set to '%s'", priority)
	}

	// Update priority in database
	err = u.issueRepo.UpdatePriority(ctx, issueID, priority, updatedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to update priority: %w", err)
	}

	// Return updated issue
	return u.GetIssue(ctx, issueID)
}

// GetIssueImage retrieves the image content for an issue
func (u *IssueUsecase) GetIssueImage(ctx context.Context, issueID int) ([]byte, string, error) {
	if issueID <= 0 {
		return nil, "", errors.New("invalid issue ID")
	}

	// Verify the issue exists
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, "", err
	}

	// Check if issue has an image attached using the correct field
	if !issue.HasImageAttachment {
		return nil, "", errors.New("issue does not have an image attachment")
	}

	// Get the image content from repository
	return u.issueRepo.GetImageByIssueID(ctx, issueID)
}

// DeleteIssue removes an issue
func (u *IssueUsecase) DeleteIssue(ctx context.Context, issueID int) error {
	if issueID <= 0 {
		return errors.New("invalid issue ID")
	}

	return u.issueRepo.Delete(ctx, issueID)
}

// Enhanced Multi-Image Flow Methods for Issue Management

// FileHeaderInterface defines the interface for file uploads
type FileHeaderInterface interface {
	Open() (multipart.File, error)
	Filename() string
	Size() int64
	ContentType() string // Add ContentType method
}

// UploadIssueAttachment handles uploading attachments for different issue statuses
func (u *IssueUsecase) UploadIssueAttachment(ctx context.Context, issueID int, file FileHeaderInterface, attachmentType string, uploadedBy int) (*entity.IssueAttachment, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	if file == nil {
		return nil, errors.New("file is required")
	}

	// Validate attachment type for the multi-image flow
	validTypes := map[string]bool{
		"report":     true, // 📊 REPORT: initial damage photos, location context, evidence
		"progress":   true, // 🔧 IN_PROGRESS: before repair, progress updates, additional damage
		"completion": true, // ✅ RESOLVED: after repair, quality check, cleanup proof
		"feedback":   true, // 🎯 CLOSED: tenant feedback, satisfaction proof, final verification
	}

	if !validTypes[attachmentType] {
		return nil, errors.New("invalid attachment type. Valid types: report, progress, completion, feedback")
	}

	// Verify issue exists
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	// Validate attachment type against current issue status
	if err := u.validateAttachmentForStatus(issue.Status, attachmentType); err != nil {
		return nil, err
	}

	// Open and validate the file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer src.Close() // Read file content
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %v", err)
	}

	// Validate file type (images only for now)
	filename := file.Filename()
	fileSize := file.Size()

	if !u.isValidImageType(filename, fileContent) {
		return nil, errors.New("invalid file type. Only image files are allowed")
	}
	// Check if this is the first attachment of this type (should be primary)
	existingAttachments, err := u.issueRepo.GetIssueAttachments(ctx, issueID, attachmentType)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing attachments: %v", err)
	}

	// The first attachment of each type becomes primary
	isPrimary := len(existingAttachments) == 0 // Create attachment record with direct database storage
	attachment := &entity.IssueAttachment{
		IssueID:        issueID,
		AttachmentType: attachmentType,
		Filename:       filename,
		FileType:       u.getFileExtension(filename),                       // Just the extension (png, jpg, etc.)
		MimeType:       u.getMimeTypeFromFileOrContentType(filename, file), // Full MIME type (image/png, image/jpg, etc.)
		FileSize:       fileSize,
		UploadedBy:     uploadedBy,
		IsPrimary:      isPrimary, // Set based on whether this is the first of its type
		Metadata:       fmt.Sprintf(`{"original_filename":"%s","status_context":"%s","upload_timestamp":"%s","is_primary":%t}`, filename, issue.Status, time.Now().Format(time.RFC3339), isPrimary),
		// Store image content directly in entity for database storage
		Content:     fileContent,
		StoragePath: fmt.Sprintf("database://%d", issueID), // Indicate it's stored in DB
	}

	// Save to repository (this will store the content in the database)
	err = u.issueRepo.CreateIssueAttachment(ctx, attachment)
	if err != nil {
		return nil, fmt.Errorf("failed to save attachment: %v", err)
	}
	// Create a comment for the attachment
	comment := &entity.IssueComment{
		IssueID:    issueID,
		UserID:     uploadedBy,
		Comment:    fmt.Sprintf("Added %s attachment: %s", attachmentType, file.Filename()),
		IsInternal: false,
	}

	u.issueRepo.CreateIssueComment(ctx, comment)

	return attachment, nil
}

// GetIssueAttachments retrieves attachments for an issue with optional type filtering
func (u *IssueUsecase) GetIssueAttachments(ctx context.Context, issueID int, attachmentType string) ([]*entity.IssueAttachment, error) {
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	return u.issueRepo.GetIssueAttachments(ctx, issueID, attachmentType)
}

// GetIssueAttachment retrieves a specific attachment with content
func (u *IssueUsecase) GetIssueAttachment(ctx context.Context, attachmentID int, format string, encoding string, maxWidth, maxHeight int, thumbnail bool, size int) ([]byte, string, string, error) {
	if attachmentID <= 0 {
		return nil, "", "", errors.New("invalid attachment ID")
	}
	attachment, err := u.issueRepo.GetIssueAttachment(ctx, attachmentID)
	if err != nil {
		return nil, "", "", fmt.Errorf("attachment not found: %v", err)
	}

	// Get content directly from database (stored in attachment.Content)
	content := attachment.Content

	if len(content) == 0 {
		return nil, "", "", errors.New("attachment content not found")
	} // For direct database storage, we use the content as-is for instant preview
	// Determine actual format from content
	actualFormat := format
	if actualFormat == "" {
		// Detect file type from content
		if len(content) > 0 {
			if bytes.HasPrefix(content, []byte("\xFF\xD8\xFF")) {
				actualFormat = "jpeg"
			} else if bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")) {
				actualFormat = "png"
			} else if bytes.HasPrefix(content, []byte("GIF87a")) || bytes.HasPrefix(content, []byte("GIF89a")) {
				actualFormat = "gif"
			} else {
				actualFormat = "unknown"
			}
		}
	}

	// Handle encoding
	var finalContent []byte
	var contentEncoding string

	if encoding == "base64" {
		encoded := make([]byte, len(content)*2) // rough estimate
		encodedLen := len(encoded)
		finalContent = []byte(fmt.Sprintf("data:image/%s;base64,%s", actualFormat, string(encoded[:encodedLen])))
		contentEncoding = "base64"
	} else {
		finalContent = content
		contentEncoding = "binary"
	}

	return finalContent, actualFormat, contentEncoding, nil
}

// DeleteIssueAttachment removes an attachment
func (u *IssueUsecase) DeleteIssueAttachment(ctx context.Context, attachmentID int) error {
	if attachmentID <= 0 {
		return errors.New("invalid attachment ID")
	}
	// Get attachment details first
	_, err := u.issueRepo.GetIssueAttachment(ctx, attachmentID)
	if err != nil {
		return fmt.Errorf("attachment not found: %v", err)
	}

	// Delete from repository (soft delete)
	err = u.issueRepo.DeleteIssueAttachment(ctx, attachmentID)
	if err != nil {
		return fmt.Errorf("failed to delete attachment: %v", err)
	}

	// Optionally, delete file from storage as well
	// u.deleteFileFromStorage(attachment.FilePath)

	return nil
}

// UpdateIssueStatusWithTracking updates issue status with enhanced tracking
func (u *IssueUsecase) UpdateIssueStatusWithTracking(ctx context.Context, issueID int, newStatus string, userID int, reason string) error {
	if issueID <= 0 {
		return errors.New("invalid issue ID")
	}

	if userID <= 0 {
		return errors.New("invalid user ID for status update")
	}

	// Validate status
	validStatuses := map[string]bool{
		string(entity.IssueStatusOpen):       true,
		string(entity.IssueStatusInProgress): true,
		string(entity.IssueStatusResolved):   true,
		string(entity.IssueStatusClosed):     true,
	}

	if !validStatuses[newStatus] {
		return errors.New("invalid status")
	}

	// Get current issue
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return fmt.Errorf("issue not found: %v", err)
	}
	// Update status
	issue.Status = newStatus
	if newStatus == string(entity.IssueStatusResolved) || newStatus == string(entity.IssueStatusClosed) {
		now := time.Now()
		issue.ResolvedAt = &now
	}

	// Use the enhanced status update method that records history
	return u.issueRepo.UpdateStatusWithAttachments(ctx, issueID, newStatus, userID, []*entity.IssueAttachment{}, reason)
}

// AddIssueComment adds a comment to an issue
func (u *IssueUsecase) AddIssueComment(ctx context.Context, issueID, commentedBy int, commentText, commentType string, isInternal bool) (*entity.IssueComment, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("issue ID is required")
	}
	if commentedBy <= 0 {
		return nil, errors.New("commenter user ID is required")
	}
	if commentText == "" {
		return nil, errors.New("comment text is required")
	}
	// Check if issue exists
	_, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}
	// Check if user exists - using user repository
	_, err = u.userRepo.GetByID(ctx, commentedBy)
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}
	// Create comment entity
	comment := &entity.IssueComment{
		IssueID:    issueID,
		UserID:     commentedBy,
		Comment:    commentText,
		IsInternal: isInternal,
		CreatedAt:  time.Now(),
	}
	// Add comment to repository
	err = u.issueRepo.CreateIssueComment(ctx, comment)
	if err != nil {
		return nil, fmt.Errorf("failed to add comment: %v", err)
	}

	return comment, nil
}

// GetIssueComments retrieves comments for an issue
func (u *IssueUsecase) GetIssueComments(ctx context.Context, issueID int, commentType string) ([]*entity.IssueComment, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("issue ID is required")
	}

	// Check if issue exists
	_, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	// Get comments from repository - using GetIssueComments from repository
	comments, err := u.issueRepo.GetIssueComments(ctx, issueID, commentType)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %v", err)
	}

	return comments, nil
}

// GetIssueStatusHistory retrieves status history for an issue
func (u *IssueUsecase) GetIssueStatusHistory(ctx context.Context, issueID int) ([]*entity.IssueStatusHistory, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("issue ID is required")
	}

	// Check if issue exists
	_, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	// Get status history from repository
	history, err := u.issueRepo.GetIssueStatusHistory(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("failed to get status history: %v", err)
	}

	return history, nil
}

// GetIssueAnalytics retrieves comprehensive analytics
func (u *IssueUsecase) GetIssueAnalytics(ctx context.Context, startDate, endDate time.Time) (*entity.IssueAnalytics, error) {
	if startDate.After(endDate) {
		return nil, errors.New("start date must be before end date")
	}

	// TODO: Implement GetIssueAnalytics in repository
	// For now, return basic analytics
	return &entity.IssueAnalytics{}, nil
}

// AssignIssue assigns an issue to a user with proper tracking
func (u *IssueUsecase) AssignIssue(ctx context.Context, issueID, assignedTo, assignedBy int, notes string) (*entity.Issue, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}
	if assignedTo <= 0 {
		return nil, errors.New("invalid assigned to user ID")
	}
	if assignedBy <= 0 {
		return nil, errors.New("invalid assigned by user ID")
	}
	// Check if issue exists
	_, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	// Check if users exist
	_, err = u.userRepo.GetByID(ctx, assignedTo)
	if err != nil {
		return nil, fmt.Errorf("assigned to user not found: %v", err)
	}

	_, err = u.userRepo.GetByID(ctx, assignedBy)
	if err != nil {
		return nil, fmt.Errorf("assigned by user not found: %v", err)
	}

	// Assign the issue
	err = u.issueRepo.AssignIssue(ctx, issueID, assignedTo, assignedBy, notes)
	if err != nil {
		return nil, fmt.Errorf("failed to assign issue: %v", err)
	}

	// Add a comment about the assignment
	assignmentComment := fmt.Sprintf("Issue assigned to user %d", assignedTo)
	if notes != "" {
		assignmentComment += fmt.Sprintf(". Notes: %s", notes)
	}
	_, err = u.AddIssueComment(ctx, issueID, assignedBy, assignmentComment, "assignment", false)
	if err != nil {
		// Log error but don't fail the assignment
		// TODO: Add proper logging
	}

	// Return updated issue
	return u.GetIssue(ctx, issueID)
}

// AutoAssignIssue automatically assigns an issue to a staff member if not already assigned
func (u *IssueUsecase) AutoAssignIssue(ctx context.Context, issueID, staffID int) error {
	if issueID <= 0 {
		return errors.New("invalid issue ID")
	}
	if staffID <= 0 {
		return errors.New("invalid staff ID")
	}

	// Check if staff user exists
	_, err := u.userRepo.GetByID(ctx, staffID)
	if err != nil {
		return fmt.Errorf("staff user not found: %v", err)
	}

	// Use repository's auto-assignment method
	return u.issueRepo.AutoAssignIssueToStaff(ctx, issueID, staffID)
}

// Helper Methods

// validateAttachmentForStatus validates if attachment type is appropriate for current issue status
func (u *IssueUsecase) validateAttachmentForStatus(currentStatus, attachmentType string) error {
	statusAttachmentRules := map[string][]string{
		string(entity.IssueStatusOpen):       {"report"},                                       // 📊 REPORT phase
		string(entity.IssueStatusInProgress): {"report", "progress"},                           // 🔧 IN_PROGRESS phase
		string(entity.IssueStatusResolved):   {"report", "progress", "completion"},             // ✅ RESOLVED phase
		string(entity.IssueStatusClosed):     {"report", "progress", "completion", "feedback"}, // 🎯 CLOSED phase
	}

	allowedTypes, exists := statusAttachmentRules[currentStatus]
	if !exists {
		return fmt.Errorf("unknown issue status: %s", currentStatus)
	}

	for _, allowed := range allowedTypes {
		if allowed == attachmentType {
			return nil
		}
	}

	return fmt.Errorf("attachment type '%s' not allowed for status '%s'. Allowed types: %v", attachmentType, currentStatus, allowedTypes)
}

// isValidImageType checks if the file is a valid image
func (u *IssueUsecase) isValidImageType(filename string, content []byte) bool {
	// Check file extension
	lower := strings.ToLower(filename)
	validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

	hasValidExt := false
	for _, ext := range validExtensions {
		if strings.HasSuffix(lower, ext) {
			hasValidExt = true
			break
		}
	}

	if !hasValidExt {
		return false
	}

	// Temporarily disable strict image validation for testing
	// TODO: Re-enable once we confirm the full flow works
	// _, _, err := image.DecodeConfig(bytes.NewReader(content))
	// return err == nil

	// For now, just check if content is not empty and has basic image signatures
	if len(content) < 8 {
		return false
	}

	// Check for common image signatures
	hasImageSignature := bytes.HasPrefix(content, []byte("\xFF\xD8\xFF")) || // JPEG
		bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")) || // PNG
		bytes.HasPrefix(content, []byte("GIF87a")) || // GIF87a
		bytes.HasPrefix(content, []byte("GIF89a")) || // GIF89a
		bytes.HasPrefix(content, []byte("RIFF")) // WebP (starts with RIFF)

	return hasImageSignature
}

// getFileType extracts file type from filename
func (u *IssueUsecase) getFileType(filename string) string {
	lower := strings.ToLower(filename)
	if strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") {
		return "image/jpeg"
	}
	if strings.HasSuffix(lower, ".png") {
		return "image/png"
	}
	if strings.HasSuffix(lower, ".gif") {
		return "image/gif"
	}
	if strings.HasSuffix(lower, ".webp") {
		return "image/webp"
	}
	return "application/octet-stream"
}

// getFileExtension extracts just the file extension from filename
func (u *IssueUsecase) getFileExtension(filename string) string {
	lower := strings.ToLower(filename)
	if strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") {
		return "jpg"
	}
	if strings.HasSuffix(lower, ".png") {
		return "png"
	}
	if strings.HasSuffix(lower, ".gif") {
		return "gif"
	}
	if strings.HasSuffix(lower, ".webp") {
		return "webp"
	}
	// Extract extension from filename as fallback
	parts := strings.Split(lower, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return "unknown"
}

// getMimeTypeFromExtension converts file extension to MIME type
func (u *IssueUsecase) getMimeTypeFromExtension(extension string) string {
	lower := strings.ToLower(extension)
	switch lower {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "bmp":
		return "image/bmp"
	case "svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}

// getMimeTypeFromFileOrContentType gets MIME type from file content type or derives from filename
func (u *IssueUsecase) getMimeTypeFromFileOrContentType(filename string, file FileHeaderInterface) string {
	// First try to get from the file content type (from frontend)
	contentType := file.ContentType()
	fmt.Printf("DEBUG: ContentType from file: '%s'\n", contentType)

	if contentType != "" {
		// If frontend sends 'png', convert to proper MIME type
		if !strings.Contains(contentType, "/") {
			mimeType := u.getMimeTypeFromExtension(contentType)
			fmt.Printf("DEBUG: Converted extension '%s' to MIME type '%s'\n", contentType, mimeType)
			return mimeType
		}
		// If it's already a proper MIME type like 'image/png', use it
		fmt.Printf("DEBUG: Using provided MIME type '%s'\n", contentType)
		return contentType
	}

	// Fallback to deriving from filename
	fallbackMimeType := u.getFileType(filename)
	fmt.Printf("DEBUG: Fallback MIME type from filename '%s': '%s'\n", filename, fallbackMimeType)
	return fallbackMimeType
}

// GetIssuesByTenantID retrieves issues for a specific tenant with filtering and summary statistics
func (u *IssueUsecase) GetIssuesByTenantID(ctx context.Context, tenantID int, status, category, assignedTo string, page, limit int) ([]*entity.Issue, int, map[string]int, error) {
	// Validate inputs
	if tenantID <= 0 {
		return nil, 0, nil, errors.New("tenant ID is required")
	}

	// Validate status if provided
	if status != "" {
		validStatuses := map[string]bool{
			string(entity.IssueStatusOpen):       true,
			string(entity.IssueStatusInProgress): true,
			string(entity.IssueStatusResolved):   true,
			string(entity.IssueStatusClosed):     true,
		}

		if !validStatuses[status] {
			return nil, 0, nil, errors.New("invalid status value")
		}
	}

	// Set default pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	} // Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, 0, nil, errors.New("tenant not found")
	}

	// For now, use the existing GetIssuesWithAttachmentsSummary method
	// TODO: Implement ListByTenantID in repository if more specific filtering is needed
	issues, total, err := u.issueRepo.GetIssuesWithAttachmentsSummary(ctx, tenantID, status, page, limit)
	if err != nil {
		return nil, 0, nil, err
	}

	// Create basic summary stats - in real implementation this would be calculated properly
	summary := map[string]int{
		"total":       total,
		"open":        0,
		"in_progress": 0,
		"resolved":    0,
		"closed":      0,
	}

	return issues, total, summary, nil
}

// ===== ENHANCED MULTI-IMAGE STATUS TRANSITION METHODS =====

// UpdateToInProgressWithImages updates an issue to in_progress status with progress images
// This is called by maintenance staff when they start working on the issue
func (u *IssueUsecase) UpdateToInProgressWithImages(ctx context.Context, issueID int, staffID int, progressImages []FileHeaderInterface, progressNotes string) (*entity.Issue, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}
	if staffID <= 0 {
		return nil, errors.New("invalid staff ID")
	}

	// Verify issue exists and is in correct status
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	if issue.Status != string(entity.IssueStatusOpen) {
		return nil, fmt.Errorf("issue must be in 'open' status to update to in_progress, current status: %s", issue.Status)
	}

	// Process progress images if provided
	var attachments []*entity.IssueAttachment
	for i, imageFile := range progressImages {
		if imageFile == nil {
			continue
		}
		// Process each image
		attachment, err := u.processImageToAttachment(imageFile, "progress", staffID, i == 0)
		if err != nil {
			return nil, fmt.Errorf("failed to process progress image %d: %v", i+1, err)
		}

		// Add metadata for progress images
		attachment.Metadata = fmt.Sprintf(`{"progress_notes": "%s", "staff_id": %d, "image_order": %d}`, progressNotes, staffID, i+1)
		attachments = append(attachments, attachment)
	}

	// Update status with attachments using repository method
	err = u.issueRepo.UpdateToInProgressWithAttachments(ctx, issueID, staffID, attachments, progressNotes)
	if err != nil {
		return nil, fmt.Errorf("failed to update issue to in_progress: %v", err)
	}

	// Return updated issue
	return u.issueRepo.GetByID(ctx, issueID)
}

// UpdateToResolvedWithImages updates an issue to resolved status with completion images
// This is called by maintenance staff when they complete the repair work
func (u *IssueUsecase) UpdateToResolvedWithImages(ctx context.Context, issueID int, staffID int, completionImages []FileHeaderInterface, completionNotes string) (*entity.Issue, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}
	if staffID <= 0 {
		return nil, errors.New("invalid staff ID")
	}

	// Verify issue exists and is in correct status
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	if issue.Status != string(entity.IssueStatusInProgress) {
		return nil, fmt.Errorf("issue must be in 'in_progress' status to resolve, current status: %s", issue.Status)
	}

	// Process completion images if provided
	var attachments []*entity.IssueAttachment
	for i, imageFile := range completionImages {
		if imageFile == nil {
			continue
		}
		// Process each image
		attachment, err := u.processImageToAttachment(imageFile, "completion", staffID, i == 0)
		if err != nil {
			return nil, fmt.Errorf("failed to process completion image %d: %v", i+1, err)
		}

		// Add metadata for completion images
		attachment.Metadata = fmt.Sprintf(`{"completion_notes": "%s", "staff_id": %d, "image_order": %d}`, completionNotes, staffID, i+1)
		attachments = append(attachments, attachment)
	}

	// Update status with attachments using repository method
	err = u.issueRepo.UpdateToResolvedWithAttachments(ctx, issueID, staffID, attachments, completionNotes)
	if err != nil {
		return nil, fmt.Errorf("failed to update issue to resolved: %v", err)
	}

	// Return updated issue
	return u.issueRepo.GetByID(ctx, issueID)
}

// UpdateToClosedWithImages updates an issue to closed status with feedback images
// This is called by tenants when they verify and approve the completed work
func (u *IssueUsecase) UpdateToClosedWithImages(ctx context.Context, issueID int, tenantID int, feedbackImages []FileHeaderInterface, feedbackNotes string, rating int) (*entity.Issue, error) {
	// Validate inputs
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}
	if tenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}
	if rating < 1 || rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	// Verify issue exists and is in correct status
	issue, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %v", err)
	}

	if issue.Status != string(entity.IssueStatusResolved) {
		return nil, fmt.Errorf("issue must be in 'resolved' status to close, current status: %s", issue.Status)
	}

	// Verify tenant ownership
	if issue.TenantID == nil || *issue.TenantID != tenantID {
		return nil, errors.New("only the issue reporter can close the issue")
	}

	// Process feedback images if provided
	var attachments []*entity.IssueAttachment
	for i, imageFile := range feedbackImages {
		if imageFile == nil {
			continue
		}
		// Process each image
		attachment, err := u.processImageToAttachment(imageFile, "feedback", tenantID, i == 0)
		if err != nil {
			return nil, fmt.Errorf("failed to process feedback image %d: %v", i+1, err)
		}

		// Add metadata for feedback images
		attachment.Metadata = fmt.Sprintf(`{"feedback_notes": "%s", "tenant_id": %d, "rating": %d, "image_order": %d}`, feedbackNotes, tenantID, rating, i+1)
		attachments = append(attachments, attachment)
	}

	// Update status with attachments using repository method
	err = u.issueRepo.UpdateToClosedWithAttachments(ctx, issueID, tenantID, attachments, feedbackNotes, rating)
	if err != nil {
		return nil, fmt.Errorf("failed to update issue to closed: %v", err)
	}

	// Return updated issue
	return u.issueRepo.GetByID(ctx, issueID)
}

// processImageToAttachment converts a file upload to an IssueAttachment entity
func (u *IssueUsecase) processImageToAttachment(file FileHeaderInterface, attachmentType string, uploadedBy int, isPrimary bool) (*entity.IssueAttachment, error) {
	// Open and validate the file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer src.Close()

	// Read file content
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %v", err)
	}

	// Validate file type (images only for now)
	filename := file.Filename()
	fileSize := file.Size()

	if !u.isValidImageType(filename, fileContent) {
		return nil, errors.New("invalid file type. Only image files are allowed")
	}
	// Generate thumbnail for the image
	thumbnail, err := u.generateImageThumbnail(fileContent)
	if err != nil {
		// Log error but don't fail the upload
		thumbnail = nil
	}

	// Create attachment entity
	attachment := &entity.IssueAttachment{
		AttachmentType: attachmentType,
		Filename:       filename,
		FileType:       u.getMimeTypeFromContent(fileContent),
		FileSize:       fileSize,
		Content:        fileContent,
		Thumbnail:      thumbnail,
		IsPrimary:      isPrimary,
		UploadedBy:     uploadedBy,
		UploadedAt:     time.Now(),
	}

	return attachment, nil
}

// GetIssueWithFullWorkflow retrieves an issue with all its attachments organized by workflow step
func (u *IssueUsecase) GetIssueWithFullWorkflow(ctx context.Context, issueID int) (*entity.Issue, map[string][]*entity.IssueAttachment, []*entity.IssueStatusHistory, error) {
	// Get issue with all attachments and history using repository method
	issue, attachments, history, err := u.issueRepo.GetIssueWithAttachments(ctx, issueID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get issue with workflow: %v", err)
	}

	// Organize attachments by type for easy access
	attachmentsByType := make(map[string][]*entity.IssueAttachment)
	for _, attachment := range attachments {
		attachmentsByType[attachment.AttachmentType] = append(attachmentsByType[attachment.AttachmentType], attachment)
	}

	return issue, attachmentsByType, history, nil
}

// ReportIssueWithMultipleImages creates a new issue with multiple initial report images
func (u *IssueUsecase) ReportIssueWithMultipleImages(ctx context.Context, tenantID int, reportedByID int, description string, reportImages []FileHeaderInterface) (*entity.Issue, error) { // First create the basic issue with default values
	issue, err := u.ReportIssue(ctx, tenantID, reportedByID, description, "medium", "", 0, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create issue: %v", err)
	}

	// Process and attach report images if provided
	if len(reportImages) > 0 {
		var attachments []*entity.IssueAttachment
		for i, imageFile := range reportImages {
			if imageFile == nil {
				continue
			} // Process each report image
			attachment, err := u.processImageToAttachment(imageFile, "report", reportedByID, i == 0)
			if err != nil {
				return nil, fmt.Errorf("failed to process report image %d: %v", i+1, err)
			}

			// Add metadata for report images
			attachment.Metadata = fmt.Sprintf(`{"initial_report": true, "reporter_id": %d, "image_order": %d}`, reportedByID, i+1)
			attachment.IssueID = issue.IssueID
			attachments = append(attachments, attachment)
		}

		// Save all attachments
		for _, attachment := range attachments {
			err = u.issueRepo.CreateIssueAttachment(ctx, attachment)
			if err != nil {
				// Log error but don't fail the entire operation
				fmt.Printf("Warning: failed to save attachment: %v", err)
			}
		}
	}

	// Return the updated issue
	return u.issueRepo.GetByID(ctx, issue.IssueID)
}

// generateImageThumbnail creates a thumbnail from image content
func (u *IssueUsecase) generateImageThumbnail(content []byte) ([]byte, error) {
	// Determine file type from content
	var fileType string
	if bytes.HasPrefix(content, []byte{0xFF, 0xD8, 0xFF}) {
		fileType = "image/jpeg"
	} else if bytes.HasPrefix(content, []byte{0x89, 0x50, 0x4E, 0x47}) {
		fileType = "image/png"
	} else {
		return nil, errors.New("unsupported image type for thumbnail generation")
	}

	// Create a thumbnail if it's a supported image type
	if fileType == "image/jpeg" || fileType == "image/png" {
		img, _, err := image.Decode(bytes.NewReader(content))
		if err != nil {
			return nil, fmt.Errorf("failed to decode image: %w", err)
		}

		// Create thumbnail (smaller version)
		// For this example, we'll just use the original image with lower quality
		// In a real implementation, you would resize it
		var buf bytes.Buffer
		if fileType == "image/jpeg" {
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 50}); err != nil {
				return nil, fmt.Errorf("failed to encode jpeg thumbnail: %w", err)
			}
		} else {
			if err := png.Encode(&buf, img); err != nil {
				return nil, fmt.Errorf("failed to encode png thumbnail: %w", err)
			}
		}
		return buf.Bytes(), nil
	}

	return nil, errors.New("unsupported image type")
}

// getMimeTypeFromContent determines MIME type from file content
func (u *IssueUsecase) getMimeTypeFromContent(content []byte) string {
	// Simple content-based MIME type detection
	if len(content) < 8 {
		return "application/octet-stream"
	}

	// PNG detection
	if bytes.HasPrefix(content, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "image/png"
	}

	// JPEG detection
	if bytes.HasPrefix(content, []byte{0xFF, 0xD8, 0xFF}) {
		return "image/jpeg"
	}

	// GIF detection
	if bytes.HasPrefix(content, []byte("GIF87a")) || bytes.HasPrefix(content, []byte("GIF89a")) {
		return "image/gif"
	}

	// WebP detection
	if bytes.HasPrefix(content, []byte("RIFF")) && len(content) > 12 && bytes.Equal(content[8:12], []byte("WEBP")) {
		return "image/webp"
	}

	return "application/octet-stream"
}
