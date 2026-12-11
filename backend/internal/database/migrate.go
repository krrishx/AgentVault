package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Migration represents a single versioned SQL migration pair (up & down).
type Migration struct {
	Version  int64
	Name     string
	UpFile   string
	DownFile string
}

// MigrationStatus reports the application state of a migration.
type MigrationStatus struct {
	Version   int64      `json:"version"`
	Name      string     `json:"name"`
	Applied   bool       `json:"applied"`
	AppliedAt *time.Time `json:"applied_at,omitempty"`
}

const createMigrationsTableSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    dirty BOOLEAN NOT NULL DEFAULT FALSE,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);
`

// EnsureMigrationsTable creates the schema_migrations tracking table if it doesn't exist.
func EnsureMigrationsTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, createMigrationsTableSQL)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}
	return nil
}

// DiscoverMigrations finds and orders migrations from an fs.FS filesystem.
func DiscoverMigrations(migrationFS fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFS, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	migrationsMap := make(map[int64]*Migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filename := entry.Name()
		if !strings.HasSuffix(filename, ".sql") {
			continue
		}

		parts := strings.SplitN(filename, "_", 2)
		if len(parts) < 2 {
			continue
		}

		ver, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			continue
		}

		cleanName := strings.TrimSuffix(strings.TrimSuffix(parts[1], ".up.sql"), ".down.sql")

		if _, exists := migrationsMap[ver]; !exists {
			migrationsMap[ver] = &Migration{
				Version: ver,
				Name:    cleanName,
			}
		} else {
			migrationsMap[ver].Name = cleanName
		}

		if strings.HasSuffix(filename, ".up.sql") {
			migrationsMap[ver].UpFile = filename
		} else if strings.HasSuffix(filename, ".down.sql") {
			migrationsMap[ver].DownFile = filename
		}
	}

	var list []Migration
	for _, m := range migrationsMap {
		list = append(list, *m)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Version < list[j].Version
	})

	return list, nil
}

// GetAppliedVersions queries the database for already-applied migration versions.
func GetAppliedVersions(ctx context.Context, db *sql.DB) (map[int64]time.Time, error) {
	if err := EnsureMigrationsTable(ctx, db); err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx, "SELECT version, applied_at FROM schema_migrations WHERE dirty = FALSE")
	if err != nil {
		return nil, fmt.Errorf("failed to query schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int64]time.Time)
	for rows.Next() {
		var ver int64
		var appliedAt time.Time
		if err := rows.Scan(&ver, &appliedAt); err != nil {
			return nil, fmt.Errorf("failed to scan migration row: %w", err)
		}
		applied[ver] = appliedAt
	}

	return applied, rows.Err()
}

// MigrateUp applies all pending migrations in ascending order.
// Returns the count of newly applied migrations.
func MigrateUp(ctx context.Context, db *sql.DB, migrationFS fs.FS) (int, error) {
	applied, err := GetAppliedVersions(ctx, db)
	if err != nil {
		return 0, err
	}

	migrations, err := DiscoverMigrations(migrationFS)
	if err != nil {
		return 0, err
	}

	appliedCount := 0
	for _, m := range migrations {
		if _, ok := applied[m.Version]; ok {
			continue // Already applied, idempotent skip
		}

		if m.UpFile == "" {
			return appliedCount, fmt.Errorf("migration %d is missing .up.sql file", m.Version)
		}

		sqlContent, err := fs.ReadFile(migrationFS, m.UpFile)
		if err != nil {
			return appliedCount, fmt.Errorf("failed to read migration file %s: %w", m.UpFile, err)
		}

		slog.InfoContext(ctx, "Applying migration", slog.Int64("version", m.Version), slog.String("file", m.UpFile))

		err = WithTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(sqlContent)); err != nil {
				return fmt.Errorf("failed executing %s: %w", m.UpFile, err)
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, dirty, applied_at) VALUES ($1, FALSE, NOW())", m.Version)
			if err != nil {
				return fmt.Errorf("failed updating schema_migrations for version %d: %w", m.Version, err)
			}
			return nil
		})

		if err != nil {
			return appliedCount, err
		}

		appliedCount++
	}

	return appliedCount, nil
}

// MigrateDown rolls back the most recent applied migration.
func MigrateDown(ctx context.Context, db *sql.DB, migrationFS fs.FS) (bool, error) {
	applied, err := GetAppliedVersions(ctx, db)
	if err != nil {
		return false, err
	}

	migrations, err := DiscoverMigrations(migrationFS)
	if err != nil {
		return false, err
	}

	// Find the highest applied version
	var highestApplied *Migration
	for i := len(migrations) - 1; i >= 0; i-- {
		m := migrations[i]
		if _, ok := applied[m.Version]; ok {
			highestApplied = &m
			break
		}
	}

	if highestApplied == nil {
		return false, nil // Nothing to roll back
	}

	if highestApplied.DownFile == "" {
		return false, fmt.Errorf("migration %d is missing .down.sql file", highestApplied.Version)
	}

	sqlContent, err := fs.ReadFile(migrationFS, highestApplied.DownFile)
	if err != nil {
		return false, fmt.Errorf("failed to read migration down file %s: %w", highestApplied.DownFile, err)
	}

	slog.InfoContext(ctx, "Rolling back migration", slog.Int64("version", highestApplied.Version), slog.String("file", highestApplied.DownFile))

	err = WithTx(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, string(sqlContent)); err != nil {
			return fmt.Errorf("failed executing rollback %s: %w", highestApplied.DownFile, err)
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = $1", highestApplied.Version)
		if err != nil {
			return fmt.Errorf("failed removing schema_migrations record for version %d: %w", highestApplied.Version, err)
		}
		return nil
	})

	if err != nil {
		return false, err
	}

	return true, nil
}
