package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	_ "github.com/mattn/go-sqlite3"
)

var jakarta = time.FixedZone("Asia/Jakarta", 7*60*60)

func FileName(now time.Time) string {
	return "hanabi-backup-" + now.In(jakarta).Format("20060102-150405") + ".db"
}

// Snapshot creates a consistent, self-contained SQLite snapshot at dest.
func Snapshot(ctx context.Context, db *sql.DB, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".hanabi-snapshot-*.db")
	if err != nil {
		return fmt.Errorf("create temporary snapshot: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(tmpPath)
	defer os.Remove(tmpPath)

	quoted := strings.ReplaceAll(tmpPath, "'", "''")
	if _, err := db.ExecContext(ctx, "VACUUM INTO '"+quoted+"'"); err != nil {
		return fmt.Errorf("snapshot database: %w", err)
	}
	if err := Validate(tmpPath); err != nil {
		return fmt.Errorf("validate snapshot: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("secure snapshot: %w", err)
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return fmt.Errorf("move snapshot: %w", err)
	}
	return nil
}

// Validate checks that path is an intact Hanabi SQLite snapshot.
func Validate(path string) error {
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open snapshot: %w", err)
	}
	defer db.Close()

	var integrity string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("integrity check failed: %s", integrity)
	}
	required := []string{"workspaces", "admins", "workspace_settings", "schema_migrations"}
	for _, table := range required {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil {
			return fmt.Errorf("check table %s: %w", table, err)
		}
		if count != 1 {
			return fmt.Errorf("not a Hanabi database: missing table %s", table)
		}
	}
	return nil
}

// Restore replaces databasePath with input after acquiring the database lock.
func Restore(databasePath, input string) error {
	if err := Validate(input); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(databasePath), 0o700); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}
	lock := flock.New(databasePath + ".lock")
	locked, err := lock.TryLock()
	if err != nil {
		return fmt.Errorf("lock database: %w", err)
	}
	if !locked {
		return errors.New("database is in use; stop hanabi serve before restoring")
	}
	defer lock.Unlock()

	tmp, err := os.CreateTemp(filepath.Dir(databasePath), ".hanabi-restore-*.db")
	if err != nil {
		return fmt.Errorf("create restore file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := copyFile(input, tmpPath); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("secure restored database: %w", err)
	}

	oldPath := databasePath + ".pre-restore"
	_ = os.Remove(oldPath)
	hadOld := false
	if _, err := os.Stat(databasePath); err == nil {
		if err := copyFile(databasePath, oldPath); err != nil {
			return fmt.Errorf("save pre-restore database: %w", err)
		}
		hadOld = true
	}
	_ = os.Remove(databasePath + "-wal")
	_ = os.Remove(databasePath + "-shm")
	if err := os.Rename(tmpPath, databasePath); err != nil {
		if hadOld {
			_ = os.Rename(oldPath, databasePath)
		}
		return fmt.Errorf("replace database: %w", err)
	}
	if err := os.Chmod(databasePath, 0o600); err != nil {
		return fmt.Errorf("secure database: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
