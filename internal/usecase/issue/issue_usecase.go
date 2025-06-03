package usecase

import (
	"context"
	"errors"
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
func (u *IssueUsecase) ReportIssue(ctx context.Context, bookingID int, reportedBy, description string) (*entity.Issue, error) {
	// Validate inputs
	if bookingID <= 0 {
		return nil, errors.New("booking ID is required")
	}
	if reportedBy == "" {
		return nil, errors.New("reporter ID is required")
	}
	if description == "" {
		return nil, errors.New("description is required")
	}

	// Create the issue entity
	issue := &entity.Issue{
		BookingID:   bookingID,
		ReportedBy:  reportedBy,
		Description: description,
		Status:      entity.IssueStatusOpen,
	}

	// Save to database
	err := u.issueRepo.Create(ctx, issue)
	if err != nil {
		return nil, err
	}

	// Retrieve the created issue with all related data
	return u.GetIssue(ctx, issue.ID)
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

	return issue, nil
}

// GetIssues retrieves issues with pagination and filters
func (u *IssueUsecase) GetIssues(ctx context.Context, status string, page, limit int) ([]*entity.Issue, int, error) {
	// Validate status if provided
	if status != "" {
		validStatuses := map[string]bool{
			entity.IssueStatusOpen:       true,
			entity.IssueStatusInProgress: true,
			entity.IssueStatusResolved:   true,
			entity.IssueStatusClosed:     true,
		}

		if !validStatuses[status] {
			return nil, 0, errors.New("invalid status value")
		}
	}

	return u.issueRepo.List(ctx, status, page, limit)
}

// UpdateIssueStatus updates the status of an issue
func (u *IssueUsecase) UpdateIssueStatus(ctx context.Context, issueID int, status string, resolvedAt *time.Time) (*entity.Issue, error) {
	// Validate ID
	if issueID <= 0 {
		return nil, errors.New("invalid issue ID")
	}

	// Validate status
	validStatuses := map[string]bool{
		entity.IssueStatusOpen:       true,
		entity.IssueStatusInProgress: true,
		entity.IssueStatusResolved:   true,
		entity.IssueStatusClosed:     true,
	}

	if !validStatuses[status] {
		return nil, errors.New("invalid status value")
	}

	// Get current issue to verify it exists
	_, err := u.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return nil, err
	}

	// Update the status
	err = u.issueRepo.UpdateStatus(ctx, issueID, status, resolvedAt)
	if err != nil {
		return nil, err
	}

	// Return the updated issue
	return u.issueRepo.GetByID(ctx, issueID)
}

// DeleteIssue removes an issue
func (u *IssueUsecase) DeleteIssue(ctx context.Context, issueID int) error {
	if issueID <= 0 {
		return errors.New("invalid issue ID")
	}

	return u.issueRepo.Delete(ctx, issueID)
}
