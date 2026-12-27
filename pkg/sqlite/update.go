package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type UpdateState struct {
	ETag             string
	LastCheckedAt    string
	LatestTag        string
	LatestVersion    string
	Changelog        string
	ReleaseURL       string
	LastError        string
	DismissedVersion string
}

func (s *Store) FirstWorkspaceID(ctx context.Context) (string, error) {
	var id string
	err := s.Read.GetContext(ctx, &id, `SELECT id FROM workspaces ORDER BY created_at LIMIT 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

func (s *Store) GetUpdateState(ctx context.Context, workspaceID string) (UpdateState, error) {
	var state UpdateState
	err := s.Read.QueryRowContext(ctx, `
		SELECT etag, last_checked_at, latest_tag, latest_version, changelog, release_url, last_error, dismissed_version
		FROM update_state WHERE workspace_id = ?`, workspaceID).
		Scan(&state.ETag, &state.LastCheckedAt, &state.LatestTag, &state.LatestVersion,
			&state.Changelog, &state.ReleaseURL, &state.LastError, &state.DismissedVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return UpdateState{}, nil
	}
	return state, err
}

func (s *Store) SaveUpdateState(ctx context.Context, workspaceID string, state UpdateState, now time.Time) error {
	ts := now.UTC().Format(time.RFC3339Nano)
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO update_state
		(workspace_id, etag, last_checked_at, latest_tag, latest_version, changelog, release_url, last_error, dismissed_version, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(workspace_id) DO UPDATE SET
		  etag = excluded.etag, last_checked_at = excluded.last_checked_at,
		  latest_tag = excluded.latest_tag, latest_version = excluded.latest_version,
		  changelog = excluded.changelog, release_url = excluded.release_url,
		  last_error = excluded.last_error, dismissed_version = excluded.dismissed_version,
		  updated_at = excluded.updated_at`,
		workspaceID, state.ETag, state.LastCheckedAt, state.LatestTag, state.LatestVersion,
		state.Changelog, state.ReleaseURL, state.LastError, state.DismissedVersion, ts)
	return err
}

func (s *Store) DismissUpdate(ctx context.Context, workspaceID, version string, now time.Time) error {
	state, err := s.GetUpdateState(ctx, workspaceID)
	if err != nil {
		return err
	}
	state.DismissedVersion = version
	return s.SaveUpdateState(ctx, workspaceID, state, now)
}

func (s *Store) SetUpdateCheckEnabled(ctx context.Context, workspaceID string, enabled bool, now time.Time) error {
	value := 0
	if enabled {
		value = 1
	}
	result, err := s.Write.ExecContext(ctx, `
		UPDATE workspace_settings SET update_check_enabled = ?, updated_at = ? WHERE workspace_id = ?`,
		value, now.UTC().Format(time.RFC3339Nano), workspaceID)
	if err != nil {
		return err
	}
	return requireOneRow(result)
}
