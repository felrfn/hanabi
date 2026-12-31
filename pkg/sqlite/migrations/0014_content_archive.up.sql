ALTER TABLE contents ADD COLUMN archived_at TEXT;

CREATE INDEX IF NOT EXISTS idx_contents_archived ON contents(workspace_id, archived_at);
