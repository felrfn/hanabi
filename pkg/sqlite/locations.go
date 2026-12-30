package sqlite

import (
	"database/sql"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// StoredLocationPaths reads workspace-selected media and credential key paths
// without migrating or locking the database. Older databases may not have the
// credential_key_file column; callers should fall back to process configuration.
func StoredLocationPaths(dbPath string) (mediaRoot, credentialKeyFile string, err error) {
	if _, err := os.Stat(dbPath); err != nil {
		return "", "", err
	}
	db, err := sql.Open("sqlite3", "file:"+dbPath+"?mode=ro&_busy_timeout=1000")
	if err != nil {
		return "", "", err
	}
	defer db.Close()
	if err := db.QueryRow(`SELECT media_root, credential_key_file FROM workspace_settings LIMIT 1`).
		Scan(&mediaRoot, &credentialKeyFile); err != nil {
		return "", "", err
	}
	return mediaRoot, credentialKeyFile, nil
}
