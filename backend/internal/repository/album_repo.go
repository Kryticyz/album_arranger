package repository

import (
	"database/sql"
	"fmt"

	"github.com/kryticyz/album_arranger/internal/models"
)

type AlbumRepository struct {
	db *sql.DB
}

func NewAlbumRepository(db *sql.DB) *AlbumRepository {
	return &AlbumRepository{db: db}
}

func (r *AlbumRepository) Create(album *models.Album) error {
	query := `
		INSERT INTO albums (id, name, cover_image_path, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, album.ID, album.Name, album.CoverImagePath, album.CreatedAt, album.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create album: %w", err)
	}
	return nil
}

func (r *AlbumRepository) GetByID(id string) (*models.Album, error) {
	query := `SELECT id, name, cover_image_path, created_at, updated_at FROM albums WHERE id = ?`

	album := &models.Album{}
	err := r.db.QueryRow(query, id).Scan(
		&album.ID,
		&album.Name,
		&album.CoverImagePath,
		&album.CreatedAt,
		&album.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("album not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get album: %w", err)
	}
	return album, nil
}

func (r *AlbumRepository) GetAll() ([]*models.Album, error) {
	query := `SELECT id, name, cover_image_path, created_at, updated_at FROM albums ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query albums: %w", err)
	}
	defer rows.Close()

	albums := []*models.Album{}
	for rows.Next() {
		album := &models.Album{}
		if err := rows.Scan(&album.ID, &album.Name, &album.CoverImagePath, &album.CreatedAt, &album.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan album: %w", err)
		}
		albums = append(albums, album)
	}

	return albums, rows.Err()
}

func (r *AlbumRepository) Update(album *models.Album) error {
	query := `
		UPDATE albums
		SET name = ?, cover_image_path = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := r.db.Exec(query, album.Name, album.CoverImagePath, album.UpdatedAt, album.ID)
	if err != nil {
		return fmt.Errorf("failed to update album: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("album not found")
	}

	return nil
}

func (r *AlbumRepository) Delete(id string) error {
	query := `DELETE FROM albums WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete album: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("album not found")
	}

	return nil
}
