package storage

import (
	"context"
)

// Provider defines the interface for file storage providers
type Provider interface {
	// Upload stores a file and returns the URL to access it
	Upload(ctx context.Context, filename string, content []byte, contentType string) (string, error)

	// Get retrieves a file by its filename
	Get(ctx context.Context, filename string) ([]byte, string, error)

	// Delete removes a file
	Delete(ctx context.Context, filename string) error
}
