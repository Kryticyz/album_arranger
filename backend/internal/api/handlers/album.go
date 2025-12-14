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
	"github.com/kryticyz/album_arranger/internal/service"
)

type AlbumHandler struct {
	albumRepo      *repository.AlbumRepository
	storageService *service.StorageService
}

func NewAlbumHandler(albumRepo *repository.AlbumRepository, storageService *service.StorageService) *AlbumHandler {
	return &AlbumHandler{
		albumRepo:      albumRepo,
		storageService: storageService,
	}
}

type CreateAlbumRequest struct {
	Name string `json:"name"`
}

// CreateAlbum handles POST /api/albums
func (h *AlbumHandler) CreateAlbum(w http.ResponseWriter, r *http.Request) {
	var req CreateAlbumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		middleware.WriteError(w, "Album name is required", http.StatusBadRequest)
		return
	}

	album := &models.Album{
		ID:        uuid.New().String(),
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.albumRepo.Create(album); err != nil {
		middleware.WriteError(w, "Failed to create album", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, album, http.StatusCreated)
}

// GetAlbums handles GET /api/albums
func (h *AlbumHandler) GetAlbums(w http.ResponseWriter, r *http.Request) {
	albums, err := h.albumRepo.GetAll()
	if err != nil {
		middleware.WriteError(w, "Failed to fetch albums", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, albums, http.StatusOK)
}

// GetAlbum handles GET /api/albums/:id
func (h *AlbumHandler) GetAlbum(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	album, err := h.albumRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Album not found", http.StatusNotFound)
		return
	}

	middleware.WriteJSON(w, album, http.StatusOK)
}

type UpdateAlbumRequest struct {
	Name string `json:"name"`
}

// UpdateAlbum handles PUT /api/albums/:id
func (h *AlbumHandler) UpdateAlbum(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateAlbumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	album, err := h.albumRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Album not found", http.StatusNotFound)
		return
	}

	if req.Name != "" {
		album.Name = req.Name
	}
	album.UpdatedAt = time.Now()

	if err := h.albumRepo.Update(album); err != nil {
		middleware.WriteError(w, "Failed to update album", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, album, http.StatusOK)
}

// DeleteAlbum handles DELETE /api/albums/:id
func (h *AlbumHandler) DeleteAlbum(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.albumRepo.Delete(id); err != nil {
		middleware.WriteError(w, "Failed to delete album", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UploadCover handles POST /api/albums/:id/cover
func (h *AlbumHandler) UploadCover(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Parse multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		middleware.WriteError(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("cover")
	if err != nil {
		middleware.WriteError(w, "Cover file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate image file
	if err := h.storageService.ValidateImageFile(file, header); err != nil {
		middleware.WriteError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Save cover image
	filePath, err := h.storageService.SaveCover(id, file, header)
	if err != nil {
		middleware.WriteError(w, "Failed to save cover image", http.StatusInternalServerError)
		return
	}

	// Update album with cover path
	album, err := h.albumRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Album not found", http.StatusNotFound)
		return
	}

	// Delete old cover if exists
	if album.CoverImagePath != nil && *album.CoverImagePath != "" {
		h.storageService.DeleteFile(*album.CoverImagePath)
	}

	album.CoverImagePath = &filePath
	album.UpdatedAt = time.Now()

	if err := h.albumRepo.Update(album); err != nil {
		middleware.WriteError(w, "Failed to update album", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, album, http.StatusOK)
}
