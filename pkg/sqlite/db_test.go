package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOpenMigratesAndLocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hanabi.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	configured, err := store.IsSetup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if configured {
		t.Fatal("new database should not be configured")
	}
	if _, err := Open(path); err == nil {
		t.Fatal("second instance should be rejected")
	}
}
