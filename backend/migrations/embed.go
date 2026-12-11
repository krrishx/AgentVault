package migrations

import "embed"

// MigrationFS embeds all SQL migration files into the compiled binary.
//
//go:embed *.sql
var MigrationFS embed.FS
