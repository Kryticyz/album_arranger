package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
	"github.com/google/uuid"
	"github.com/kryticyz/album_arranger/internal/models"
)

type SongService struct{}

func NewSongService() *SongService {
	return &SongService{}
}

// ExtractMetadata extracts audio metadata from a file
func (s *SongService) ExtractMetadata(filePath string) (title string, duration *float64, err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	metadata, err := tag.ReadFrom(file)
	if err != nil {
		// If metadata extraction fails, use filename as title
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		title = strings.TrimSuffix(filename, ext)
		return title, nil, nil
	}

	// Use title from metadata if available
	if metadata.Title() != "" {
		title = metadata.Title()
	} else {
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		title = strings.TrimSuffix(filename, ext)
	}

	return title, nil, nil
}

// CreateSongFromFile creates a song model from uploaded file metadata
func (s *SongService) CreateSongFromFile(albumID, filePath, mimeType string, fileSize int64) (*models.Song, error) {
	title, duration, err := s.ExtractMetadata(filePath)
	if err != nil {
		// Non-fatal error - we can still create the song
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		title = strings.TrimSuffix(filename, ext)
	}

	song := &models.Song{
		ID:       uuid.New().String(),
		AlbumID:  albumID,
		Title:    title,
		FilePath: filePath,
		FileSize: fileSize,
		Duration: duration,
		MimeType: mimeType,
	}

	return song, nil
}
