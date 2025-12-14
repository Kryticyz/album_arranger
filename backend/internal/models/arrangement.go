package models

import "time"

type Arrangement struct {
	ID        string    `json:"id"`
	AlbumID   string    `json:"album_id"`
	Name      string    `json:"name"`
	SongOrder string    `json:"song_order"` // JSON array of song IDs
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
