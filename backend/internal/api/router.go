package api

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kryticyz/album_arranger/internal/api/handlers"
	"github.com/kryticyz/album_arranger/internal/api/middleware"
	"github.com/kryticyz/album_arranger/internal/config"
	"github.com/kryticyz/album_arranger/internal/repository"
	"github.com/kryticyz/album_arranger/internal/service"
)

// NewRouter creates and configures the application router
func NewRouter(db *sql.DB, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logging)
	r.Use(middleware.CORS())

	// Initialize repositories
	albumRepo := repository.NewAlbumRepository(db)
	songRepo := repository.NewSongRepository(db)
	arrangementRepo := repository.NewArrangementRepository(db)

	// Initialize services
	storageService := service.NewStorageService(cfg.StoragePath)
	songService := service.NewSongService()

	// Initialize handlers
	albumHandler := handlers.NewAlbumHandler(albumRepo, storageService)
	songHandler := handlers.NewSongHandler(songRepo, storageService, songService)
	arrangementHandler := handlers.NewArrangementHandler(arrangementRepo)

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Health check
		r.Get("/health", handlers.Health)

		// Albums
		r.Get("/albums", albumHandler.GetAlbums)
		r.Post("/albums", albumHandler.CreateAlbum)
		r.Get("/albums/{id}", albumHandler.GetAlbum)
		r.Put("/albums/{id}", albumHandler.UpdateAlbum)
		r.Delete("/albums/{id}", albumHandler.DeleteAlbum)
		r.Post("/albums/{id}/cover", albumHandler.UploadCover)

		// Songs
		r.Post("/albums/{albumId}/songs", songHandler.UploadSongs)
		r.Get("/albums/{albumId}/songs", songHandler.GetSongs)
		r.Get("/songs/{id}", songHandler.GetSong)
		r.Get("/songs/{id}/stream", songHandler.StreamSong)
		r.Delete("/songs/{id}", songHandler.DeleteSong)

		// Arrangements
		r.Get("/albums/{albumId}/arrangements", arrangementHandler.GetArrangements)
		r.Post("/albums/{albumId}/arrangements", arrangementHandler.CreateArrangement)
		r.Get("/arrangements/{id}", arrangementHandler.GetArrangement)
		r.Put("/arrangements/{id}", arrangementHandler.UpdateArrangement)
		r.Delete("/arrangements/{id}", arrangementHandler.DeleteArrangement)
	})

	// Serve static files in production
	if cfg.Environment == "prod" {
		fileServer := http.FileServer(http.Dir(cfg.StaticPath))
		r.Handle("/*", fileServer)
	}

	return r
}
