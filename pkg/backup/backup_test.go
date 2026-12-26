package backup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotValidateAndRestore(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "source.db")
	db, err := sql.Open("sqlite3", "file:"+dbPath+"?_foreign_keys=on&_journal_mode=WAL")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE workspaces (id TEXT PRIMARY KEY); CREATE TABLE admins (id TEXT PRIMARY KEY); CREATE TABLE workspace_settings (workspace_id TEXT PRIMARY KEY); CREATE TABLE schema_migrations (version INTEGER); INSERT INTO schema_migrations VALUES (1);`); err != nil {
		t.Fatal(err)
	}
	snapPath := filepath.Join(dir, "snapshot.db")
	if err := Snapshot(context.Background(), db, snapPath); err != nil {
		t.Fatal(err)
	}
	if err := Validate(snapPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath+".pre-restore-marker", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := Restore(dbPath, snapPath); err != nil {
		t.Fatal(err)
	}
	if err := Validate(dbPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dbPath + ".pre-restore"); err != nil {
		t.Fatal("pre-restore copy should exist")
	}
}
