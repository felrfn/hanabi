package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/felrfn/hanabi/pkg/models"
)

func (s *Store) IsSetup(ctx context.Context) (bool, error) {
	var count int
	if err := s.Read.GetContext(ctx, &count, "SELECT COUNT(*) FROM workspaces"); err != nil {
		return false, err
	}
	var admins int
	if err := s.Read.GetContext(ctx, &admins, "SELECT COUNT(*) FROM admins"); err != nil {
		return false, err
	}
	return count > 0 && admins > 0, nil
}

type SetupRecord struct {
	WorkspaceID       string
	Workspace         string
	AdminID           string
	Username          string
	PasswordHash      string
	MediaRoot         string
	CredentialKeyFile string
}

func (s *Store) CreateInitial(ctx context.Context, rec SetupRecord, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	tx, err := s.Write.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspaces (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		rec.WorkspaceID, rec.Workspace, ts, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO admins (id, workspace_id, username, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		rec.AdminID, rec.WorkspaceID, rec.Username, rec.PasswordHash, ts, ts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspace_settings (workspace_id, media_root, credential_key_file, max_upload_bytes, created_at, updated_at) VALUES (?, ?, ?, 0, ?, ?)`,
		rec.WorkspaceID, rec.MediaRoot, rec.CredentialKeyFile, ts, ts); err != nil {
		return err
	}
	if err := seedModerationReasonsTx(ctx, tx, rec.WorkspaceID, ts); err != nil {
		return err
	}
	if err := logActivityTx(ctx, tx, rec.WorkspaceID, rec.Username, "setup.completed", "workspace", rec.WorkspaceID, nil, ts); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AdminByUsername(ctx context.Context, username string) (models.Admin, error) {
	var admin models.Admin
	err := s.Read.GetContext(ctx, &admin,
		`SELECT id, workspace_id, username, password_hash FROM admins WHERE username = ?`, username)
	if errors.Is(err, sql.ErrNoRows) {
		return admin, ErrNotFound
	}
	return admin, err
}

func (s *Store) FirstAdmin(ctx context.Context) (models.Admin, error) {
	var admin models.Admin
	err := s.Read.GetContext(ctx, &admin,
		`SELECT id, workspace_id, username, password_hash FROM admins ORDER BY created_at LIMIT 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return admin, ErrNotFound
	}
	return admin, err
}

func (s *Store) AdminByID(ctx context.Context, id string) (models.Admin, error) {
	var admin models.Admin
	err := s.Read.GetContext(ctx, &admin,
		`SELECT id, workspace_id, username, password_hash FROM admins WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return admin, ErrNotFound
	}
	return admin, err
}

func (s *Store) UpdateAdminPassword(ctx context.Context, adminID, hash string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx,
		`UPDATE admins SET password_hash = ?, updated_at = ? WHERE id = ?`, hash, ts, adminID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) UpdateAdminUsername(ctx context.Context, adminID, username string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx,
		`UPDATE admins SET username = ?, updated_at = ? WHERE id = ?`, username, ts, adminID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) UpdateWorkspaceName(ctx context.Context, workspaceID, name string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx,
		`UPDATE workspaces SET name = ?, updated_at = ? WHERE id = ?`, name, ts, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) WorkspaceName(ctx context.Context, workspaceID string) (string, error) {
	var name string
	err := s.Read.GetContext(ctx, &name, `SELECT name FROM workspaces WHERE id = ?`, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

func (s *Store) WorkspaceSettings(ctx context.Context, workspaceID string) (models.WorkspaceSettings, error) {
	var rec struct {
		WorkspaceID            string         `db:"workspace_id"`
		MediaRoot              string         `db:"media_root"`
		CredentialKeyFile      string         `db:"credential_key_file"`
		MaxUploadBytes         int64          `db:"max_upload_bytes"`
		AllowedMIMETypes       string         `db:"allowed_mime_types"`
		UploadIntervalUnit     sql.NullString `db:"upload_interval_unit"`
		UploadIntervalValue    sql.NullInt64  `db:"upload_interval_value"`
		UpdateCheckEnabled     int            `db:"update_check_enabled"`
		UpdateDismissedVersion sql.NullString `db:"update_dismissed_version"`
	}
	err := s.Read.GetContext(ctx, &rec, `
		SELECT workspace_id, media_root, credential_key_file, max_upload_bytes, allowed_mime_types,
		       upload_interval_unit, upload_interval_value, update_check_enabled,
		       update_dismissed_version
		FROM workspace_settings WHERE workspace_id = ?`, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.WorkspaceSettings{}, ErrNotFound
	}
	if err != nil {
		return models.WorkspaceSettings{}, err
	}
	return models.WorkspaceSettings{
		WorkspaceID:            rec.WorkspaceID,
		MediaRoot:              rec.MediaRoot,
		CredentialKeyFile:      rec.CredentialKeyFile,
		MaxUploadBytes:         rec.MaxUploadBytes,
		AllowedMIMETypes:       rec.AllowedMIMETypes,
		UploadIntervalUnit:     rec.UploadIntervalUnit.String,
		UploadIntervalValue:    int(rec.UploadIntervalValue.Int64),
		UpdateCheckEnabled:     rec.UpdateCheckEnabled == 1,
		UpdateDismissedVersion: rec.UpdateDismissedVersion.String,
	}, nil
}

func (s *Store) UpdateMediaRoot(ctx context.Context, workspaceID, mediaRoot string, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	result, err := s.Write.ExecContext(ctx, `
		UPDATE workspace_settings SET media_root = ?, updated_at = ?
		WHERE workspace_id = ?`, mediaRoot, ts, workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}

func (s *Store) LogActivity(ctx context.Context, workspaceID, actor, action, entityType, entityID string, metadata map[string]any) error {
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	return logActivityTx(ctx, s.Write, workspaceID, actor, action, entityType, entityID, metadata, ts)
}

func logActivityTx(ctx context.Context, q sqlxExecer, workspaceID, actor, action, entityType, entityID string, metadata map[string]any, ts string) error {
	payload := []byte("{}")
	if metadata != nil {
		encoded, err := json.Marshal(metadata)
		if err != nil {
			return err
		}
		payload = encoded
	}
	_, err := q.ExecContext(ctx, `
		INSERT INTO activity_logs (workspace_id, actor, action, entity_type, entity_id, metadata, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		workspaceID, actor, action, entityType, entityID, string(payload), ts)
	return err
}

type sqlxExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func requireOneRow(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

var ErrNotFound = errors.New("not found")

func (s *Store) Ping(ctx context.Context) error {
	var one int
	if err := s.Write.GetContext(ctx, &one, "SELECT 1"); err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	return nil
}
