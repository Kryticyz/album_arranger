package models

import "time"

type Album struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	CoverImagePath *string   `json:"cover_image_path,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
