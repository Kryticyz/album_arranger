package models

import "time"

type Song struct {
	ID        string    `json:"id"`
	AlbumID   string    `json:"album_id"`
	Title     string    `json:"title"`
	FilePath  string    `json:"-"` // Don't expose file path to client
	FileSize  int64     `json:"file_size"`
	Duration  *float64  `json:"duration,omitempty"`
	MimeType  string    `json:"mime_type"`
	CreatedAt time.Time `json:"created_at"`
}
