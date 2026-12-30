ALTER TABLE comments ADD COLUMN archived_at TEXT;

CREATE INDEX IF NOT EXISTS idx_comments_archived ON comments(workspace_id, archived_at);
