package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"agentvault/backend/internal/database"
)

// HealthResponse represents the standard payload for health probes.
type HealthResponse struct {
	Status    string    `json:"status"`
	Service   string    `json:"service,omitempty"`
	Database  string    `json:"database,omitempty"`
	Error     string    `json:"error,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// LivenessHandler indicates whether the HTTP server process is running.
// It deliberately does NOT check external dependencies like databases.
func LivenessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := HealthResponse{
			Status:    "ok",
			Service:   "agentvault-control-plane",
			Timestamp: time.Now().UTC(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	}
}

// ReadinessHandler checks whether required dependencies (PostgreSQL) are reachable.
// If the database is unreachable, it returns HTTP 503 Service Unavailable.
func ReadinessHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(HealthResponse{
				Status:    "unhealthy",
				Database:  "disconnected",
				Error:     "database handle is nil",
				Timestamp: time.Now().UTC(),
			})
			return
		}

		ctx := r.Context()
		if err := database.Ping(ctx, db); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(HealthResponse{
				Status:    "unhealthy",
				Database:  "disconnected",
				Error:     err.Error(),
				Timestamp: time.Now().UTC(),
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(HealthResponse{
			Status:    "ready",
			Database:  "connected",
			Timestamp: time.Now().UTC(),
		})
	}
}
