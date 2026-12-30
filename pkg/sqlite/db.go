package sqlite

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type Store struct {
	Write *sqlx.DB
	Read  *sqlx.DB
	lock  *flock.Flock
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	lock := flock.New(path + ".lock")
	locked, err := lock.TryLock()
	if err != nil {
		return nil, fmt.Errorf("lock database: %w", err)
	}
	if !locked {
		return nil, errors.New("database is already in use by another Hanabi process")
	}

	dsn := fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate", path)
	writeDB, err := sqlx.Open("sqlite3", dsn)
	if err != nil {
		_ = lock.Unlock()
		return nil, fmt.Errorf("open database: %w", err)
	}
	writeDB.SetMaxOpenConns(1)
	if err := writeDB.Ping(); err != nil {
		_ = writeDB.Close()
		_ = lock.Unlock()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := runMigrations(writeDB); err != nil {
		_ = writeDB.Close()
		_ = lock.Unlock()
		return nil, err
	}

	readDB, err := sqlx.Open("sqlite3", dsn)
	if err != nil {
		_ = writeDB.Close()
		_ = lock.Unlock()
		return nil, fmt.Errorf("open read database: %w", err)
	}
	readDB.SetMaxOpenConns(4)
	if err := readDB.Ping(); err != nil {
		_ = readDB.Close()
		_ = writeDB.Close()
		_ = lock.Unlock()
		return nil, fmt.Errorf("ping read database: %w", err)
	}
	return &Store{Write: writeDB, Read: readDB, lock: lock}, nil
}

func runMigrations(db *sqlx.DB) error {
	source, err := iofs.New(migrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	driver, err := sqlitemigrate.WithInstance(db.DB, &sqlitemigrate.Config{})
	if err != nil {
		return fmt.Errorf("prepare migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "sqlite3", driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	var first error
	if s.Read != nil {
		if err := s.Read.Close(); err != nil && first == nil {
			first = err
		}
	}
	if s.Write != nil {
		if err := s.Write.Close(); err != nil && first == nil {
			first = err
		}
	}
	if s.lock != nil {
		if err := s.lock.Unlock(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Store) Adopt(other *Store) {
	s.Write = other.Write
	s.Read = other.Read
	s.lock = other.lock
	other.Write = nil
	other.Read = nil
	other.lock = nil
}
