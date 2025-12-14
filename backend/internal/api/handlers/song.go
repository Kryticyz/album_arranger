package handlers

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/kryticyz/album_arranger/internal/api/middleware"
	"github.com/kryticyz/album_arranger/internal/repository"
	"github.com/kryticyz/album_arranger/internal/service"
)

type SongHandler struct {
	songRepo       *repository.SongRepository
	storageService *service.StorageService
	songService    *service.SongService
}

func NewSongHandler(
	songRepo *repository.SongRepository,
	storageService *service.StorageService,
	songService *service.SongService,
) *SongHandler {
	return &SongHandler{
		songRepo:       songRepo,
		storageService: storageService,
		songService:    songService,
	}
}

type UploadSongsResponse struct {
	Songs []SongResponse `json:"songs"`
}

type SongResponse struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Duration *float64 `json:"duration,omitempty"`
	FileSize int64    `json:"file_size"`
	MimeType string   `json:"mime_type"`
}

// UploadSongs handles POST /api/albums/:albumId/songs
func (h *SongHandler) UploadSongs(w http.ResponseWriter, r *http.Request) {
	albumID := chi.URLParam(r, "albumId")

	// Parse multipart form (max 500MB for multiple files)
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		middleware.WriteError(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		middleware.WriteError(w, "No files provided", http.StatusBadRequest)
		return
	}

	var uploadedSongs []SongResponse

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			middleware.WriteError(w, "Failed to open file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Validate audio file
		if err := h.storageService.ValidateAudioFile(file, fileHeader); err != nil {
			middleware.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Save file
		filePath, err := h.storageService.SaveSong(albumID, file, fileHeader)
		if err != nil {
			middleware.WriteError(w, "Failed to save file", http.StatusInternalServerError)
			return
		}

		// Detect mime type
		file.Seek(0, 0)
		buffer := make([]byte, 512)
		file.Read(buffer)
		mimeType := http.DetectContentType(buffer)

		// Create song model
		song, err := h.songService.CreateSongFromFile(albumID, filePath, mimeType, fileHeader.Size)
		if err != nil {
			middleware.WriteError(w, "Failed to process file metadata", http.StatusInternalServerError)
			return
		}
		song.CreatedAt = time.Now()

		// Save to database
		if err := h.songRepo.Create(song); err != nil {
			middleware.WriteError(w, "Failed to save song metadata", http.StatusInternalServerError)
			return
		}

		uploadedSongs = append(uploadedSongs, SongResponse{
			ID:       song.ID,
			Title:    song.Title,
			Duration: song.Duration,
			FileSize: song.FileSize,
			MimeType: song.MimeType,
		})
	}

	middleware.WriteJSON(w, UploadSongsResponse{Songs: uploadedSongs}, http.StatusCreated)
}

// GetSongs handles GET /api/albums/:albumId/songs
func (h *SongHandler) GetSongs(w http.ResponseWriter, r *http.Request) {
	albumID := chi.URLParam(r, "albumId")

	songs, err := h.songRepo.GetByAlbumID(albumID)
	if err != nil {
		middleware.WriteError(w, "Failed to fetch songs", http.StatusInternalServerError)
		return
	}

	middleware.WriteJSON(w, songs, http.StatusOK)
}

// GetSong handles GET /api/songs/:id
func (h *SongHandler) GetSong(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	song, err := h.songRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Song not found", http.StatusNotFound)
		return
	}

	middleware.WriteJSON(w, song, http.StatusOK)
}

// StreamSong handles GET /api/songs/:id/stream
func (h *SongHandler) StreamSong(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	song, err := h.songRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Song not found", http.StatusNotFound)
		return
	}

	file, err := os.Open(song.FilePath)
	if err != nil {
		middleware.WriteError(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Get file info for ServeContent
	fileInfo, err := file.Stat()
	if err != nil {
		middleware.WriteError(w, "Failed to get file info", http.StatusInternalServerError)
		return
	}

	// Set headers for audio streaming
	w.Header().Set("Content-Type", song.MimeType)
	w.Header().Set("Accept-Ranges", "bytes")

	// ServeContent handles range requests automatically
	http.ServeContent(w, r, song.FilePath, fileInfo.ModTime(), file)
}

// DeleteSong handles DELETE /api/songs/:id
func (h *SongHandler) DeleteSong(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	song, err := h.songRepo.GetByID(id)
	if err != nil {
		middleware.WriteError(w, "Song not found", http.StatusNotFound)
		return
	}

	// Delete file from storage
	if err := h.storageService.DeleteFile(song.FilePath); err != nil {
		middleware.WriteError(w, "Failed to delete file", http.StatusInternalServerError)
		return
	}

	// Delete from database
	if err := h.songRepo.Delete(id); err != nil {
		middleware.WriteError(w, "Failed to delete song", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
