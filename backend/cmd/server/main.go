package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"agentvault/backend/internal/api"
	"agentvault/backend/internal/auth"
	"agentvault/backend/internal/config"
	"agentvault/backend/internal/database"
	"agentvault/backend/internal/domain"
	"agentvault/backend/internal/logging"
	"agentvault/backend/internal/observability"
	"agentvault/backend/internal/sandbox"
	"agentvault/backend/internal/store"
	"agentvault/backend/internal/tasks"
)

func main() {
	// 1. Load and validate configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Configuration validation failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 2. Initialize structured JSON logger
	logger := logging.SetupLogger(cfg.LogLevel, cfg.SecretTokensToMask, os.Stdout)
	logger.Info("Starting AgentVault Control Plane",
		slog.String("environment", cfg.Environment),
		slog.Int("port", cfg.HTTPPort),
		slog.String("database_url", cfg.MaskedDatabaseURL()),
	)

	// 3. Initialize PostgreSQL connection pool
	db, err := database.Connect(cfg)
	if err != nil {
		logger.Error("Failed to initialize database pool", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	st := store.NewPostgresStore(db)

	// Perform initial ping check and seed default local users if DB is reachable
	ctxPing, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	if err := database.Ping(ctxPing, db); err != nil {
		logger.Warn("Database not reachable on startup; /api/v1/health/ready will report 503 until connected",
			slog.String("error", err.Error()))
	} else {
		logger.Info("Database connection verified successfully")
		seedUsers(ctxPing, logger, cfg, st)
	}
	cancelPing()

	// 4. Initialize Observability, Sandbox Adapter & Task Runner
	metrics := observability.NewMetrics()
	sandboxAdapter := sandbox.NewK8sAdapter(cfg.SandboxNamespace)
	runner := tasks.NewRunner(cfg, st, sandboxAdapter, metrics)

	// 5. Configure HTTP server and routes
	srv := api.NewServer(cfg, db, st, runner, metrics)

	// 5. Graceful shutdown handler
	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM)

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// 6. Block until an error occurs or shutdown signal is received
	select {
	case err := <-serverErr:
		logger.Error("Server stopped unexpectedly", slog.String("error", err.Error()))
		os.Exit(1)
	case sig := <-shutdownSignal:
		logger.Info("Shutdown signal received, draining active connections", slog.String("signal", sig.String()))

		ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()

		if err := srv.Shutdown(ctxShutdown); err != nil {
			logger.Error("Graceful shutdown failed; forcing termination", slog.String("error", err.Error()))
			os.Exit(1)
		}
		logger.Info("Server exited cleanly")
	}
}

func seedUsers(ctx context.Context, logger *slog.Logger, cfg *config.Config, st store.Store) {
	now := time.Now().UTC()

	opHash, err := auth.HashPassword(cfg.SeedOperatorPassword)
	if err != nil {
		logger.Warn("Failed to hash seed operator password", slog.String("error", err.Error()))
		return
	}
	if err := st.EnsureSeedUser(ctx, domain.User{
		ID:           "user_operator_seed",
		Email:        cfg.SeedOperatorEmail,
		PasswordHash: opHash,
		Role:         "operator",
		Status:       "active",
		CreatedAt:    now,
	}); err != nil {
		logger.Warn("Failed to ensure seed operator user (have migrations been applied?)", slog.String("error", err.Error()))
		return
	}

	vwHash, err := auth.HashPassword(cfg.SeedViewerPassword)
	if err != nil {
		logger.Warn("Failed to hash seed viewer password", slog.String("error", err.Error()))
		return
	}
	if err := st.EnsureSeedUser(ctx, domain.User{
		ID:           "user_viewer_seed",
		Email:        cfg.SeedViewerEmail,
		PasswordHash: vwHash,
		Role:         "viewer",
		Status:       "active",
		CreatedAt:    now,
	}); err != nil {
		logger.Warn("Failed to ensure seed viewer user", slog.String("error", err.Error()))
	}
}
