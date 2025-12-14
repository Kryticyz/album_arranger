package repository

import (
	"database/sql"
	"fmt"

	"github.com/kryticyz/album_arranger/internal/models"
)

type SongRepository struct {
	db *sql.DB
}

func NewSongRepository(db *sql.DB) *SongRepository {
	return &SongRepository{db: db}
}

func (r *SongRepository) Create(song *models.Song) error {
	query := `
		INSERT INTO songs (id, album_id, title, file_path, file_size, duration, mime_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		song.ID,
		song.AlbumID,
		song.Title,
		song.FilePath,
		song.FileSize,
		song.Duration,
		song.MimeType,
		song.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create song: %w", err)
	}
	return nil
}

func (r *SongRepository) GetByID(id string) (*models.Song, error) {
	query := `
		SELECT id, album_id, title, file_path, file_size, duration, mime_type, created_at
		FROM songs WHERE id = ?
	`

	song := &models.Song{}
	err := r.db.QueryRow(query, id).Scan(
		&song.ID,
		&song.AlbumID,
		&song.Title,
		&song.FilePath,
		&song.FileSize,
		&song.Duration,
		&song.MimeType,
		&song.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("song not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get song: %w", err)
	}
	return song, nil
}

func (r *SongRepository) GetByAlbumID(albumID string) ([]*models.Song, error) {
	query := `
		SELECT id, album_id, title, file_path, file_size, duration, mime_type, created_at
		FROM songs WHERE album_id = ? ORDER BY created_at ASC
	`

	rows, err := r.db.Query(query, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to query songs: %w", err)
	}
	defer rows.Close()

	songs := []*models.Song{}
	for rows.Next() {
		song := &models.Song{}
		if err := rows.Scan(
			&song.ID,
			&song.AlbumID,
			&song.Title,
			&song.FilePath,
			&song.FileSize,
			&song.Duration,
			&song.MimeType,
			&song.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan song: %w", err)
		}
		songs = append(songs, song)
	}

	return songs, rows.Err()
}

func (r *SongRepository) Delete(id string) error {
	query := `DELETE FROM songs WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete song: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("song not found")
	}

	return nil
}
