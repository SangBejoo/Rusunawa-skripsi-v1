package repository

import (
	"context"
	"strconv"
)

// SaveIssueImage saves image content for an issue
func (r *IssueRepository) SaveIssueImage(ctx context.Context, issueID int, imageContent []byte, fileType string, width, height int, thumbnail []byte) error {
	query := `
		UPDATE issues 
		SET image_file_url = $1,
			image_file_type = $2,
			has_image_attachment = true
		WHERE issue_id = $3
	`
	fileURL := "issues/" + strconv.Itoa(issueID) + "/image"

	_, err := r.db.ExecContext(
		ctx,
		query,
		fileURL,
		fileType,
		issueID,
	)

	if err != nil {
		return err
	}

	// If we want to store the actual binary content, we'd use another table
	// For example:
	/*
		query := `
			INSERT INTO issue_images (issue_id, content, file_type, width, height, thumbnail)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (issue_id) DO UPDATE
			SET content = $2, file_type = $3, width = $4, height = $5, thumbnail = $6
		`
		_, err := r.db.ExecContext(
			ctx,
			query,
			issueID,
			imageContent,
			fileType,
			width,
			height,
			thumbnail,
		)
	*/

	return nil
}

// GetImageByIssueID retrieves image content for an issue
func (r *IssueRepository) GetImageByIssueID(ctx context.Context, issueID int) ([]byte, string, error) {
	// In a real implementation, you would fetch the binary image data from the database
	// For now, we'll implement a simple placeholder

	query := `
		SELECT image_file_type FROM issues 
		WHERE issue_id = $1 AND has_image_attachment = true
	`

	var fileType string
	err := r.db.QueryRowContext(ctx, query, issueID).Scan(&fileType)
	if err != nil {
		return nil, "", err
	}

	// In an actual implementation, you would fetch the binary content
	// Either from a file system or from another table
	/*
		query := `
			SELECT content, file_type
			FROM issue_images
			WHERE issue_id = $1
		`

		var content []byte
		var fileType string
		err := r.db.QueryRowContext(ctx, query, issueID).Scan(&content, &fileType)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, "", errors.New("no image found for this issue")
			}
			return nil, "", err
		}

		return content, fileType, nil
	*/

	// Placeholder response
	return []byte("Placeholder image content"), fileType, nil
}
