package repository

import (
	"database/sql"
	"fmt"

	"github.com/kryticyz/album_arranger/internal/models"
)

type ArrangementRepository struct {
	db *sql.DB
}

func NewArrangementRepository(db *sql.DB) *ArrangementRepository {
	return &ArrangementRepository{db: db}
}

func (r *ArrangementRepository) Create(arrangement *models.Arrangement) error {
	query := `
		INSERT INTO arrangements (id, album_id, name, song_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		arrangement.ID,
		arrangement.AlbumID,
		arrangement.Name,
		arrangement.SongOrder,
		arrangement.CreatedAt,
		arrangement.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create arrangement: %w", err)
	}
	return nil
}

func (r *ArrangementRepository) GetByID(id string) (*models.Arrangement, error) {
	query := `
		SELECT id, album_id, name, song_order, created_at, updated_at
		FROM arrangements WHERE id = ?
	`

	arrangement := &models.Arrangement{}
	err := r.db.QueryRow(query, id).Scan(
		&arrangement.ID,
		&arrangement.AlbumID,
		&arrangement.Name,
		&arrangement.SongOrder,
		&arrangement.CreatedAt,
		&arrangement.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("arrangement not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get arrangement: %w", err)
	}
	return arrangement, nil
}

func (r *ArrangementRepository) GetByAlbumID(albumID string) ([]*models.Arrangement, error) {
	query := `
		SELECT id, album_id, name, song_order, created_at, updated_at
		FROM arrangements WHERE album_id = ? ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to query arrangements: %w", err)
	}
	defer rows.Close()

	arrangements := []*models.Arrangement{}
	for rows.Next() {
		arrangement := &models.Arrangement{}
		if err := rows.Scan(
			&arrangement.ID,
			&arrangement.AlbumID,
			&arrangement.Name,
			&arrangement.SongOrder,
			&arrangement.CreatedAt,
			&arrangement.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan arrangement: %w", err)
		}
		arrangements = append(arrangements, arrangement)
	}

	return arrangements, rows.Err()
}

func (r *ArrangementRepository) Update(arrangement *models.Arrangement) error {
	query := `
		UPDATE arrangements
		SET name = ?, song_order = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := r.db.Exec(query,
		arrangement.Name,
		arrangement.SongOrder,
		arrangement.UpdatedAt,
		arrangement.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update arrangement: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("arrangement not found")
	}

	return nil
}

func (r *ArrangementRepository) Delete(id string) error {
	query := `DELETE FROM arrangements WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete arrangement: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("arrangement not found")
	}

	return nil
}
