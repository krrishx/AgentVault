package database

import (
	"testing"
	"testing/fstest"
)

func TestDiscoverMigrations(t *testing.T) {
	mockFS := fstest.MapFS{
		"000001_initial_schema.up.sql":   &fstest.MapFile{Data: []byte("CREATE TABLE t1 (id int);")},
		"000001_initial_schema.down.sql": &fstest.MapFile{Data: []byte("DROP TABLE t1;")},
		"000002_add_audit_logs.up.sql":   &fstest.MapFile{Data: []byte("CREATE TABLE t2 (id int);")},
		"000002_add_audit_logs.down.sql": &fstest.MapFile{Data: []byte("DROP TABLE t2;")},
		"readme.txt":                     &fstest.MapFile{Data: []byte("some notes")},
	}

	migrations, err := DiscoverMigrations(mockFS)
	if err != nil {
		t.Fatalf("unexpected error discovering migrations: %v", err)
	}

	if len(migrations) != 2 {
		t.Fatalf("expected 2 migrations, got %d", len(migrations))
	}

	if migrations[0].Version != 1 || migrations[0].UpFile != "000001_initial_schema.up.sql" {
		t.Errorf("expected migration 1, got %+v", migrations[0])
	}

	if migrations[1].Version != 2 || migrations[1].UpFile != "000002_add_audit_logs.up.sql" {
		t.Errorf("expected migration 2, got %+v", migrations[1])
	}
}

func TestDiscoverMigrations_Empty(t *testing.T) {
	mockFS := fstest.MapFS{}

	migrations, err := DiscoverMigrations(mockFS)
	if err != nil {
		t.Fatalf("unexpected error on empty FS: %v", err)
	}

	if len(migrations) != 0 {
		t.Errorf("expected 0 migrations, got %d", len(migrations))
	}
}
