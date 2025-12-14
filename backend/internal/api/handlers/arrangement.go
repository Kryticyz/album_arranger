package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kryticyz/album_arranger/internal/api/middleware"
	"github.com/kryticyz/album_arranger/internal/models"
	"github.com/kryticyz/album_arranger/internal/repository"
)

type ArrangementHandler struct {
	arrangementRepo *repository.ArrangementRepository
}

func NewArrangementHandler(arrangementRepo *repository.ArrangementRepository) *ArrangementHandler {
	return &ArrangementHandler{
		arrangementRepo: arrangementRepo,
	}
}

type CreateArrangementRequest struct {
	Name      string   `json:"name"`
	SongOrder []string `json:"song_order"`
}

type UpdateArrangementRequest struct {
	Name      *string  `json:"name,omitempty"`
	SongOrder []string `json:"song_order,omitempty"`
}

// CreateArrangement handles POST /api/albums/:albumId/arrangements
func (h *ArrangementHandler) CreateArrangement(w http.ResponseWriter, r *http.Request) {
	albumID := chi.URLParam(r, "albumId")

	var req CreateArrangementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		middleware.WriteError(w, "Arrangement name is required", http.StatusBadRequest)
		return
	}

	if len(req.SongOrder) == 0 {
		middleware.WriteError(w, "Song order is required", http.StatusBadRequest)
		return
	}

	// Convert song order to JSON string
	songOrderJSON, err := json.Marshal(req.SongOrder)
	if err != nil {
		middleware.WriteError(w, "Invalid song order", http.StatusBadRequest)
		return
	}

	arrangement := &models.Arrangement{
		ID:        uuid.New().String(),
		AlbumID:   albumID,
		Name:      req.Name,
		SongOrder: string(songOrderJSON),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.arrangementRepo.Create(arrangement); err != nil {
		middleware.WriteError(w, "Failed to create arrangement", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, arrangement, http.StatusCreated)
}

// GetArrangements handles GET /api/albums/:albumId/arrangements
func (h *ArrangementHandler) GetArrangements(w http.ResponseWriter, r *http.Request) {
	albumID := chi.URLParam(r, "albumId")

	arrangements, err := h.arrangementRepo.GetByAlbumID(albumID)
	if err != nil {
		middleware.WriteError(w, "Failed to fetch arrangements", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, arrangements, http.StatusOK)
}

// GetArrangement handles GET /api/arrangements/:id
func (h *ArrangementHandler) GetArrangement(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	arrangement, err := h.arrangementRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Arrangement not found", http.StatusNotFound)
		return
	}

	middleware.WriteJSON(w, arrangement, http.StatusOK)
}

// UpdateArrangement handles PUT /api/arrangements/:id
func (h *ArrangementHandler) UpdateArrangement(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateArrangementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	arrangement, err := h.arrangementRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Arrangement not found", http.StatusNotFound)
		return
	}

	if req.Name != nil {
		arrangement.Name = *req.Name
	}

	if req.SongOrder != nil {
		songOrderJSON, err := json.Marshal(req.SongOrder)
		if err != nil {
			middleware.WriteError(w, "Invalid song order", http.StatusBadRequest)
			return
		}
		arrangement.SongOrder = string(songOrderJSON)
	}

	arrangement.UpdatedAt = time.Now()

	if err := h.arrangementRepo.Update(arrangement); err != nil {
		middleware.WriteError(w, "Failed to update arrangement", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, arrangement, http.StatusOK)
}

// DeleteArrangement handles DELETE /api/arrangements/:id
func (h *ArrangementHandler) DeleteArrangement(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.arrangementRepo.Delete(id); err != nil {
		middleware.WriteError(w, "Failed to delete arrangement", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
