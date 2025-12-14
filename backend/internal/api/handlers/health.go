package handlers

import (
	"net/http"

	"github.com/kryticyz/album_arranger/internal/api/middleware"
)

type HealthResponse struct {
	Status string `json:"status"`
}

// Health handles GET /api/health
func Health(w http.ResponseWriter, r *http.Request) {
	middleware.WriteJSON(w, HealthResponse{Status: "ok"}, http.StatusOK)
}
