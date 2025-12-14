package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type StorageService struct {
	basePath string
}

func NewStorageService(basePath string) *StorageService {
	return &StorageService{basePath: basePath}
}

// SaveSong saves an uploaded song file and returns the file path
func (s *StorageService) SaveSong(albumID string, file multipart.File, header *multipart.FileHeader) (string, error) {
	// Create album directory
	albumDir := filepath.Join(s.basePath, "songs", albumID)
	if err := os.MkdirAll(albumDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create album directory: %w", err)
	}

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	filename := uuid.New().String() + ext
	filePath := filepath.Join(albumDir, filename)

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return filePath, nil
}

// SaveCover saves an album cover image and returns the file path
func (s *StorageService) SaveCover(albumID string, file multipart.File, header *multipart.FileHeader) (string, error) {
	// Create covers directory
	coversDir := filepath.Join(s.basePath, "covers")
	if err := os.MkdirAll(coversDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create covers directory: %w", err)
	}

	// Use album ID as filename
	ext := filepath.Ext(header.Filename)
	filename := albumID + ext
	filePath := filepath.Join(coversDir, filename)

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return filePath, nil
}

// DeleteFile removes a file from storage
func (s *StorageService) DeleteFile(filePath string) error {
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// ValidateAudioFile validates that the uploaded file is an audio file
func (s *StorageService) ValidateAudioFile(file multipart.File, header *multipart.FileHeader) error {
	// Check file size (max 100MB)
	if header.Size > 100*1024*1024 {
		return fmt.Errorf("file too large (max 100MB)")
	}

	// Check MIME type
	buffer := make([]byte, 512)
	if _, err := file.Read(buffer); err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	// Reset file pointer
	if _, err := file.Seek(0, 0); err != nil {
		return fmt.Errorf("failed to reset file pointer: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	allowedTypes := map[string]bool{
		"audio/mpeg":      true,
		"audio/wav":       true,
		"audio/x-wav":     true,
		"audio/flac":      true,
		"audio/x-flac":    true,
		"audio/mp4":       true,
		"audio/x-m4a":     true,
		"application/octet-stream": true, // Some browsers send this for audio files
	}

	if !allowedTypes[mimeType] {
		return fmt.Errorf("invalid file type: %s", mimeType)
	}

	return nil
}

// ValidateImageFile validates that the uploaded file is an image
func (s *StorageService) ValidateImageFile(file multipart.File, header *multipart.FileHeader) error {
	// Check file size (max 10MB)
	if header.Size > 10*1024*1024 {
		return fmt.Errorf("file too large (max 10MB)")
	}

	// Check MIME type
	buffer := make([]byte, 512)
	if _, err := file.Read(buffer); err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	// Reset file pointer
	if _, err := file.Seek(0, 0); err != nil {
		return fmt.Errorf("failed to reset file pointer: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	if mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp" {
		return fmt.Errorf("invalid image type (must be JPEG, PNG, or WebP)")
	}

	return nil
}
