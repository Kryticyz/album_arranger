package main

import (
	"log"
	"net/http"

	"github.com/kryticyz/album_arranger/internal/api"
	"github.com/kryticyz/album_arranger/internal/config"
	"github.com/kryticyz/album_arranger/internal/repository"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := repository.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create router with all handlers
	router := api.NewRouter(db, cfg)

	log.Printf("Starting server on port %s...", cfg.Port)
	log.Printf("Environment: %s", cfg.Environment)
	log.Printf("Database: %s", cfg.DBPath)
	log.Printf("Storage: %s", cfg.StoragePath)

	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
