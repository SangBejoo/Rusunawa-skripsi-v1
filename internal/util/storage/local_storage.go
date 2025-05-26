package storage

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
)

// LocalStorage implements Provider interface for local filesystem storage
type LocalStorage struct {
	baseDir string
	baseURL string
}

// NewLocalStorage creates a new local storage provider
func NewLocalStorage(baseDir, baseURL string) *LocalStorage {
	// Ensure base directory exists
	os.MkdirAll(baseDir, 0755)

	return &LocalStorage{
		baseDir: baseDir,
		baseURL: baseURL,
	}
}

// Upload saves a file to the local filesystem
func (s *LocalStorage) Upload(_ context.Context, filename string, content []byte, _ string) (string, error) {
	// Create full path
	fullPath := filepath.Join(s.baseDir, filename)

	// Ensure directory exists
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	if err := ioutil.WriteFile(fullPath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// Return URL
	return s.baseURL + "/" + filename, nil
}

// Get retrieves a file from the local filesystem
func (s *LocalStorage) Get(_ context.Context, filename string) ([]byte, string, error) {
	// Get full path
	fullPath := filepath.Join(s.baseDir, filename)

	// Read file
	content, err := ioutil.ReadFile(fullPath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read file: %w", err)
	}

	// Determine content type
	contentType := http.DetectContentType(content)

	return content, contentType, nil
}

// Delete removes a file from the local filesystem
func (s *LocalStorage) Delete(_ context.Context, filename string) error {
	// Get full path
	fullPath := filepath.Join(s.baseDir, filename)

	// Delete file
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}
