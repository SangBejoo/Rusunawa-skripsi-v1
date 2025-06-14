package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/ioutil"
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

// ReportIssue creates a new issue
func (u *IssueUsecase) ReportIssue(ctx context.Context, TenantID int, reportedByID int, description string) (*entity.Issue, error) {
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
	} // Create the issue entity
	tenantIDPtr := &TenantID
	issue := &entity.Issue{
		TenantID:    tenantIDPtr,
		ReportedBy:  reportedByID, // Changed from string to int
		Description: description,
		Status:      string(entity.IssueStatusOpen),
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
	if file == nil {
		// If no file is provided, use standard report issue
		return u.ReportIssue(ctx, TenantID, reportedByID, description)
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
	defer src.Close()
	// Read file content
	fileContent, err := ioutil.ReadAll(src)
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
	err = u.saveIssueImage(ctx, issue.IssueID, fileContent, file.Filename)
	if err != nil {
		return nil, fmt.Errorf("issue created but failed to save image: %w", err)
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.IssueID)
}

// ReportIssueWithImageContent creates a new issue with image content directly from bytes
func (u *IssueUsecase) ReportIssueWithImageContent(ctx context.Context, TenantID int, reportedByID int, description string, imageContent []byte, fileName, fileType string) (*entity.Issue, error) {
	if len(imageContent) == 0 {
		// If no image content is provided, use standard report issue
		return u.ReportIssue(ctx, TenantID, reportedByID, description)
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

	// Create the issue entity
	tenantIDPtr := &TenantID
	issue := &entity.Issue{
		TenantID:      tenantIDPtr,
		ReportedBy:    reportedByID,
		Description:   description,
		Status:        string(entity.IssueStatusOpen),
		ImageFileType: fileType,
	}

	// Create the issue in database
	err = u.issueRepo.Create(ctx, issue)
	if err != nil {
		return nil, err
	}

	// Save the image content
	err = u.saveIssueImage(ctx, issue.IssueID, imageContent, fileName)
	if err != nil {
		return nil, fmt.Errorf("issue created but failed to save image: %w", err)
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.IssueID)
}

// saveIssueImage saves an image for an issue
func (u *IssueUsecase) saveIssueImage(ctx context.Context, issueID int, content []byte, fileName string) error {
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
