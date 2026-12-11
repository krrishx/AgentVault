package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"agentvault/backend/internal/config"
	"agentvault/backend/internal/handlers"
	"agentvault/backend/internal/observability"
	"agentvault/backend/internal/store"
	"agentvault/backend/internal/tasks"
)

// NewServer configures and returns an *http.Server with routes and middleware.
func NewServer(cfg *config.Config, db *sql.DB, st store.Store, runner *tasks.Runner, metrics *observability.Metrics) *http.Server {
	mux := NewRouter(cfg, db, st, runner, metrics)

	// Apply standard middleware chain: Panic Recovery -> Correlation ID -> Request Logger
	handler := RequestLoggerMiddleware(mux)
	if metrics != nil {
		handler = metricsMiddleware(metrics, handler)
	}
	handler = CorrelationIDMiddleware(handler)
	handler = PanicRecoveryMiddleware(handler)

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      handler,
		ReadTimeout:  cfg.RequestTimeout,
		WriteTimeout: cfg.RequestTimeout,
		IdleTimeout:  60 * time.Second,
	}
}

// NewRouter builds the HTTP route mux (also reusable in tests).
func NewRouter(cfg *config.Config, db *sql.DB, st store.Store, runner *tasks.Runner, metrics *observability.Metrics) http.Handler {
	mux := http.NewServeMux()

	// Health probes & metrics (unauthenticated for k8s/Prometheus scraping)
	mux.HandleFunc("GET /api/v1/health/live", LivenessHandler())
	mux.HandleFunc("GET /api/v1/health/ready", ReadinessHandler(db))
	if metrics != nil {
		mux.HandleFunc("GET /metrics", metrics.Handler())
	}

	if st != nil {
		h := handlers.New(cfg, st, runner, metrics)

		// Public auth route
		mux.HandleFunc("POST /api/v1/auth/login", h.Login)

		// Authenticated operator/viewer routes
		mux.Handle("GET /api/v1/overview", h.RequireAuth(http.HandlerFunc(h.Overview)))
		mux.Handle("POST /api/v1/tasks", h.RequireAuth(http.HandlerFunc(h.CreateTask)))
		mux.Handle("GET /api/v1/tasks", h.RequireAuth(http.HandlerFunc(h.ListTasks)))
		mux.Handle("GET /api/v1/tasks/{id}", h.RequireAuth(http.HandlerFunc(h.GetTask)))
		mux.Handle("POST /api/v1/tasks/{id}/terminate", h.RequireAuth(h.RequireRole("operator", h.TerminateTask)))
		mux.Handle("GET /api/v1/security/events", h.RequireAuth(http.HandlerFunc(h.ListSecurityEvents)))
	}

	return mux
}

func metricsMiddleware(m *observability.Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &responseWriterWrapper{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)
		m.IncHTTPRequest(r.Method, r.URL.Path, rw.statusCode)
	})
}
