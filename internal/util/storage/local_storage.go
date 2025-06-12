package storage

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/nfnt/resize"
)

// LocalStorageProvider implements StorageProvider for local file system
type LocalStorageProvider struct {
	basePath string
}

// NewLocalStorageProvider creates a new storage provider
func NewLocalStorageProvider(basePath string) *LocalStorageProvider {
	// Ensure base directory exists
	os.MkdirAll(basePath, 0755)

	return &LocalStorageProvider{
		basePath: basePath,
	}
}

// SaveFile saves a file to local storage
func (p *LocalStorageProvider) SaveFile(ctx context.Context, content []byte, path string) (string, error) {
	fullPath := filepath.Join(p.basePath, path)

	// Create directory if it doesn't exist
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Generate unique filename if not provided
	if filepath.Base(path) == "" {
		fileName := uuid.New().String()
		ext := filepath.Ext(path)
		if ext == "" {
			ext = ".dat" // Default extension
		}
		fullPath = filepath.Join(dir, fileName+ext)
		path = strings.TrimPrefix(fullPath, p.basePath)
	}

	// Write file
	if err := ioutil.WriteFile(fullPath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// Return path relative to basePath
	return path, nil
}

// GenerateThumbnail creates a thumbnail from an image
func (p *LocalStorageProvider) GenerateThumbnail(ctx context.Context, content []byte, maxSize int) ([]byte, error) {
	// Detect image format and decode
	img, format, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Calculate thumbnail dimensions preserving aspect ratio
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	var newWidth, newHeight uint
	if width > height {
		newWidth = uint(maxSize)
		newHeight = uint(height * maxSize / width)
	} else {
		newHeight = uint(maxSize)
		newWidth = uint(width * maxSize / height)
	}

	// Resize image
	thumbnail := resize.Resize(newWidth, newHeight, img, resize.Lanczos3)

	// Encode thumbnail
	var buf bytes.Buffer

	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, thumbnail, &jpeg.Options{Quality: 85}); err != nil {
			return nil, fmt.Errorf("failed to encode JPEG: %w", err)
		}
	case "png":
		if err := png.Encode(&buf, thumbnail); err != nil {
			return nil, fmt.Errorf("failed to encode PNG: %w", err)
		}
	default:
		// Default to JPEG for other formats
		if err := jpeg.Encode(&buf, thumbnail, &jpeg.Options{Quality: 85}); err != nil {
			return nil, fmt.Errorf("failed to encode JPEG: %w", err)
		}
	}

	return buf.Bytes(), nil
}

// GetFile reads a file from local storage
func (p *LocalStorageProvider) GetFile(ctx context.Context, path string) ([]byte, error) {
	fullPath := filepath.Join(p.basePath, path)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	// Read file
	content, err := ioutil.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return content, nil
}

// DeleteFile deletes a file from local storage
func (p *LocalStorageProvider) DeleteFile(ctx context.Context, path string) error {
	fullPath := filepath.Join(p.basePath, path)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", path)
	}

	// Delete the file
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}
