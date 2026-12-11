package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"text/tabwriter"
	"time"

	"agentvault/backend/internal/config"
	"agentvault/backend/internal/database"
	"agentvault/backend/internal/logging"
	"agentvault/backend/migrations"
)

func main() {
	var (
		flagUp     = flag.Bool("up", false, "Apply all pending migrations")
		flagDown   = flag.Bool("down", false, "Roll back the most recent applied migration")
		flagStatus = flag.Bool("status", false, "Display migration status")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Configuration error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger := logging.SetupLogger(cfg.LogLevel, cfg.SecretTokensToMask, os.Stdout)
	logger.Info("Connecting to PostgreSQL for migration runner", slog.String("database_url", cfg.MaskedDatabaseURL()))

	db, err := database.Connect(cfg)
	if err != nil {
		logger.Error("Database connection initialization failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.Ping(ctx, db); err != nil {
		logger.Error("Cannot connect to PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}

	switch {
	case *flagDown:
		logger.Info("Executing migration rollback (down)")
		rolledBack, err := database.MigrateDown(ctx, db, migrations.MigrationFS)
		if err != nil {
			logger.Error("Migration rollback failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		if !rolledBack {
			logger.Info("No migrations were available for rollback")
		} else {
			logger.Info("Successfully rolled back one migration")
		}

	case *flagStatus:
		logger.Info("Checking migration status")
		allMigrations, err := database.DiscoverMigrations(migrations.MigrationFS)
		if err != nil {
			logger.Error("Failed to discover migrations", slog.String("error", err.Error()))
			os.Exit(1)
		}

		applied, err := database.GetAppliedVersions(ctx, db)
		if err != nil {
			logger.Error("Failed to fetch applied versions", slog.String("error", err.Error()))
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "VERSION\tNAME\tSTATUS\tAPPLIED_AT")
		for _, m := range allMigrations {
			status := "PENDING"
			appliedAtStr := "-"
			if t, ok := applied[m.Version]; ok {
				status = "APPLIED"
				appliedAtStr = t.Format(time.RFC3339)
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", m.Version, m.Name, status, appliedAtStr)
		}
		w.Flush()

	case *flagUp, true: // Default action is up
		logger.Info("Applying pending migrations (up)")
		count, err := database.MigrateUp(ctx, db, migrations.MigrationFS)
		if err != nil {
			logger.Error("Migration execution failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		logger.Info("Migration run completed", slog.Int("applied_count", count))
	}
}
