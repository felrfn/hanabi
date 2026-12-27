CREATE TABLE IF NOT EXISTS update_state (
    workspace_id TEXT PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE,
    etag TEXT NOT NULL DEFAULT '',
    last_checked_at TEXT NOT NULL DEFAULT '',
    latest_tag TEXT NOT NULL DEFAULT '',
    latest_version TEXT NOT NULL DEFAULT '',
    changelog TEXT NOT NULL DEFAULT '',
    release_url TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    dismissed_version TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);
